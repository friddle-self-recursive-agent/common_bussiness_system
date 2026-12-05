// Package opswire —— connectops cli|http 双通道共用信封（词形对齐
// core_system_workservice/connectors/opschannel.go 的 OpsEnvelope/OpsResultEnvelope，
// 本仓不复制契约层代码，只保持信封字段一致以便互操作）。
//
// 本系统归属外部业务系统（architecture.md §6.1 口径 / R-BIZ-8 独立性红线）：
// 不内嵌 cored、不进 core Go 二进制；四个声明 op（examples/workflows/ unit: connectops）
// 全部以独立 CLI binary（cmd/*ctl）实现，经 cli 通道被 core 调用。
package opswire

import "encoding/json"

// OpsEnvelope 入站信封（CLI stdin / HTTP POST body，UTF-8 JSON）。
type OpsEnvelope struct {
	Op      string          `json:"op"`
	Scheme  string          `json:"scheme,omitempty"`
	Payload json.RawMessage `json:"payload"`
}

// OpsResultEnvelope 出站信封（CLI stdout / HTTP response body）。
type OpsResultEnvelope struct {
	OK       bool            `json:"ok"`
	Result   json.RawMessage `json:"result,omitempty"`
	Error    string          `json:"error,omitempty"`
	Decision string          `json:"decision,omitempty"`
}
