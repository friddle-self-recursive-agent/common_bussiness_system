// cli.go —— connectops CLI binary 统一入口（五方法契约 get/plan/apply/verify/undo）。
//
// 调用词形（与 core_system_workservice/connectors/opschannel.go CLIChannel 兼容）：
//
//	<binary> <method> --payload-file -
//
// method ∈ {get, plan, apply, verify, undo}（缺省 apply）；入站 stdin OpsEnvelope
// {op, scheme, payload}，出站 stdout OpsResultEnvelope {ok, result, error, decision}。
// exit 0 但 ok=false = 显式失败（缺口可见不静默）——含「外部环境不可达/未配置」，
// 绝不返回假数据（本任务红线：不能对真实环境验证就显式报错）。
package opswire

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

// Handler 单 op 五方法实现。payload=OpsEnvelope.payload（JSON 对象字节）；
// 返回 result（可 JSON 序列化）、decision（机读决策词）与 err（传输/环境级错误——
// err != nil 时输出 ok=false+error 并 exit 1；业务拒绝走 result/decision，exit 0）。
type Handler func(ctx context.Context, method string, payload []byte) (result any, decision string, err error)

// BodyMax 响应体读取上限（1MiB，与 core opschannel 同口径，超限截断）。
const BodyMax = 1 << 20

// validMethods 五方法词表。
var validMethods = map[string]bool{
	"get": true, "plan": true, "apply": true, "verify": true, "undo": true,
}

// Main CLI binary 统一 main：解析 method 与 payload，调 Handler，写信封。
// name 仅用于错误消息前缀。
func Main(name string, h Handler) {
	var payloadFile = flag.String("payload-file", "-", "payload 文件路径（-=stdin）")
	flag.Parse()

	method := "apply"
	if args := flag.Args(); len(args) > 0 {
		method = args[0]
		if len(args) > 1 {
			fail(name, fmt.Errorf("多余位置参数 %q（词形：<binary> <method> --payload-file -）", args[1]))
		}
	}
	if !validMethods[method] {
		fail(name, fmt.Errorf("未知 method %q（∈ get|plan|apply|verify|undo）", method))
	}

	var payload []byte
	if *payloadFile == "-" {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			fail(name, fmt.Errorf("stdin 读取失败: %w", err))
		}
		payload = b
	} else {
		b, err := os.ReadFile(*payloadFile)
		if err != nil {
			fail(name, fmt.Errorf("payload 文件 %s 读取失败: %w", *payloadFile, err))
		}
		payload = b
	}

	var env OpsEnvelope
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &env); err != nil {
			fail(name, fmt.Errorf("入站信封非合法 JSON: %w", err))
		}
	}

	result, decision, err := h(context.Background(), method, env.Payload)
	if err != nil {
		// 环境级失败：ok=false + error，exit 0（信封语义=显式失败，不静默、不假数据）。
		out := OpsResultEnvelope{OK: false, Error: err.Error()}
		writeEnvelope(&out)
		return
	}
	rb, rerr := json.Marshal(result)
	if rerr != nil {
		out := OpsResultEnvelope{OK: false, Error: fmt.Sprintf("result 序列化失败: %v", rerr)}
		writeEnvelope(&out)
		return
	}
	writeEnvelope(&OpsResultEnvelope{OK: true, Result: rb, Decision: decision})
}

// writeEnvelope 输出信封并 exit 0（成功与显式失败共用 exit 0，见包注释）。
func writeEnvelope(out *OpsResultEnvelope) {
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(out)
	os.Exit(0)
}

// fail 入站级失败（信封都造不出来）：stderr + exit 2（与 gh-ops 口径一致）。
func fail(name string, err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
	os.Exit(2)
}
