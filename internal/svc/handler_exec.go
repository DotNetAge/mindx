package svc

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/DotNetAge/mindx/pkg/rpc"
)

const (
	execDefaultTimeout   = 30 * time.Second
	execDefaultMaxOutput = 1 << 20 // 1 MiB，单流输出上限
)

// handleExecRun 执行一条非交互式命令（通用通道，不绑定特定工具）。
// 不经 shell：cmd + args 数组原样交给 exec.CommandContext；继承进程环境并追加 env。
// 非零退出码返回 exit_code，不作为 RPC 错误；仅命令无法启动或整体超时才回 error。
func (d *Daemon) handleExecRun(ctx context.Context, params json.RawMessage) (any, error) {
	var p rpc.ExecRunParams
	if err := unmarshalParams(params, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Cmd) == "" {
		return nil, fmt.Errorf("cmd 不能为空")
	}

	timeout := execDefaultTimeout
	if p.TimeoutMs > 0 {
		timeout = time.Duration(p.TimeoutMs) * time.Millisecond
	}
	maxOutput := execDefaultMaxOutput
	if p.MaxOutput > 0 {
		maxOutput = p.MaxOutput
	}

	cwd := p.Cwd
	if cwd == "" {
		cwd = defaultFSHome()
	}
	absCwd, err := filepath.Abs(filepath.Clean(cwd))
	if err != nil {
		return nil, fmt.Errorf("invalid cwd: %w", err)
	}
	info, statErr := os.Stat(absCwd)
	if statErr != nil || !info.IsDir() {
		return nil, fmt.Errorf("cwd 不是目录: %s", absCwd)
	}

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, p.Cmd, p.Args...)
	cmd.Dir = absCwd
	env := os.Environ()
	for k, v := range p.Env {
		env = append(env, k+"="+v)
	}
	cmd.Env = env

	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	timedOut := runCtx.Err() != nil
	stdoutStr, outTrunc := truncateExecOutput(stdout.String(), maxOutput)
	stderrStr, errTrunc := truncateExecOutput(stderr.String(), maxOutput)

	result := rpc.ExecRunResult{
		ExitCode:  0,
		Stdout:    stdoutStr,
		Stderr:    stderrStr,
		TimedOut:  timedOut,
		Truncated: outTrunc || errTrunc,
	}

	if runErr != nil {
		if timedOut {
			return nil, fmt.Errorf("命令超时")
		}
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			return nil, fmt.Errorf("命令启动失败: %s", runErr)
		}
	}

	return result, nil
}

// truncateExecOutput 按字节截断到上限，并回退被切断的不完整 UTF-8 尾字节。
// 返回截断后的文本与是否发生截断。
func truncateExecOutput(s string, max int) (string, bool) {
	if len(s) <= max {
		return s, false
	}
	b := []byte(s)[:max]
	for len(b) > 0 && !utf8.RuneStart(b[len(b)-1]) {
		b = b[:len(b)-1]
	}
	return string(b), true
}
