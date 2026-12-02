# 审计：账号连接体系全链路走查清单（daemon / 服务端 Hub / 前端）

> 范围：账号绑定 → daemon 上行注册 → 云端 Hub 注册表/路由 → 主动呼入拨号 → 前端设备列表/在线态/会话态。
> 分级：A = 代码坐实的事实缺陷；B = 推断/边界风险（稳定环境不触发）；C = 已走证排除（勿重复排查）；D = 待真机验收。
> 静态校验基线：daemon `go build/vet/test` 绿；服务端 `go build/vet/test` 绿；前端 app `vue-tsc` 0、electron `tsc` 0、`node --test` 71/71、lint 0 error（13 warning 既往）。

## A. 事实缺陷（代码坐实）

### A1. 云端桥中途断开无事件上送前端，会话态残留【中】

- 现象：本机经 hub_dial 连上远端后，远端中途掉线，本机界面仍显示「连着远端」，直到手动「断开并切回本机」。
- 后端缺口：
  - `internal/svc/handler_channel.go:69-75` 装配 `NewRelayManager` 时**未注入 Notify 回调**（对比旧配对通道 `initChannelManager` 36-40 行有 `Notify → BroadcastNotification`）。
  - `internal/channel/relay_manager.go:290` `phoneDial.pump` 收到 `peer_offline`/`error` 后直接 `return` → `pd.close()`（320），全程不向上层广播会话结束。
- 前端缺口：`mindx-work/plugins/src/market/overlays/DeviceSheet.vue`
  - `activeRemote` 仅在 `connectDevice` 成功后置位（127）、`backToLocal` 手动清（140）；无任何「会话被对端/云端终止」的监听。
- 修法：
  1. `RelayConfig` 增 `Notify func(method string, params any)` 字段，`handler_channel.go` 装配时传入（复用 `d.gw.BroadcastNotification`）。
  2. `phoneDial.close()` 时经 Notify 广播 `relay.session_ended`（带对端设备名）。
  3. 前端 DeviceSheet 监听该通知，清 `activeRemote` 并回落本机态。

### A2. 设备列表单次拉取失败即清空已有列表【中 · 已修】

- 位置：`mindx-work/plugins/src/market/store.ts` `fetchDevices` 的 `catch`（原 1587-1589）。
- 现象：10s 轮询遇一次 RPC 抖动/超时，整列塌成「暂无设备记录」，下一轮才恢复；叠加离线判定，表现为列表闪空、设备被误判离线。
- 已修：catch 不再清空 `devices.value`，保留上一轮列表；空态只在首屏无历史值时展示。

### A3. 服务端 Hub 断连原因被丢弃，无分类日志【中低 · 已修】

- 位置：`mindx-market/server/internal/hub/conn.go`、`hub.go`。
  - 原 `Close(reason)` 直接 `_ = reason` 丢弃；`readPump` 退出不记断因；unregister 的 `Close("conn_closed")` 覆盖原始 reason。
- 已修：
  - conn 增 `closeReason` 字段；`Close` 保留首因、后续关闭不覆盖；新增 `CloseReason()` / `markClose()`。
  - `readPump` 读错误记 `read_error`；`writePump` 写失败记 `write_error`、Ping 失败记 `ping_error`。
  - `unregister` 落一条 `[hub] 连接关闭` 日志，带 connID / userID / role / device / reason。

## B. 推断 / 边界风险（稳定环境不触发，需改名或弱网场景验证）

### B1. 寻址键 hostname 漂移 → 设备永久离线【中低】

- 注册表键 `userID + "\x00" + device`（`registry.go`），`device` 来自 `core.MarketDeviceMeta()` = `os.Hostname()`（`internal/core/market_account.go:87-93`）；clients 表 `device_name` 绑定值同源。当前两处一致，lookup 可命中。
- 触发条件：设备改名 / 内核主机名与绑定时不一致，注册表键 ≠ 表内 `device_name`，`IsOnline` miss，设备永久显示离线。
- 备注：`server.version` 的 hostname 用 `discovery.LocalHostName()`（`handler_server.go:31`），仅展示，不参与寻址，无错位。
- 建议：注册与列表 lookup 逐步改为以 `client_id`（绑定生成的稳定 UUID）为主键，`device_name` 仅作展示。

### B2. phone 二进制帧寻址缺失目标时静默丢弃【低】

- 服务端 `handleBinary` 用 `targetHint` 找对端；帧内/鉴权未带目标则 lookup 空 → 丢弃且无错误回执。当前 desktop→desktop 首帧已带 target，不触发。

### B3. 服务端 Ping 走 WriteMessage 而非 WriteControl【低 · 已修】

- 原 `conn.go` writePump 用 `WriteMessage(websocket.PingMessage, nil)`；gorilla 规范 Ping 属控制帧应走 `WriteControl`。
- 已修：writePump Ping 改 `WriteControl(websocket.PingMessage, nil, ...)`，与 daemon 侧 `client.go` #12 对齐。

## C. 已走证排除（勿重复排查）

- **方法注册齐全**：前端调用的 11 个 `market.account.*` 全部在 daemon 注册表（`handler_registry.go`）；`hub_dial`/`hub_hangup` 已注册；`hub_info` 为 daemon 内部使用。
- **presence 路由已挂载**：`server.go:396` `POST /clients/presence` 带 `auth.RequireToken`；`rating.go` `handlePresence` 校验 clientID + 长度。
- **Electron 版本探测契约一致**：`server.version` 返回 `result.version`；WS 路径默认 `/ws`；`server.version` 在免握手白名单；探测 3s 超时回落磁盘二进制。
- **服务端应用层无 50s 主动回收**：`authGracePeriod=30s` 只回收未鉴权连接；无定时关 50s 连接；注册表 register 顶替旧连接、unregister 仅摘除本连接防误删新连接。
- **网络中间层已排除**：内核 conntrack established 超时 5 天；无 nginx；Caddy 2.6.2 默认 read/write/stream 无 WS 超时；非多副本顶替；非 mihomo/Clash TUN 劫持。
- **静态校验全绿**：见文首基线。

## D. 待真机验收（代码改动未打包上线）

- #12 pingPeriod 20s、#13 presence 60s 心跳未随正式 daemon 发布；线上正式 daemon 仍跑旧 2.6.54，修复需下次打包并重启 daemon 才生效。
- MBP（192.168.31.27，2.6.49/8124274）需升级到含 b9239e90 的 ≥2.6.54 并重启，验收注册表上线、连接页转在线；跨机握手被设备闸拦，本机无法读 MBP relay 日志。
- 前端真机验收：设备列表 10s 轮询刷新；离线设备保留「尝试连接」入口；版本守护检出旧进程未重启场景。
- relay ~50s 空闲回收阈值最终归属：服务端应用层 / 内核 / nginx / Caddy 已全部一手排除；剩余客户端→服务器网络路径（家用路由器/光猫/运营商 NAT 空闲会话超时），服务器侧无法直接取证。当前客户端规避 = pingPeriod 20s。
