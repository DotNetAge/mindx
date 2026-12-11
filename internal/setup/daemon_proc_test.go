package setup

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDaemonProcAliveAt 验证无 systemd 环境的进程兜底判活：按 /proc/<pid>/cmdline
// 识别 mindx daemon 本体（<路径>/mindx daemon），与端口无关。
func TestDaemonProcAliveAt(t *testing.T) {
	mkProc := func(t *testing.T, pid, cmdline string) string {
		t.Helper()
		root := t.TempDir()
		dir := filepath.Join(root, pid)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "cmdline"), []byte(cmdline), 0o644); err != nil {
			t.Fatal(err)
		}
		return root
	}

	// daemon 本体在跑（客户实况形态：/usr/local/bin/mindx daemon，NUL 分隔）
	running := mkProc(t, "14", "/usr/local/bin/mindx\x00daemon\x00")
	if got := daemonProcAliveAt(running); got != DaemonRunning {
		t.Errorf("mindx daemon process: got %v, want DaemonRunning", got)
	}

	// 裸名调用（PATH 直呼 mindx daemon）
	bare := mkProc(t, "21", "mindx\x00daemon\x00")
	if got := daemonProcAliveAt(bare); got != DaemonRunning {
		t.Errorf("bare mindx daemon: got %v, want DaemonRunning", got)
	}

	// 后缀撞名不得误命中（如 /opt/notmindx daemon）
	impostor := mkProc(t, "33", "/opt/notmindx\x00daemon\x00")
	if got := daemonProcAliveAt(impostor); got != DaemonNotInstalled {
		t.Errorf("suffixed impostor: got %v, want DaemonNotInstalled", got)
	}

	// 端口被无关程序占用（1314 探活的反例）：cmdline 与 daemon 无关
	foreign := mkProc(t, "99", "nginx\x00worker\x00")
	if got := daemonProcAliveAt(foreign); got != DaemonNotInstalled {
		t.Errorf("foreign process: got %v, want DaemonNotInstalled", got)
	}

	// daemon 二进制不带 daemon 子命令（如 CLI status 调用自身）不算运行
	cliOnly := mkProc(t, "7", "/usr/local/bin/mindx\x00status\x00")
	if got := daemonProcAliveAt(cliOnly); got != DaemonNotInstalled {
		t.Errorf("mindx CLI non-daemon: got %v, want DaemonNotInstalled", got)
	}

	// /proc 根不存在：不可判定即未安装
	if got := daemonProcAliveAt(filepath.Join(t.TempDir(), "nonexistent")); got != DaemonNotInstalled {
		t.Errorf("missing proc root: got %v, want DaemonNotInstalled", got)
	}
}
