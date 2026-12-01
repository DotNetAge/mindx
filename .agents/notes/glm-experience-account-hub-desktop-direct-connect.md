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
