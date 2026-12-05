// Command statusctl —— op status-writeback 的 CLI binary（BIZ-WF-5① reporting 相，
// examples/workflows/ci-reconcile.yaml unit: connectops：InSync → 系统目录现实态回写）。
//
// 五方法全链：get=读现实态；plan=现态↔目标态 diff；apply=回写；verify=回读比对；
// undo=by-step（回写 plan/apply 捕获的现态——payload.previous 必填，调用侧从 get/plan 传入）。
//
// 环境引用：
//
//	CBS_CORE_API_BASE   系统目录 API 基址（GET/PUT /systems/{name}/status）
//	CBS_CORE_TOKEN      Bearer token 的环境变量名（env:NAME）
//
// 未配置或不可达=显式 ok=false（独立运行、不内嵌 cored：R-BIZ-8）。
//
// payload: {"system":"...","status":"InSync","evidence":"...","previous":"..."}
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/friddle-self-recursive-agent/common_bussiness_system/internal/opswire"
)

const httpTimeout = 15 * time.Second

type payload struct {
	System   string `json:"system"`
	Status   string `json:"status"`
	Evidence string `json:"evidence"`
	Previous string `json:"previous"`
}

func base() string { return strings.TrimRight(os.Getenv("CBS_CORE_API_BASE"), "/") }
func token() string {
	name := os.Getenv("CBS_CORE_TOKEN")
	if name == "" {
		return ""
	}
	if len(name) > 4 && name[:4] == "env:" {
		name = name[4:]
	}
	return os.Getenv(name)
}

func do(ctx context.Context, method, path string, body []byte) (int, []byte, error) {
	if base() == "" {
		return 0, nil, fmt.Errorf("CBS_CORE_API_BASE 未配置——系统目录 API 不可定位，拒绝读写假现实态")
	}
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, base()+path, rd)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok := token(); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := (&http.Client{Timeout: httpTimeout}).Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("系统目录 API 不可达（%s）: %w", base(), err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, opswire.BodyMax))
	return resp.StatusCode, b, nil
}

func getStatus(ctx context.Context, system string) (string, int, error) {
	code, body, err := do(ctx, http.MethodGet, "/systems/"+system+"/status", nil)
	if err != nil {
		return "", 0, err
	}
	if code != 200 {
		return "", code, fmt.Errorf("读现实态返回 %d: %s", code, string(body))
	}
	var cur struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(body, &cur); err != nil {
		return "", code, fmt.Errorf("现实态响应非合法 JSON: %w", err)
	}
	return cur.Status, code, nil
}

func main() {
	opswire.Main("statusctl", func(ctx context.Context, method string, raw []byte) (any, string, error) {
		var p payload
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, "", fmt.Errorf("payload 解析失败: %w", err)
			}
		}
		if p.System == "" {
			return nil, "", fmt.Errorf("payload.system 必填")
		}

		switch method {
		case "get":
			cur, code, err := getStatus(ctx, p.System)
			if err != nil {
				return nil, "", err
			}
			return map[string]any{"system": p.System, "status": cur, "httpStatus": code}, "read", nil

		case "plan":
			cur, _, err := getStatus(ctx, p.System)
			if err != nil {
				return nil, "", err
			}
			if p.Status == "" {
				return nil, "", fmt.Errorf("payload.status（目标态）必填")
			}
			return map[string]any{"system": p.System, "from": cur, "to": p.Status,
				"changed": cur != p.Status, "previous": cur}, "planned", nil

		case "apply":
			cur, _, err := getStatus(ctx, p.System)
			if err != nil {
				return nil, "", err
			}
			if p.Status == "" {
				return nil, "", fmt.Errorf("payload.status（目标态）必填")
			}
			body, _ := json.Marshal(map[string]any{"status": p.Status, "evidence": p.Evidence, "previous": cur})
			code, rb, err := do(ctx, http.MethodPut, "/systems/"+p.System+"/status", body)
			if err != nil {
				return nil, "", err
			}
			if code < 200 || code >= 300 {
				return nil, "", fmt.Errorf("回写返回 %d: %s", code, string(rb))
			}
			return map[string]any{"system": p.System, "from": cur, "to": p.Status, "httpStatus": code}, "written", nil

		case "verify":
			cur, _, err := getStatus(ctx, p.System)
			if err != nil {
				return nil, "", err
			}
			match := p.Status != "" && cur == p.Status
			return map[string]any{"system": p.System, "actual": cur, "expected": p.Status, "match": match},
				map[bool]string{true: "in-sync", false: "drift"}[match], nil

		case "undo":
			if p.Previous == "" {
				return nil, "", fmt.Errorf("undo 需 payload.previous（plan/apply 捕获的现态）——无据可回退时显式报错，不猜测")
			}
			body, _ := json.Marshal(map[string]any{"status": p.Previous, "evidence": "undo(by-step)", "previous": ""})
			code, rb, err := do(ctx, http.MethodPut, "/systems/"+p.System+"/status", body)
			if err != nil {
				return nil, "", err
			}
			if code < 200 || code >= 300 {
				return nil, "", fmt.Errorf("undo 回写返回 %d: %s", code, string(rb))
			}
			return map[string]any{"system": p.System, "restored": p.Previous, "mode": "by-step"}, "undone", nil
		}
		return nil, "", fmt.Errorf("不可达分支")
	})
}
