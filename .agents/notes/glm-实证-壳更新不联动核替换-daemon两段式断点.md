# 实证：更新只换壳、daemon 二进制不替换的断点定位

## 现象

关于页 / 托盘手动更新或自动更新后，MindX 壳（Electron App）升到新版本，`~/.mindx/bin/mindx` 智能主机二进制仍旧版。

## 本机一手证据链（Intel iMac20,1，darwin/amd64）

| 项 | 实测值 | 判读 |
|---|---|---|
| 运行中 daemon | PID 92553，`~/.mindx/bin/mindx daemon`，PPID=1（launchd，label `com.mindx.daemon`，KeepAlive=true），2.6.54 / commit b1d573ed | launchd 托管 |
| 磁盘二进制 | 2.6.54 / b1d573ed，46020960 B，mtime 12-02 22:19；`codesign --verify` = code object is not signed at all | 仍旧版、本地未签名构建 |
| 壳 App | `/Applications/MindX.app`，CFBundleShortVersionString 2.6.55；主可执行 x86_64 | 壳已换新 |
| 随包资源 | `Contents/Resources/mindx/`：`version.json`=2.6.55，`mindx-2.6.55-darwin-amd64.tar.gz`（20.1 MB）/ arm64 包；解出二进制 codesign valid、TeamIdentifier U5376BPQCH、带 runtime flag | 随包核产物签名完好，架构与本机匹配 |
| 持久暂存区 `~/.mindx/bin/.update/` | `mindx` 46394752 B（2.6.55 / b1d573e，可执行、`version` 正常）+ `version.json`=`{"version":"2.6.55"}`，mtime 12-03 00:54 | 两段式升级的 stage 段成功落盘 |
| 替换备份 | `bin/` 下无 `mindx.old`（InstallFromStage 成功 rename 必然留下该备份，刻意不删） | apply 段的二进制替换从未发生 |
| daemon.log / daemon.err.log | 最后一次 stop/start 为 12-02 22:19:07 stop → 22:19:36 ready；此后只有 presence 404 与 ws 连接/断开，无任何 bootout/stop/start/替换记录 | 停服→替换→重启整条 apply 未执行 |
| 历史崩溃报告 12-02 20:54 | 4 份 ips：1 份 `Code Signature Invalid / Invalid Page`，3 份 `DYLD rebase opcodes terminated early` | 旧事故：那次换上的产物签名/装载损坏，launchd 拉起即崩；与当前「根本没换上」是两套现象，勿混为一个根因。当前 2.6.55 产物签名已修好 |

## 两条并行更新通道（代码事实）

- **壳通道**：electron-updater。`checkForUpdates` 后台下载 → `update-downloaded` 置 ready → `installUpdateNow()` 调 `quitAndInstall(false,true)` 进程内重装 App。入口：托盘「重启并更新」、侧栏/气泡安装确认、退出兜底 `autoInstallOnAppQuit`。
- **核通道**：Electron 主进程调本机 CLI `mindx upgrade`。`stageDaemonUpgrade()` 只 `upgrade --stage`（暂存，服务不停）；`applyDaemonUpdate()` 才 `upgrade --yes`（停服 → rename 替换 → 拉起）。入口：关于页核「更新」按钮、托盘「更新智能主机」项、暂存就绪通知点击。

## 已实证的断点

1. **壳通道全程不联动核替换。** `installUpdateNow` 仅 quitAndInstall；`update-downloaded`/ready 回调只弹气泡提醒，没有任何一处调用 `applyCoreUpdate` / `applyDaemonUpdate`。全局 grep 确认壳安装前后无核 apply 钩子。
2. **新壳启动只 stage 不 apply。** 启动三处调 `ensureDaemonVersionCurrent()`，内部检测 `installed < bundled` 后仅 `stageDaemonUpgrade()` 暂存，注释明确「替换是用户权力，等用户确认」。暂存落盘（00:54 即来自此链）后，apply 必须再点一次独立的核入口。
3. 因此用户走最常见的壳更新入口（自动更新 / 「重启并更新」/ 退出时安装）时，行为就是：壳被重装、daemon 二进制原样保留，仅在后台把新版暂存就绪。文案上壳入口只说「更新应用」，感知上却像「更新了但主机没变」。

## 静态已排除的死路

- CLI 参数齐全：旧 `upgrade --help` 含 `--check/--stage/--yes/--from/--version`；`--from` 分支与暂存消费分支代码在位。
- 归档匹配：`bundledMindxArchive()` 按 `mindx-<MINDX_VERSION>-<goos>-<goarch>.tar.gz` 精确匹配，实证命中 amd64 包；`process.arch=x64`、壳 x86_64、CPU x86_64，架构一致。
- 暂存产物可执行、体积/魔数/签名校验通过，非 0 字节、非坏魔数。
- IPC 链路连通：preload `applyCore` → `mx:updater-core-apply` → `applyCoreUpdate` → `applyDaemonUpdate`，注册齐全，窗口来源校验无额外门禁。
- 降级保护 `CompareVersions(2.6.55, 2.6.54)>0` 通过；validateExecutable 通过。

## 未闭环缺口（需运行时日志才能判定，当前无证据支持也无证据排除）

独立点核「更新智能主机」/关于页核「更新」后，CLI 子进程是否真被 spawn；若被 spawn，在到达 `InstallFromStage` rename 之前哪一步早退。候选：`StopDaemon`（launchctl bootout）失败中止、spawn 起在错误路径、或子进程未被拉起。

- 取证障碍：`applyDaemonUpdate` 的 catch 只 `console.error('[daemon-update] ...')`，不落盘；打包 Electron 主进程 console 不写文件，macOS unified log 按进程名 `MindX`/`mindx` 近 24h 无 upgrade/bootout/daemon-update 记录；CLI 子进程 stdout/stderr 被 `execFileAsync` 接走，不进 daemon.log。
- 要闭环需先给核升级补一条落盘错误日志（时间戳 + 退出码 + stdout/stderr 尾部），再复现一次点核按钮取一手报错。

## 修复方向（待用户拍板，勿擅改）

- 壳安装完成后是否自动联动核 apply：两种取向——①壳重装重启后，启动静默链把「已暂存且版本落后」的核更新自动 apply（免二次点击）；②保持两段式，但在壳更新完成通知/关于页把核待更新态显式亮明，避免用户误以为已一起更新。
- 核升级失败必须落盘留痕（当前吞进 console，事后无法定位早退点）。
- 评估 KeepAlive=true 下 `bootout → rename → bootstrap` 的竞态：bootout 注销后 launchd 不再保活，但需确认 bootstrap 能在旧服务完全释放后重新拉起。

## 信号 → 行动

- 看到「壳版本已新、`~/.mindx/bin/mindx` 仍旧版、`.update/` 暂存就绪但无 `.old`」：先判 apply 未触发/未到 rename，不要先怀疑暂存产物损坏或签名。
- 排查核升级失败前，先补主进程/CLI 子进程的落盘错误日志；没有 stderr 原文不要断定是停服失败还是替换失败。

## 真机实测记录（iMac，darwin/amd64，2026-12-03）

- 主链路通过：运行实例 2.6.54（PID 92553）执行 `mindx upgrade --yes --from 随包归档 --version 2.6.55` → 停服 → `.old` 备份 → 安装归档产物 → 重启。新实例 43650，磁盘二进制 / RPC `server.version` / 1314 监听 / relay 接入 AgentHub 全部对齐 2.6.55（commit b1d573e, clean）。`.old` 在新核走到初始化成功后被 `CleanupBinaryBackup` 自动删除。新核初始化约 21s（加载 teams/models/providers/skills），壳侧 `waitDaemonUp` 90s 上界足够覆盖，前 6s 端口未起是加载慢不是崩溃。
- 实测暴露并已修复的缺陷：`runRollback` 初版先 `StopDaemon` 再判 `.old` 备份，无备份时把正在正常跑的服务 bootout 停掉却不拉起；bootout 后 `launchctl kickstart` 报 service not found，只能 `launchctl bootstrap gui/<uid> <plist>` 重新载入恢复。改为 `HasBackup()` 先判，无备份直接返回、不停服不替换；复测无备份时 PID 与 1314 端口全程不变。
- 版本依赖：回滚逻辑（`RollbackBackup` / `--rollback`）只存在于含改动的新构建 CLI。当前本机随包归档与线上 2.6.55 是旧构建，磁盘 CLI 不认 `--rollback`（unknown flag）；必须下次打包把含回滚代码的新核打进随包 tar.gz，运行 CLI 才带兜底。
- 未实测：①构造加载即崩溃的坏产物，验证回滚真能拉回 `.old` 旧核；②Electron 主进程内 `ensureDaemonVersionCurrent` 自动 apply（本次只跑通 CLI 命令链路，壳 TS 逻辑需重新打包或 dev 启动才执行）。

