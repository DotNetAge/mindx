# TODO

## runtime/AGENTS.md 修订待发布（2026-11-17 评审定稿，结论见 .agents/notes/2026-11-17-glm-决策-runtimeAGENTS评审修订与遗留在途改动.md）

- [ ] 与下次发版合并窗口同步释放 runtime/AGENTS.md 评审修订（规则裁决序、高风险收窄、先查证条款、AskUser 合并等 8 处）：同步 = 在飞会话 KV 前缀全量失效，须用户授权且禁止单独 cp 到 ~/.mindx/。验收：发版后 `diff -q mindx/runtime/AGENTS.md ~/.mindx/AGENTS.md` 一致。卡点：工作区混有自省体系升级等在途改动，提交时需确认整体去留

## 存量治理（2026-11-17 定案：先修造物主再治理存量，定案依据见 .agents/notes/2026-11-17-glm-决策-空心Agent判据与派工阶梯量化定案.md；估算定档章法已收编 goal-planner v0.2.0 第二步作共用能力，dispatch-gate/scheduler 独立技能已删除）

- [ ] 存量治理：改写 bega-lead 等 leader SOUL 为「估算+阶梯派工+抽查验证自己动手」范式（章法见 goal-planner 的「派工前估算定档」）；盘点本地与市场 skills≤1 空心 Agent，逐个评估补技能/改职责/撤编

## 单元测试补缺（覆盖率规划 2026-11-15，基线：go test -cover 全量，svc 包 17.9%；P0 后 25.2%；P1 svc handler 批量补齐后 42.6%）

- [ ] scheduled_exec.go runBackgroundTurn 全链路（排队取消/真实轮次执行）与 handler_device.go 剩余分支（device.scan mDNS、互信凭据领取、handshake 外部令牌路径）、mail 收发正向路径需集成夹具（真实 Runtime/模型/市场服务端），单元层已覆盖可达分支；svc 现状：handler_device 49.4%、handler_mail 61.9%、mail_dispatcher 30%、scheduled_exec 32.9%；另 internal/commands 的 handleAgents/Models/Skills/JobList/Compact 成功路径与 handleHelp 同因（需真实 gateway Server + WS 客户端才能命中 RespondWithType/ctx.Server()），包覆盖 74.8%；P1 svc handler 补齐后新增集成账：fetchSiliconFlowPricing/fetchRate*（价格页与汇率 URL 硬编码，进程缓存分支已覆盖）、wireAskEvents/AskBuilder（需完整 agent 运行时）、handler_fs.go handleFSReveal 成功路径（真弹 Finder）
- [ ] i18n 缺陷待决策：系统 locale 为 en_US.UTF-8 时 ResolveTag 落回简体中文而非英文（locale.go matchTag 只特判中文，base "en" 匹配失败）——需用户拍板英文 locale 用户是否应得英文 UI；修复后同步更新 i18n_test.go 中标记「已知缺陷」的断言。已顺手修复：LanguageName 对 zh-Hant 标签误显示「简体中文」（设置页语言列表），已补 zh-Hant/zh-MO 前缀判断并测试
- [ ] P1 MCP 子系统：internal/mcp manager.go（0%）/handler.go/rpc.go/tool.go/client.go（6.2%）；可参照 pool/config 既有测试套路
- [ ] P1 基础设施：internal/core workspace.go（12.5% ExtractWorkspace/SyncRuntimeAssets，runtime 铁律执行者）、llmcaller、changes、file_version、bootstrap；pkg/session file_token_usage_store.go（0%）、migrate、routed_store
- [ ] 明确不强补：internal/client TUI 组件、internal/setup wizard、cmd/ 薄壳、pkg/rpc 声明层、examples/、appicon（低 ROI，规划内不做）

- [ ] 壳侧采纳 terminal.start 的 session_id 参数：daemon 已支持 cwd 解析顺序 = 显式 cwd > 会话 project_dir > daemon cwd，但壳不传 session_id 时仍落 daemon 进程 cwd（launchd 下通常是 /）——mindx-work / mindx-desktop 打开终端时带上当前会话 ID
- [ ] 会话标题提炼 + 轮词元统计已落地待实机验收：`make restart`（吃进 goharness v0.2.54 的 Usage 回填）后 ①新建会话发首问看侧栏标题为提炼标题；②跑一次未绑定会话的调度任务看任务会话标题；③对话含工具调用的轮次末尾出现词元统计行；④重新加载该历史会话，统计行仍在（恢复链路读 token_usage）。注意 make restart 会中断运行中的会话，挑空闲时机执行
- [ ] 会话绑定 agent 抢答修复待实机验收（与上条共用一次 make restart）：user.message 新增 agent_name 载荷（mindx-work 发送时携带输入框选定 agent），daemon 按「@目标 > 载荷 agent_name > 会话绑定 agent_name > 全局当前 agent」裁定执行者。验收：①与大秘聊完，AgentSelector 切到从未聊过的梁工直接发消息，应答者必须是梁工；②选中梁工会话内继续聊，应答者仍为梁工

## 市场包血统与升级链路（定案：mindx-market/docs/设计定案-市场包血统与升级链路.md）

已落地（L1 血统字段 / L2 打包自增与发布闸 / L2.5 按版本下载 / L3 升级 RPC 与 CLI / L4 市场货架可更新态 / L5 存量纳管 adopt + Agent 工具 BundleUpgrade），验证见 .agents/notes/assistant-事实-市场包升级链路落地与两道闸.md。以下是**明确留下的边界**，不是未做完：

- [ ] 团队升级粒度：当前是整队一个决定——任一成员被改过，整队走「保留 / 覆盖」。逐成员跳过（未改的成员照升、改过的单个跳过）需要在 `bundle.Install` 增加 per-member skip 语义，属安装器能力扩展；在「不做三方合并」的前提下，整队覆盖是保守正确的一侧（不会留下半新半旧的团队），要细粒度再单独立项
- [ ] 存量纳管的判据边界：`bundle.adopt` 只在「定义文件能对上某一版」时写版本号，对不上就不写（认不出来）；社区无同名包的本地自建包按 `1.0.0` 起版。已知取舍：①技能包内副本不参与比对（技能有自己的版本链），只改过 Agent 级技能副本不会被判为「改过」；②自建包起版 1.0.0 后若上架、且社区已有同号不同内容，服务端会按「版本号终身绑定」返回 409，届时需发 1.0.1
- [ ] 服务端发版顺序（已知事实，留作发布检查项）：按版本下载端点在 market-server 里，必须先部署服务端再发客户端；服务端未升级时 `DownloadVersion` 404 → 内容闸降级为「无法判定」→ 升级要求用户确认，不会静默误覆盖

## 桌面端账号 Hub 直连（2026-12-01，经验见 .agents/notes/glm-experience-account-hub-desktop-direct-connect.md）

- [x] ~~真实 Hub 环境联调两台桌面端互控（拨号 phone 角色 + target）~~ 方案已否决：桌面端不走 Hub 中继、不打洞、跨网段不兜底；桌面互连仅同网段按对端上报的私网地址直连，拨号副通道（phoneDial/DialPhone/HangupPhone/SetDialBridge）与 hub_info/hub_dial/hub_hangup handler 及注册项已移除。手机上行通路保留。
- [x] 实证「在线 MBP 被判离线」根因：MBP daemon 2.6.49（commit 8124274，11/26 构建）是 b9239e90 的祖先，缺默认官方源 Hub 地址回落；旧版 `MarketActiveBase/MarketAPIBase` 为空、`deriveRelayHubURL` 不回落 `DefaultMarketBase` → hubURL 空 → 上行注册通道不启动 → 服务端注册表无记录 → `/devices` IsOnline miss 判 offline。本机 2.6.54 含修复、RPC 实证 online=true。1314 端口局域网开放、hostname 正确，排除未开机/未跑
- [ ] MBP（192.168.31.27，hostname liangrukundeMBP）升级 daemon 到含 b9239e90 的 ≥2.6.54 并重启，验收注册表上线、连接页转在线；升级前本机无法跨机握手取其 relay 日志（设备闸），以升级后回执为准
- [ ] 待真机验证：① 设备列表 10s 轮询刷新、离线设备保留「尝试连接」入口（后端回"这台设备当前离线"人话提示），待联调确认交互；② 版本守护改为 RPC 探运行进程版本后，实机验证「磁盘已换新、旧进程未重启」场景能被检出并触发升级（当前本机进程=磁盘，未走旧进程路径）
- [x] 审计遗留：`market.account.hub_info/hub_dial/hub_hangup` handler 与注册表项、guard 白名单随撤拨号一并删除；DEPLOY.md 已按新定案重写（同网段直连 + SSH 隧道无头兜底，桌面不经 Hub 中继、跨网段不兜底）；前端「添加连接」手动地址 + 配对码入口已补回 DeviceSheet，`setRemoteUrl` 同时服务列表直连与手动连接。
- [ ] mDNS 已加 `enable_mdns` 配置开关、默认关闭；`device.scan` RPC 与 discovery 包仍保留（iOS 同网段兜底 + 非默认端口发现依赖）。后续若确认 iOS 也全量走中继，再评估删除 discovery 包与 device.scan
- [x] 设备活跃时间心跳回写（2026-12-02 代码闭环，未打包上线）：服务端新增鉴权 `POST /clients/presence`（body `client_id/device_name/platform`，校验后 `TouchClient` 回写 `last_seen_at`）；daemon 登录后 60s 周期上报（首轮延迟 20s，失败仅 Debug 下轮重试），`MarketClient.Presence` 方法 + `svc/startPresenceLoop`，挂载在 `startMailLoop` 旁。online 仍由 Hub 注册表判定，与 last_seen 解耦。daemon `go build/vet/test`、服务端 `build/vet/test` 均绿；线上正式 daemon 仍跑旧 2.6.54，需下次打包重启才生效
- [x] 本机上行 relay 约 51s 反复重连（2026-12-02 已定位，客户端侧规避落地，未打包上线）：补退出原因日志后取证为 `write_ping_failed: websocket: write timeout`，连接存活正好 50.0s（首个 ping tick 触发）。对照实验：pingPeriod 改 15s/20s 连接分别稳保 90s/70s 不断，50s 版本每周期必断 → 结论：外部链路（生产 Caddy 或上游）存在约 50s 空闲连接回收阈值，50s 心跳踩线被静默掐断，下次写 ping 暴露为写超时。已排除多副本顶替、mihomo TUN 劫持、纯 WriteControl deadline 初值、RPC 方法漏注册。客户端规避：pingPeriod 50s→20s；`WriteControl` deadline 由 `time.Now()` 改 `time.Now().Add(writeWait)`；readPump 补显式 PingHandler 回 Pong 并续期读超时。**未最终定界**：服务端断开日志/抓包在不可达生产机（本机无 sudo、不索要凭据），中间层阈值归属待上生产核对 `/etc/caddy/Caddyfile` reverse_proxy 空闲/读写超时与上游节点超时

## 无头实例账号登录（设备码 CLI 授权）

- [ ] 真机联调：服务器（无界面 CLI 实例）跑 `mindx login` → 终端出授权链接 → 另一台已登录设备浏览器确认 → 服务器 daemon 拿到自己的 token 并 bind 设备身份、出现在账号设备列表；验证 done/error/超时三态文案

## 桌面端更新链路（证据见 .agents/notes/glm-实证-壳更新不联动核替换-daemon两段式断点.md）

- [ ] 坏产物回滚真机演练：构造一个加载即崩溃的二进制替换上去，验证 `applyUpgrade`/`upgrade --rollback` 能用 `.old` 备份拉回旧核并恢复 1314 网关；验收：回滚后 RPC `server.version` 为旧版本、端口 LISTEN、无残留崩溃循环。当前仅验证了成功升级主链路与无备份回滚不误停服务
- [ ] 壳侧 TS 联动真机验收：重新打包壳（或 dev 启动 Electron），在本机核落后随包锚定时触发启动，验证 `ensureDaemonVersionCurrent` 自动 `applyDaemonUpdate`、免二次点击；当前真机只验证了 CLI `upgrade --yes --from` 主链路，Electron 主进程内的 ensure 逻辑未跑过
- [ ] 回滚能力随下次打包发布进随包归档与磁盘核：当前本机归档与线上 2.6.55 为旧构建，不含 `--rollback` 与 `RollbackBackup`；下次打包需把含回滚代码的新核打进随包 tar.gz，运行 CLI 才带兜底
- [ ] 历史 20:54 崩溃报告签名/装载损坏成因定界（打包流程或 quarantine 属性处理）；`daemon-update.err.log` 留痕格式待一次真实失败样本核对可读性



