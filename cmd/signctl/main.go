// Command signctl —— op ci-contract-sign 的 CLI binary（BIZ-WF-6 signing 相，
// docs/company-info/workflows.md ci-contract-sign；examples/workflows/ci-contract-sign.yaml
// unit: connectops，外部签署动作，rollbackPolicy: by-step）。
//
// 外部合同系统动作（G4 人审通过后才执行；R-BIZ-3 高危动作必审）：plan 强制校验
// approvalRef 在场，缺失即拒绝——CLI 不替人审。
//
// 环境引用：
//
//	CBS_CONTRACT_API_BASE   外部合同系统 API 基址
//	CBS_CONTRACT_TOKEN      Bearer token 的环境变量名（env:NAME）
//
// 未配置或不可达=显式 ok=false（不伪造签署、不留假痕）。
//
// payload: {"contractId":"...","approvalRef":"...","undoRef":"...","reason":"..."}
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

const httpTimeout = 20 * time.Second

type payload struct {
	ContractID  string `json:"contractId"`
	ApprovalRef string `json:"approvalRef"` // G4 人审通过凭证引用（必填，plan/apply 强制）
	UndoRef     string `json:"undoRef"`     // 合同系统侧撤销句柄（undo 用；签署响应返回）
	Reason      string `json:"reason"`      // undo 理由（必填）
}

func base() string { return strings.TrimRight(os.Getenv("CBS_CONTRACT_API_BASE"), "/") }

func token() string {
	name := os.Getenv("CBS_CONTRACT_TOKEN")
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
		return 0, nil, fmt.Errorf("CBS_CONTRACT_API_BASE 未配置——外部合同系统不可定位，拒绝伪造签署（不落假数据）")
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
		return 0, nil, fmt.Errorf("外部合同系统不可达（%s）: %w", base(), err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, opswire.BodyMax))
	return resp.StatusCode, b, nil
}

func fetchContract(ctx context.Context, id string) (map[string]any, error) {
	code, body, err := do(ctx, http.MethodGet, "/contracts/"+id, nil)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("读合同返回 %d: %s", code, string(body))
	}
	var c map[string]any
	if err := json.Unmarshal(body, &c); err != nil {
		return nil, fmt.Errorf("合同响应非合法 JSON: %w", err)
	}
	return c, nil
}

func main() {
	opswire.Main("signctl", func(ctx context.Context, method string, raw []byte) (any, string, error) {
		var p payload
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, "", fmt.Errorf("payload 解析失败: %w", err)
			}
		}
		if p.ContractID == "" {
			return nil, "", fmt.Errorf("payload.contractId 必填")
		}

		switch method {
		case "get":
			c, err := fetchContract(ctx, p.ContractID)
			if err != nil {
				return nil, "", err
			}
			return c, "read", nil

		case "plan":
			c, err := fetchContract(ctx, p.ContractID)
			if err != nil {
				return nil, "", err
			}
			if p.ApprovalRef == "" {
				// R-BIZ-3 高危动作必审：无审批引用=拒绝，CLI 不冒充人审。
				return map[string]any{"contractId": p.ContractID, "reject": "missing approvalRef（G4 人审凭证必填，R-BIZ-3）"},
					"reject", nil
			}
			return map[string]any{"contract": c, "approvalRef": p.ApprovalRef, "mode": "external-sign", "rollback": "by-step"}, "planned", nil

		case "apply":
			if p.ApprovalRef == "" {
				return nil, "", fmt.Errorf("apply 需 payload.approvalRef（G4 人审凭证，R-BIZ-3）——缺失即拒绝")
			}
			body, _ := json.Marshal(map[string]any{"contractId": p.ContractID, "approvalRef": p.ApprovalRef})
			code, rb, err := do(ctx, http.MethodPost, "/contracts/"+p.ContractID+"/sign", body)
			if err != nil {
				return nil, "", err
			}
			if code < 200 || code >= 300 {
				return nil, "", fmt.Errorf("签署返回 %d: %s", code, string(rb))
			}
			return map[string]any{"httpStatus": code, "response": string(rb), "rollback": "by-step"}, "signed", nil

		case "verify":
			c, err := fetchContract(ctx, p.ContractID)
			if err != nil {
				return nil, "", err
			}
			st, _ := c["status"].(string)
			signed := st == "signed"
			return map[string]any{"status": st, "signed": signed},
				map[bool]string{true: "signed", false: "not-signed"}[signed], nil

		case "undo":
			if p.Reason == "" {
				return nil, "", fmt.Errorf("undo 需 payload.reason（撤销留痕，审计不删）")
			}
			body, _ := json.Marshal(map[string]any{"undoRef": p.UndoRef, "reason": p.Reason})
			code, rb, err := do(ctx, http.MethodPost, "/contracts/"+p.ContractID+"/cancel", body)
			if err != nil {
				return nil, "", err
			}
			if code < 200 || code >= 300 {
				return nil, "", fmt.Errorf("撤销返回 %d: %s", code, string(rb))
			}
			return map[string]any{"httpStatus": code, "response": string(rb), "mode": "by-step"}, "undone", nil
		}
		return nil, "", fmt.Errorf("不可达分支")
	})
}
