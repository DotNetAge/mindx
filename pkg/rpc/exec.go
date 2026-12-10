package rpc

import "encoding/json"

// ExecRunParams 是 exec.run 的入参：通用非交互式命令执行，面向所有调用方。
// 命令不经过 shell，cmd 为可执行名或路径，args 为参数数组原样传递。
type ExecRunParams struct {
	Cmd       string            `json:"cmd"`
	Args      []string          `json:"args,omitempty"`
	Cwd       string            `json:"cwd,omitempty"`
	Env       map[string]string `json:"env,omitempty"`
	TimeoutMs int               `json:"timeout_ms,omitempty"` // 超时毫秒，0 取默认 30s
	MaxOutput int               `json:"max_output,omitempty"` // 单流输出字节上限，0 取默认 1MiB
}

// ExecRunResult 是 exec.run 的返回结果。非零退出码不作为 RPC 错误，由调用方按 exit_code 处理。
type ExecRunResult struct {
	ExitCode  int    `json:"exit_code"`
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	TimedOut  bool   `json:"timed_out"`
	Truncated bool   `json:"truncated"`
}

// ExecRun 执行一条非交互式命令。
func (c *Client) ExecRun(p ExecRunParams) (json.RawMessage, error) {
	return c.CallWithTimeout("exec.run", p)
}
