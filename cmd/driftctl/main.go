// Command driftctl —— op emit-drift 的 CLI binary（BIZ-WF-5② reporting 相，
// examples/workflows/biz-reconcile.yaml unit: connectops）。
//
// 语义：对账差异检出 → 对账失败事件 + DriftReport（R-BIZ-7 不吞差异）。
// 事件为 append-only，undo=none（显式声明不可回退）。
//
// 环境引用（引用式取值，声明面/日志不落明文）：
//
//	CBS_DRIFT_SINK_URL   事件接收端（HTTP POST，JSON 信封）——真实环境入口
//	CBS_DRIFT_SINK_TOKEN 该入口 Bearer token 的环境变量名（env:NAME）
//
// 本系统独立运行、不内嵌 cored（R-BIZ-8 / architecture.md §6.1）：sink 未配置或不可达
// = 显式 ok=false，不落盘假事件、不假装已上报。
//
// payload: {"event":"DriftReport","workflow":"...","diff":[...],"observedAt":"..."}
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/friddle-self-recursive-agent/common_bussiness_system/internal/opswire"
)

const httpTimeout = 15 * time.Second

// sinkURL 事件接收端（显式配置；空=未配置=显式失败）。
func sinkURL() string { return os.Getenv("CBS_DRIFT_SINK_URL") }

// post 向 sink POST 事件信封；返回状态码与响应体。
func post(ctx context.Context, body []byte) (int, []byte, error) {
	url := sinkURL()
	if url == "" {
		return 0, nil, fmt.Errorf("CBS_DRIFT_SINK_URL 未配置——真实事件接收端不可定位，拒绝假装已上报（不落假数据）")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if name := os.Getenv("CBS_DRIFT_SINK_TOKEN"); name != "" {
		if tok := os.Getenv(quoteEnvName(name)); tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	}
	cli := &http.Client{Timeout: httpTimeout}
	resp, err := cli.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("事件接收端不可达（%s）: %w", url, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, opswire.BodyMax))
	return resp.StatusCode, b, nil
}

// quoteEnvName 容忍 "env:NAME" 与 "NAME" 两种引用词形。
func quoteEnvName(name string) string {
	if len(name) > 4 && name[:4] == "env:" {
		return name[4:]
	}
	return name
}

func main() {
	opswire.Main("driftctl", func(ctx context.Context, method string, payload []byte) (any, string, error) {
		switch method {
		case "get":
			if sinkURL() == "" {
				return nil, "", fmt.Errorf("CBS_DRIFT_SINK_URL 未配置——sink 状态不可知，显式报错不猜测")
			}
			code, body, err := post(ctx, []byte(`{"op":"probe"}`))
			if err != nil {
				return nil, "", err
			}
			return map[string]any{"sink": sinkURL(), "probeStatus": code, "body": string(body)}, "probed", nil

		case "plan":
			if len(payload) == 0 {
				return nil, "", fmt.Errorf("payload（事件体）必填——空事件不发送（R-BIZ-7 不吞差异的对立面：不造空差异）")
			}
			return map[string]any{"sink": sinkURL(), "wouldPost": json.RawMessage(payload), "note": "append-only 事件；undo=none"}, "plan-ok", nil

		case "apply":
			if len(payload) == 0 {
				return nil, "", fmt.Errorf("payload（事件体）必填")
			}
			code, body, err := post(ctx, payload)
			if err != nil {
				return nil, "", err
			}
			if code < 200 || code >= 300 {
				return nil, "", fmt.Errorf("事件接收端返回 %d（非 2xx）: %s", code, string(body))
			}
			return map[string]any{"status": code, "response": string(body), "event": json.RawMessage(payload)}, "emitted", nil

		case "verify":
			// append-only 事件无远端可回读的稳定查询面——verify 只确认通道可达。
			code, _, err := post(ctx, []byte(`{"op":"probe"}`))
			if err != nil {
				return nil, "", err
			}
			return map[string]any{"sinkReachable": code >= 200 && code < 300}, "verified-channel", nil

		case "undo":
			return map[string]any{"undo": "none", "reason": "append-only 事件不可撤回（对照 connectops send-email：undo:none）"}, "none", nil
		}
		return nil, "", fmt.Errorf("不可达分支")
	})
}
