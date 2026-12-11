package setup

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/DotNetAge/mindx/internal/core"
)

// DaemonStatus represents the current state of the MindX daemon service.
type DaemonStatus int

const (
	DaemonUnknown      DaemonStatus = iota // Could not determine status
	DaemonRunning                          // Service is active and listening
	DaemonStopped                          // Service is registered but not running
	DaemonNotInstalled                     // No daemon registration found
)

func (s DaemonStatus) String() string {
	switch s {
	case DaemonRunning:
		return "running"
	case DaemonStopped:
		return "stopped"
	case DaemonNotInstalled:
		return "not installed"
	default:
		return "unknown"
	}
}

// CheckDaemon returns the current daemon status.
func CheckDaemon() (DaemonStatus, error) {
	workspaceDir := core.DefaultUserPrefsDir()

	// Sandbox environments use their own service managers.
	if method := getInstallMethod(workspaceDir); method != "" {
		switch method {
		case "snapctl":
			return checkDaemonSnap()
		case "dbus":
			return checkDaemonFlatpak()
		}
	}

	switch runtime.GOOS {
	case "darwin":
		return checkDaemonMacOS(workspaceDir)
	case "linux":
		return checkDaemonLinux()
	default:
		return DaemonUnknown, fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// StartDaemon starts the registered daemon service.
// Returns an error if the daemon is not installed or cannot be started.
func StartDaemon() error {
	workspaceDir := core.DefaultUserPrefsDir()

	if method := getInstallMethod(workspaceDir); method != "" {
		switch method {
		case "snapctl":
			return startDaemonSnap()
		case "dbus":
			return fmt.Errorf("flatpak daemon is D-Bus-activated; it starts on-demand automatically")
		}
	}

	switch runtime.GOOS {
	case "darwin":
		return startDaemonMacOS(workspaceDir)
	case "linux":
		return startDaemonLinux()
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// StopDaemon stops the currently running daemon service.
// Returns an error if the daemon cannot be stopped or was not installed.
func StopDaemon() error {
	workspaceDir := core.DefaultUserPrefsDir()

	if method := getInstallMethod(workspaceDir); method != "" {
		switch method {
		case "snapctl":
			return stopDaemonSnap()
		case "dbus":
			return fmt.Errorf("flatpak daemon is D-Bus-activated; it stops automatically when idle")
		}
	}

	switch runtime.GOOS {
	case "darwin":
		return stopDaemonMacOS(workspaceDir)
	case "linux":
		return stopDaemonLinux()
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// ── macOS ───────────────────────────────────────────────────────────────────

const macosLaunchdLabel = "com.mindx.daemon"

func startDaemonMacOS(workspaceDir string) error {
	agentPlist := filepath.Join(os.Getenv("HOME"), "Library", "LaunchAgents", "com.mindx.daemon.plist")
	if _, err := os.Stat(agentPlist); os.IsNotExist(err) {
		return fmt.Errorf("daemon plist not found at %s — run 'mindx install' first", agentPlist)
	}
	service := fmt.Sprintf("gui/%d/%s", os.Getuid(), macosLaunchdLabel)

	// Phase 1: Clean up any stale registration.
	// A successful bootout means launchd had a ghost entry; wait for it to fully release.
	if out, err := exec.Command("launchctl", "bootout", service).CombinedOutput(); err == nil {
		time.Sleep(300 * time.Millisecond)
	} else {
		// bootout failed — service might not be registered at all, which is fine.
		// But if the output hints at a stale/ghost state (e.g. crash-loop), force-unload.
		outStr := string(out)
		if strings.Contains(outStr, "Could not find service") ||
			strings.Contains(outStr, "not found") {
			// Truly not registered — proceed to bootstrap directly.
		} else {
			// Ghost/stale state: try forced removal via unload (legacy API) as fallback.
			_ = exec.Command("launchctl", "unload", agentPlist).Run()
			time.Sleep(200 * time.Millisecond)
		}
	}

	// Phase 2: Attempt bootstrap.
	cmd := exec.Command("launchctl", "bootstrap", fmt.Sprintf("gui/%d", os.Getuid()), agentPlist)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil // Success on first try.
	}

	outStr := string(out)

	// Phase 3: Recovery — macOS launchctl bootstrap commonly fails with
	// exit status 5 / "Input/output error" when launchd has an inconsistent
	// internal state for this label (stale pidfile, ghost registration, etc.).
	// Aggressive cleanup + retry usually resolves it.
	isBootstrapIOErr := strings.Contains(outStr, "Input/output error") ||
		strings.Contains(outStr, "exit status 5") ||
		strings.Contains(outStr, "already bootstrapped") ||
		strings.Contains(outStr, "service already loaded")

	if isBootstrapIOErr {
		_ = exec.Command("launchctl", "bootout", service).Run()
		time.Sleep(500 * time.Millisecond)

		retryCmd := exec.Command("launchctl", "bootstrap", fmt.Sprintf("gui/%d", os.Getuid()), agentPlist)
		if _, retryErr := retryCmd.CombinedOutput(); retryErr == nil {
			return nil
		}

		_ = exec.Command("launchctl", "unload", agentPlist).Run()
		time.Sleep(500 * time.Millisecond)

		finalCmd := exec.Command("launchctl", "bootstrap", fmt.Sprintf("gui/%d", os.Getuid()), agentPlist)
		if _, finalErr := finalCmd.CombinedOutput(); finalErr == nil {
			return nil
		}

		// All launchctl attempts exhausted. Fall through to direct-process fallback.
		fmt.Fprintf(os.Stderr, "⚠  launchctl bootstrap failed after 3 attempts, falling back to direct process start\n")
	}

	// Phase 4: Fallback — start daemon directly when launchctl is unavailable.
	return startDaemonDirect(workspaceDir)
}

// startDaemonDirect launches the mindx daemon as an OS-level background process,
// bypassing launchctl entirely. Used as fallback when launchctl bootstrap
// fails repeatedly (e.g. sandbox, restricted environment, or persistent launchd I/O errors).
//
// The daemon runs as a detached child process — it won't be managed by launchd
// (no auto-restart on crash, no login auto-start), but it will be functional.
func startDaemonDirect(workspaceDir string) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}

	logDir := filepath.Join(workspaceDir, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return fmt.Errorf("创建日志目录失败（%s）：%w", logDir, err)
	}

	cmd := exec.Command(exePath, "daemon")
	cmd.Dir = workspaceDir
	setDetachAttrs(cmd)

	// 打开失败必须当场返回：以前忽略错误后把 nil *os.File 交给 cmd.Stdout，
	// exec.Start() 取文件描述符时直接 panic，用户只看到崩溃而非原因。
	stdoutF, err := os.OpenFile(filepath.Join(logDir, "daemon.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("打开日志文件失败（%s）：%w", filepath.Join(logDir, "daemon.log"), err)
	}
	defer func() { _ = stdoutF.Close() }()

	stderrF, err := os.OpenFile(filepath.Join(logDir, "daemon.err.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("打开错误日志失败（%s）：%w", filepath.Join(logDir, "daemon.err.log"), err)
	}
	defer func() { _ = stderrF.Close() }()

	cmd.Stdout = stdoutF
	cmd.Stderr = stderrF

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start daemon process: %w", err)
	}

	// Verify the child is still alive before detaching.
	// Wait up to 2s for early crashes (port conflict, bad config, missing deps).
	alive := false
	for i := 0; i < 4; i++ {
		time.Sleep(500 * time.Millisecond)
		if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
			return fmt.Errorf("daemon process exited unexpectedly after %dms; check logs:\n  %s\n  %s",
				(i+1)*500,
				filepath.Join(logDir, "daemon.log"),
				filepath.Join(logDir, "daemon.err.log"))
		}
		// Process still running after first check — likely healthy.
		if i == 0 {
			alive = true
		}
	}
	if !alive {
		return fmt.Errorf("daemon process exited within 500ms of startup; check logs:\n  %s\n  %s",
			filepath.Join(logDir, "daemon.log"),
			filepath.Join(logDir, "daemon.err.log"))
	}

	// Detach: release the process so it outlives the parent.
	_ = cmd.Process.Release()

	fmt.Fprintln(os.Stderr, "  Daemon started via direct process (not launchd-managed).")

	// Attempt to repair launchd registration in background so that
	// future boots / restarts use the normal managed path.
	go func() {
		time.Sleep(2 * time.Second) // give the direct process time to settle
		if err := setupDaemonMacOS(workspaceDir, exePath); err != nil {
			fmt.Fprintf(os.Stderr, "  ⚠  Could not repair launchd registration: %v\n", err)
			fmt.Fprintln(os.Stderr, "     Run 'mindx install' to fix manually.")
			return
		}
		fmt.Fprintln(os.Stderr, "  ✅ Launchd registration repaired — daemon will auto-start on next login.")
	}()

	return nil
}

func startDaemonLinux() error {
	cmd := exec.Command("systemctl", "--user", "start", linuxServiceName+".service")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl start: %w\n%s", err, string(out))
	}
	return nil
}

func checkDaemonMacOS(workspaceDir string) (DaemonStatus, error) {
	cfg, err := core.LoadMindxConfig(workspaceDir)
	if err != nil || !cfg.Daemon.Installed {
		// 即使配置标记未安装，也通过 launchctl 实际检查（plist 可能已被手动安装）
		_ = cfg
	}

	// Primary check: launchd-managed service.
	cmd := exec.Command("launchctl", "print", fmt.Sprintf("gui/%d/%s", os.Getuid(), macosLaunchdLabel))
	out, err := cmd.CombinedOutput()
	if err == nil && strings.Contains(string(out), "state = running") {
		return DaemonRunning, nil
	}

	// Fallback check: daemon may have been started directly (bypassing launchd).
	// Look for a running process matching our executable + "daemon" argument.
	exePath, _ := os.Executable()
	pgrep := exec.Command("pgrep", "-f", exePath+" daemon")
	if pgrepOut, pgrepErr := pgrep.CombinedOutput(); pgrepErr == nil {
		if strings.TrimSpace(string(pgrepOut)) != "" {
			return DaemonRunning, nil
		}
	}

	return DaemonStopped, nil
}

func stopDaemonMacOS(workspaceDir string) error {
	service := fmt.Sprintf("gui/%d/%s", os.Getuid(), macosLaunchdLabel)

	// Primary: try launchd-managed shutdown.
	cmd := exec.Command("launchctl", "bootout", service)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}

	outStr := string(out)

	// If launchctl says "no such process", the daemon may have been
	// started via direct-process fallback. Fall back to SIGTERM.
	isNoSuchProcess := strings.Contains(outStr, "No such process") ||
		strings.Contains(outStr, "exit status 3") ||
		strings.Contains(outStr, "not found")

	if isNoSuchProcess {
		return stopDaemonDirect()
	}

	return fmt.Errorf("launchctl bootout: %w\n%s", err, outStr)
}

// stopDaemonDirect terminates a daemon that was started outside of launchd
// (e.g. via startDaemonDirect fallback). Sends SIGTERM first, then
// SIGKILL after a grace period if the process hasn't exited.
func stopDaemonDirect() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}

	pgrep := exec.Command("pgrep", "-f", exePath+" daemon")
	pids, pgrepErr := pgrep.CombinedOutput()
	if pgrepErr != nil || strings.TrimSpace(string(pids)) == "" {
		fmt.Fprintln(os.Stderr, "  No running daemon process found.")
		return nil // Already stopped — not an error.
	}

	// Parse PIDs and send SIGTERM to each.
	pidStrs := strings.Fields(strings.TrimSpace(string(pids)))
	for _, pidStr := range pidStrs {
		pid := parseIntSafe(pidStr)
		if pid <= 0 {
			continue
		}
		if proc, perr := os.FindProcess(pid); perr == nil {
			_ = proc.Signal(syscall.SIGTERM)
			fmt.Fprintf(os.Stderr, "  Sent SIGTERM to daemon PID %d\n", pid)
		}
	}

	// Wait up to 3 seconds for graceful exit.
	for i := 0; i < 6; i++ {
		time.Sleep(500 * time.Millisecond)
		recheck := exec.Command("pgrep", "-f", exePath+" daemon")
		if out, _ := recheck.CombinedOutput(); strings.TrimSpace(string(out)) == "" {
			fmt.Fprintln(os.Stderr, "  Daemon stopped gracefully.")
			return nil
		}
	}

	// Force kill if still alive.
	for _, pidStr := range pidStrs {
		pid := parseIntSafe(pidStr)
		if pid <= 0 {
			continue
		}
		if proc, perr := os.FindProcess(pid); perr == nil {
			_ = proc.Signal(syscall.SIGKILL)
			fmt.Fprintf(os.Stderr, "  Sent SIGKILL to daemon PID %d\n", pid)
		}
	}

	fmt.Fprintln(os.Stderr, "  Daemon force-stopped.")
	return nil
}

// ── Linux ────────────────────────────────────────────────────────────────────

const linuxServiceName = "mindx"

func checkDaemonLinux() (DaemonStatus, error) {
	if !systemdUserAvailable() {
		// 无 systemd 环境（典型：未启用 systemd 的 WSL）：服务注册判定通道不存在，
		// 走 systemctl 必然恒判 NotInstalled，把运行中的 daemon 报成未安装——壳向导门
		// 因此每次启动重弹、doctor 端口检查误报占用。按进程事实兜底判活。
		return daemonProcAlive(), nil
	}
	cmd := exec.Command("systemctl", "--user", "is-active", linuxServiceName+".service")
	out, err := cmd.CombinedOutput()
	if err != nil {
		check := exec.Command("systemctl", "--user", "list-unit-files", linuxServiceName+".service")
		if _, checkErr := check.CombinedOutput(); checkErr != nil {
			return DaemonNotInstalled, nil
		}
		return DaemonStopped, nil
	}
	status := string(out)
	if status == "active\n" || status == "activating\n" {
		return DaemonRunning, nil
	}
	return DaemonStopped, nil
}

// systemdUserAvailable 判定 systemd 用户会话是否可用：/run/systemd/system 存在
// 且 systemctl 可寻，二者缺一即视为无 systemd（判定通道不存在，而非服务未安装）。
func systemdUserAvailable() bool {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return false
	}
	_, err := exec.LookPath("systemctl")
	return err == nil
}

// daemonProcAlive 扫描 /proc 按 cmdline 识别 mindx daemon 本体（形如
// <路径>/mindx daemon）。进程事实比端口探测强：1314 可被任意程序占用，
// 端口存活不能作为 daemon 判据；无 systemd 环境的运行与否以此为准。
func daemonProcAlive() DaemonStatus {
	return daemonProcAliveAt("/proc")
}

func daemonProcAliveAt(procRoot string) DaemonStatus {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return DaemonNotInstalled
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name[0] < '0' || name[0] > '9' {
			continue
		}
		data, err := os.ReadFile(filepath.Join(procRoot, name, "cmdline"))
		if err != nil || len(data) == 0 {
			continue
		}
		fields := strings.Split(strings.TrimRight(string(data), "\x00"), "\x00")
		// 二进制名必须整段命中（裸名 mindx 或路径以 /mindx 结尾），防止 xxxmindx 之类后缀误命中
		isMindxBin := fields[0] == "mindx" || strings.HasSuffix(fields[0], "/mindx")
		if len(fields) >= 2 && isMindxBin && fields[1] == "daemon" {
			return DaemonRunning
		}
	}
	return DaemonNotInstalled
}

func stopDaemonLinux() error {
	cmd := exec.Command("systemctl", "--user", "stop", linuxServiceName+".service")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl stop: %w\n%s", err, string(out))
	}
	return nil
}

// ── Helpers ─────────────────────────────────────────────────────────────────

// parseIntSafe parses a string as an integer. Returns 0 on failure (never panics).
func parseIntSafe(s string) int {
	var n int
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
	}
	return n
}

// ── Install method helpers ───────────────────────────────────────────────

// getInstallMethod returns the daemon install method from config, or empty
// string if not set / config unreadable (fall through to OS default).
func getInstallMethod(workspaceDir string) string {
	cfg, err := core.LoadMindxConfig(workspaceDir)
	if err != nil {
		return ""
	}
	return cfg.Daemon.InstallMethod
}

// ── Snap daemon control (snapctl) ────────────────────────────────────────

func checkDaemonSnap() (DaemonStatus, error) {
	out, err := exec.Command("snapctl", "services", "mindx.daemon").CombinedOutput()
	if err != nil {
		return DaemonNotInstalled, nil
	}
	s := string(out)
	if strings.Contains(s, "active") {
		return DaemonRunning, nil
	}
	return DaemonStopped, nil
}

func startDaemonSnap() error {
	out, err := exec.Command("snapctl", "start", "mindx.daemon").CombinedOutput()
	if err != nil {
		return fmt.Errorf("snapctl start: %w\n%s", err, string(out))
	}
	return nil
}

func stopDaemonSnap() error {
	out, err := exec.Command("snapctl", "stop", "mindx.daemon").CombinedOutput()
	if err != nil {
		return fmt.Errorf("snapctl stop: %w\n%s", err, string(out))
	}
	return nil
}

// ── Flatpak daemon control (D-Bus) ───────────────────────────────────────

func checkDaemonFlatpak() (DaemonStatus, error) {
	// Flatpak daemon is D-Bus-activated — it's "running" if the D-Bus name is owned.
	cmd := exec.Command("busctl", "--user", "get-name-owner", "com.dotnetage.MindX.Daemon")
	if out, err := cmd.CombinedOutput(); err == nil && len(strings.TrimSpace(string(out))) > 0 {
		return DaemonRunning, nil
	}
	// busctl may not be available inside flatpak; fall back to process check.
	exePath, _ := os.Executable()
	pgrep := exec.Command("pgrep", "-f", exePath+" daemon")
	if pgrepOut, pgrepErr := pgrep.CombinedOutput(); pgrepErr == nil && strings.TrimSpace(string(pgrepOut)) != "" {
		return DaemonRunning, nil
	}
	return DaemonStopped, nil
}
