// Command lintctl —— op lint-manifest 的 CLI binary（BIZ-WF-1 validating 相，
// specs/system-import.md §3 六判据静态闸；实现在 internal/lint）。
//
// 只读 op：apply=执行 lint 产 findings；verify=复跑比对（无状态确定性）；undo=none
// （无外部状态可回退，显式声明不可回退）。环境引用（provider.md 规则 2/6）：
//
//	CBS_SCHEME_REGISTRY  docType 注册表（core/scheme.yaml）路径（get/apply 必需）
//	CBS_REPO_ROOT        仓根（缺省=当前工作目录）
//
// payload: {"manifestPath": "examples/xxx.manifest.yaml"}（相对 repoRoot；必填）
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/friddle-self-recursive-agent/common_bussiness_system/internal/lint"
	"github.com/friddle-self-recursive-agent/common_bussiness_system/internal/opswire"
)

type payload struct {
	ManifestPath string `json:"manifestPath"`
	RepoRoot     string `json:"repoRoot"`
	RegistryPath string `json:"registryPath"`
}

func main() {
	opswire.Main("lintctl", func(_ context.Context, method string, raw []byte) (any, string, error) {
		var p payload
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, "", fmt.Errorf("payload 解析失败: %w", err)
			}
		}
		if p.ManifestPath == "" {
			return nil, "", fmt.Errorf("payload.manifestPath 必填")
		}
		repoRoot := p.RepoRoot
		if repoRoot == "" {
			repoRoot = os.Getenv("CBS_REPO_ROOT")
		}
		if repoRoot == "" {
			repoRoot = "."
		}
		registryPath := p.RegistryPath
		if registryPath == "" {
			registryPath = os.Getenv("CBS_SCHEME_REGISTRY")
		}

		switch method {
		case "get":
			if registryPath == "" {
				return nil, "", fmt.Errorf("CBS_SCHEME_REGISTRY（或 payload.registryPath）未配置——docType 注册表不可定位，拒绝假词表")
			}
			m, err := lint.LoadManifest(filepath.Join(repoRoot, p.ManifestPath))
			if err != nil {
				return nil, "", err
			}
			if _, err := lint.LoadDocTypeRegistry(registryPath); err != nil {
				return nil, "", err
			}
			return map[string]any{
				"manifest": p.ManifestPath, "system": m.Metadata.Name,
				"registry": registryPath, "gates": []string{"schema", "naming", "docs", "docType", "redline", "role"},
			}, "ready", nil

		case "plan":
			return map[string]any{
				"op": "lint-manifest", "manifest": p.ManifestPath,
				"gates": []string{"schema", "naming", "docs", "docType", "redline", "role"},
				"note":  "只读静态闸；不触网、不写外部状态",
			}, "plan-ok", nil

		case "apply", "verify":
			if registryPath == "" {
				return nil, "", fmt.Errorf("CBS_SCHEME_REGISTRY（或 payload.registryPath）未配置——docType 判据无法真实执行，拒绝跳过或假判")
			}
			registry, err := lint.LoadDocTypeRegistry(registryPath)
			if err != nil {
				return nil, "", err
			}
			fs, err := lint.Run(filepath.Join(repoRoot, p.ManifestPath), repoRoot, registryPath, registry)
			if err != nil {
				return nil, "", err
			}
			decision := "allow"
			if lint.AnyError(fs) {
				decision = "reject"
			}
			res := map[string]any{"manifest": p.ManifestPath, "findings": fs, "decision": decision}
			if method == "verify" {
				// 无状态复跑：与 apply 同函数同输入，结果即复跑结果（确定性比对在调用侧）。
				res["verify"] = "rerun-deterministic"
			}
			return res, decision, nil

		case "undo":
			return map[string]any{"undo": "none", "reason": "只读静态闸，无外部状态可回退（workflow 声明 undo:none）"}, "none", nil
		}
		return nil, "", fmt.Errorf("不可达分支")
	})
}
