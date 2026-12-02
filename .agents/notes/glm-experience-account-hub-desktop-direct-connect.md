# 经验：桌面端互连连路改为账号 Hub 直连，废弃局域网扫描

## 信号与结论

- 问题：Mac↔Mac / PC↔PC 互连不可用；mDNS 组播在部分路由器被过滤，扫描不可靠。
- 方案：不再扫网内机器，同账号下在线设备经云端 Hub 直连。既有 daemon 上行注册通道
  （RelayManager，RoleDaemon）已在跑；新增一条主动呼入副通道（RolePhone + target 寻址），
  复用 Hub 现成的 phone→daemon 路由与二进制帧桥接。

## 下次看到同类信号时的行动

- 要新增「主动呼入」角色通道：先查 `internal/channel` 是否已有同类上行/呼入管理器，
  沿用其建桥（dialGateway/handshakeLocalConn）、泵与回帧结构，不要另造鉴权流程。
- 拨号鉴权令牌只留在 daemon 侧；渲染层 RPC 只传目标设备名，令牌不下发 UI。
- Hub 寻址键是设备名（`c.device`），不是 client_id；该键与服务端 `device_name` 都来自
  `core.MarketDeviceMeta()`（`os.Hostname()` 口径），拨号点击项必须传服务端 `device_name`，
  两端同源才能命中注册表。
- 呼入会话要随上行注册通道断开一并回收（RelayManager.runLoop 里 HangupPhone），
  否则上行桥断后残留挂死会话。
- 离线判定由 Hub 回执：`target_online` 即就绪，`peer_offline`/`error` 判负；
  错误文案给人话，不抛 RPC/哈希等技术细节。

## 涉及改动点

- daemon：`market.account.hub_dial` / `hub_hangup` RPC（openMethods 白名单，连接编排入口）；
  devices 列表透传 `online` 字段；RelayManager 增 DialPhone/HangupPhone 与 phoneDial 副通道。
- 前端：DeviceSheet 移除 mDNS 扫描区块与手动地址 modal 入口；在线设备行显示「连接」，
  当前会话行显示「断开并切回本机」；store 增 hubDial/hubHangup。
- 服务端 devices 接口已带 `online`（注册表命中即在线），无需改 Hub 路由。

## 未完成 / 待验证

- 真实 Hub 环境下两台桌面端互联通路尚未联调；本地仅过编译、vet 与既有 hub 测试。
- DeviceAddressModal.vue 已删除（无消费方）。
- mDNS 广播加了 `enable_mdns` 配置开关、默认关闭；iOS 中继通路不受影响。
  保留 discovery 包与 `device.scan` 的原因：iOS 同网段首次配对/地址自愈仍走
  mDNS + 子网扫描兜底，且非默认端口只能靠 mDNS 发现。确认 iOS 全量走中继后再删。

## 审计记录（本轮改动复核）

通过项：
- 协议对齐：daemon 发 `auth`（role/device/target）、Hub 回 `target_online`/`peer_offline`/`error`
  字段与服务端 `protocol.go` 一致；`target` 寻址键两端同源。
- 鉴权：Hub 连接凭本机 daemon 持有的访问令牌外连，令牌不进渲染层；hub_dial/hub_hangup
  在 openMethods，但动作本身由本机 daemon 代执行，传参仅目标设备名，无凭据外泄面。
- 生命周期：上行注册连接断开时回收残留呼入会话；桥接复用 dialGatewayForBridge（本机握手直通）。
- 验证：go build / vet 通过；channel 包与 hub 服务端测试通过；前端 vue-tsc 0 错、oxlint 0 警告。

遗留（已记 TODO，非阻断）：
- `market.account.hub_info` RPC 已注册但前端未消费（拨号直传 target），确认非预留后删。
- DEPLOY.md「SSH 隧道 → 添加连接」入口在移除手动地址 modal 后无 UI 可达；ConnectPaneRow 注释口径待同步。
- 孤儿常量 `MODAL_DEVICE_ADDRESS`（library/market/ids.ts）与 `store.ts` fetchDevices 单行折行已在本轮清理。
- 真实 Hub 两台桌面端互控仍未联调（本地只过编译/测试）。
- 预存失败测试 `TestTokenUsageMonthly_ValidationAndAggregation` 为改动前基线问题，与本次无关。

## 无头实例（无界面 CLI 服务器）接入个人账号

- 识别信号：目标设备是只有 CLI、没有图形界面的服务器 daemon，需要挂到个人账号设备列表。
- 行动：走既有设备码（device flow）授权，不要把本机 access token 拷过去。
  设备码收口会为该设备会话单独签一枚可单独吊销、可标设备的新 token；裸拷本机 PAT 会让
  两台机器共用同一枚长寿命凭据，无法按设备隔离吊销，审计归属记在原设备上。
- 服务端 `/clients/bind` 只认 Bearer token 解出的 userID，不校验 token 与签发设备绑定；
  但这只是"能成"，不等于该这么做——多端形态应每端一枚独立 token。
- 实现要点：device flow 收口 goroutine 在 daemon 进程内，CLI 退出不影响；CLI 只负责发起
  与轮询 `market.device.status`。授权链接原本只经 UI 广播 `link_open` 下发，无头端拿不到，
  必须从 `market.device.login` / `market.device.status` 响应里透出 `auth_url`。
- 服务器只要能出网到市场 API 即可完成授权，身份迁移不必经 SSH 传凭据；SSH 是管理员操作通道，
  不是产品内的身份分发路径。
- 作用域归属：`hub_dial` / `hub_hangup` 不是握手前置引导，不进免握手白名单；归入
  `managerMethods`（过接入闸 + 仅本机直通，远程 ask 禁调）。openMethods 只留
  handshake / version / bootstrap / verify 四条连接前置方法。

## 设备列表全离线的根因（base 回落缺失）

- 识别信号：账号设备分组里在线设备也标离线、无连接按钮；daemon 日志出现
  `relay: 未取得 Hub 地址，账号中继上行注册未启用`。
- 根因：`initRelayManager` 推导 Hub WebSocket 地址只取 config 的 `MarketActiveBase` /
  `MarketAPIBase`，默认官方源下二者为空；官方默认源回落 `DefaultMarketBase` 只做在
  市场客户端内部，没反映到上行通道，推导返回空 → 上行连接整体禁用 → 注册表无记录 →
  `IsOnline` 全 false。
- 修复：推导入参末尾追加 `bundle.DefaultMarketBase` 作为最后回落，与市场客户端同源口径。
- 在线判定口径：服务端 `GET /devices` 的 online = `hub.IsOnline(userID, deviceName)`，
  注册表键 userID + device；daemon 上行 auth.device 与 bind 上报 DeviceName 同源
  （`MarketDeviceMeta` = os.Hostname），两侧改名会导致对不上。
- 前端配套：设备列表拉取式、无在线变更广播，需周期轮询（10s）刷新；离线设备保留
  「尝试连接」入口，由拨号回执 `peer_offline` 回人话错误，而非无按钮。

## 连接页三症状复查（2026-12-02 实证）

1. **首进连接页设备列表空白，须先进账户页再回来才显**（前端缺陷，已修）。
   - 根因：`DeviceSheet.vue` 挂载只 `refreshGate()`，从不调 `store.fetchAccount()`；账号设备记录依赖别处先拉 account，watch `account.user` 首跑为空后无人补拉。
   - 修复：onMounted 先 `store.fetchAccount()`，account 落定后既有 watch 再触发 `fetchDevices()`。
2. **本机「最近活跃」长期不更新（停在最后一次绑定日）**（服务端缺口，未改）。
   - 根因：`clients.last_seen_at` 只在 `/clients/bind`（BindClient 幂等重绑）时写；daemon 登录后无任何周期心跳端点调用（MarketClient 仅 RegisterClient/Bind，无 presence/ping）。online 由 Hub 注册表实时判定，与 last_seen 解耦，故在线态不受影响，但活跃时间永久陈旧。
   - 待办：服务端加鉴权心跳端点（如 `POST /me/presence`，body 带 client_id/device_name/platform）→ `TouchClient` 节流回写；daemon 登录后周期（60s 级）调一次。
3. **在线 MBP 被判离线（BUG，已实证根因；早期误判"对端真离线属预期"被否决）**。
   - 实证：局域网 `192.168.31.27:1314` 端口开放、daemon 进程在跑；经其免握手 `server.version`
     读到 MBP 版本 2.6.49、commit 8124274、hostname `liangrukundeMBP`。本机 2.6.54（HEAD b9239e90），
     RPC 实证本机 online=true。`git merge-base` 证实 8124274 是 b9239e90 祖先，MBP 缺回落修复。
   - 根因：旧版 `deriveRelayHubURL` 只取 `MarketActiveBase/MarketAPIBase`，默认官方源下二者为空、
     不回落 `DefaultMarketBase` → hubURL 空 → `initRelayManager` 记"未取得 Hub 地址，上行注册未启用"
     → 上行通道不启动 → 服务端注册表无 MBP 记录 → `/devices` IsOnline miss 判 offline。
     不是 MBP 没开机/没联网，是旧版上行注册被静默禁用。
   - 处置：MBP 升级 daemon 到含 b9239e90 的 ≥2.6.54 并重启，注册表即上线。跨机握手被设备闸拦，
     无法从本机读 MBP relay 日志，以升级后回执为准。
4. **本机上行 relay 约 51s 反复重连**（日志每条「已接入 AgentHub 在线注册表」间隔稳定 51.3s）：单 daemon 进程、无双进程顶替。断连退出原因被 readPump defer 吞掉、runLoop 无错误日志，**根因未实证**；下一步先给 upConn readPump/writePump 退出补错误原因日志，重编 daemon 实跑拿到真实断开方，再定心跳/超时修法，禁止凭周期猜。
5. 寻址键口径复核：`os.Hostname()`=iMac，ComputerName 是「Ray的iMac」；daemon 上报与 Hub 注册都取 hostname，两侧同源，无漂移。

## 点击「尝试连接」报 Method not found: market.account.hub_dial（2026-12-02 实证与修复）

- 实证基线：本机 1314 daemon 实测 `server.version`=2.6.54/b9239e9，`hub_dial` 已在 `handlers()` 注册表，
  调用走到业务 handler（回「这台设备当前离线」），`hub_hangup` 正常回 `hung_up:true`。即当前本机进程
  不存在该方法漏注册；MethodNotFound 只可能来自方法表更旧的 daemon 进程。
- 漏网回落修复：`handleMarketHubInfo` 推导 Hub 地址只传 active/api base，漏了 `DefaultMarketBase`
  第三参，与 `initRelayManager`（b9239e90 已修）口径不一致；默认官方源下恒回「未取得 Hub 地址」。
  已补第三参，两处 `deriveRelayHubURL` 调用同源回落。
- 版本守护漏检：`installedDaemonVersion` 原先跑磁盘 `mindx version` 取版本，不代表运行中进程；磁盘被
  安装步骤换血而旧进程未重启时，会把陈旧进程误判为已对齐，旧方法表继续服务，新前端调后注册方法命中
  MethodNotFound。已改为先经 RPC `server.version`（免握手）探运行进程版本，取不到再回落磁盘探测。
- 前端兜底：`hubDial` 捕获 `Method not found` 归一为人话「智能主机版本过旧，请更新 MindX 后再连接其他设备」，
  不再把 RPC 技术错误名抛给用户。
- 未闭环：旧进程被检出后是否触发 stage/apply、升级替换是否重启进程，待真机验证；relay 51s 重连根因仍未取证。

## relay 51s 反复重连：实证结论与规避（2026-12-02）

- 取证手段：给 `upConn` 补退出原因（`reasonMu`/`setReason`/`Reason()`），`writePump`/`readPump`/`handleControl`
  失败时记录，`runLoop` 断开后读 `Reason()` 打 Warn。独立 `mindx.debug` 二进制前台/nohup 跑，不碰 launchd 正式进程。
- 真实 reason：`write_ping_failed: websocket: write timeout`，连接存活正好 50.0s（首个 ping tick 触发）。
  gorilla v1.5.3 `WriteControl` 第三参 deadline 非零时 `d=deadline.Sub(now)`，d<0 直接 `errWriteTimeout`；
  先修了 deadline 由 `time.Now()` 改 `time.Now().Add(writeWait)`，但重编实测仍复现，排除「纯 deadline 初值」单一原因。
- 对照实验定界：`pingPeriod` 50s→15s 连接稳保 90s 不断，→20s 稳保 70s 不断，50s 版本每周期必断。
  结论：**外部链路（生产 Caddy 或上游节点）存在约 50s 空闲连接回收阈值**，50s 心跳踩线，空闲连接被静默掐断，
  客户端下次写 ping 时暴露为写超时。
- 已排除：多副本/同设备顶替（两条 443 连接同属一个 debug daemon）；mihomo/Clash Verge TUN 劫持（默认路由走 en1
  物理网关 192.168.31.1，Go Dialer 读 env 无代理变量，直连 203.195.194.127）；RPC 方法漏注册；服务端 hub.go
  无定时主动关 50s 连接逻辑；`authGracePeriod=30s` 只回收未鉴权连接。
- 客户端规避落地：`pingPeriod` 50s→20s（须小于 pongWait 60s、明显低于中间层 ~50s 阈值）；两处 ping
  `WriteControl` deadline 改 `time.Now().Add(writeWait)`；readPump 补显式 `SetPingHandler`（回 Pong + 续期读超时，
  对齐旧通道 client.go）。
- 未最终定界：服务端断开日志/抓包在不可达生产机（本机无 sudo、不索要凭据）；中间层阈值归属待上生产核对
  `/etc/caddy/Caddyfile` 的 reverse_proxy 空闲/读写超时与上游节点超时。

## 设备活跃时间心跳回写：实现闭环（2026-12-02）

- 背景：`clients.last_seen_at` 只在 `/clients/bind` 绑定/幂等重绑时写，日常在线不刷新，本机活跃时间停在最后绑定日。
- 服务端：新增鉴权 `POST /clients/presence`（`auth.RequireToken`），body `client_id/device_name/platform`，
  `store.ValidClientID` + 长度校验（device_name≤64、platform≤32）后调 `TouchClient` 回写 `last_seen_at` 与元数据，
  返回 `{ok:true}`。与 online 实时判定解耦：online 仍走 Hub 注册表，本端点只回写「最近活跃」。
- daemon：`MarketClient.Presence(deviceName, platform)` POST `<apiBase>/clients/presence`，未登录/ensureIdentity 失败
  直接返回；`svc/startPresenceLoop` 60s 周期（首轮延迟 20s，失败仅 Debug 下轮重试），挂载在 `startMailLoop` 旁。
  注意：`MarketDeviceMeta()` 属 core 包，svc 层必须 `core.MarketDeviceMeta()` 限定并 import core。
- 验证：daemon `go build ./...` + `vet ./internal/svc ./internal/core` + `go test ./internal/svc` 绿；
  服务端 `go build ./...` + `vet ./internal/handler` + `test ./internal/handler ./internal/store` 绿。
- 未上线：线上正式 daemon 仍跑旧 2.6.54，本轮所有 daemon/服务端/前端改动未提交 git、未打包；需下次打包并重启 daemon 才生效。
