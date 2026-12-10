package svc

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/DotNetAge/mindx/pkg/rpc"
)

func execTestDaemon() *Daemon { return &Daemon{} }

func TestExecRunEcho(t *testing.T) {
	d := execTestDaemon()
	raw := mustParams(t, rpc.ExecRunParams{Cmd: "echo", Args: []string{"hello"}})
	out, err := d.handleExecRun(context.Background(), raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	res := out.(rpc.ExecRunResult)
	if res.ExitCode != 0 {
		t.Fatalf("exit_code = %d, stderr = %s", res.ExitCode, res.Stderr)
	}
	if got := res.Stdout; got != "hello\n" {
		t.Fatalf("stdout = %q, want %q", got, "hello\n")
	}
	if res.TimedOut || res.Truncated {
		t.Fatalf("unexpected timeout/truncated: %+v", res)
	}
}

func TestExecRunNonZeroExit(t *testing.T) {
	d := execTestDaemon()
	raw := mustParams(t, rpc.ExecRunParams{Cmd: "false"})
	out, err := d.handleExecRun(context.Background(), raw)
	if err != nil {
		t.Fatalf("non-zero exit must not be RPC error: %v", err)
	}
	res := out.(rpc.ExecRunResult)
	if res.ExitCode == 0 {
		t.Fatalf("exit_code = 0, want non-zero")
	}
}

func TestExecRunCwd(t *testing.T) {
	d := execTestDaemon()
	dir := t.TempDir()
	absDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	raw := mustParams(t, rpc.ExecRunParams{Cmd: "pwd", Cwd: dir})
	out, err := d.handleExecRun(context.Background(), raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	res := out.(rpc.ExecRunResult)
	if res.ExitCode != 0 {
		t.Fatalf("exit_code = %d, stderr = %s", res.ExitCode, res.Stderr)
	}
	if got := trimNewline(res.Stdout); got != absDir {
		t.Fatalf("pwd = %q, want %q", got, absDir)
	}
}

func TestExecRunTimeout(t *testing.T) {
	d := execTestDaemon()
	raw := mustParams(t, rpc.ExecRunParams{Cmd: "sleep", Args: []string{"5"}, TimeoutMs: 200})
	_, err := d.handleExecRun(context.Background(), raw)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestExecRunMissingCommand(t *testing.T) {
	d := execTestDaemon()
	raw := mustParams(t, rpc.ExecRunParams{Cmd: "definitely-not-a-real-binary-xyz"})
	_, err := d.handleExecRun(context.Background(), raw)
	if err == nil {
		t.Fatal("expected launch failure error")
	}
}

func TestExecRunEmptyCmd(t *testing.T) {
	d := execTestDaemon()
	raw := mustParams(t, rpc.ExecRunParams{})
	if _, err := d.handleExecRun(context.Background(), raw); err == nil {
		t.Fatal("expected empty cmd error")
	}
}

func trimNewline(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}
