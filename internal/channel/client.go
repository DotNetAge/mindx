// Package channel 负责与 AgentHub 中继服务的连接、配对、同意闸与网关桥接。
// 协议字段与服务端 agent-hub（原 channels 项目）internal/wss/protocol.go 严格对齐：
// 文本帧为 JSON 控制消息，二进制帧为配对后的透传数据。
package channel

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// 服务端消息类型
const (
	msgHello        = "hello"         // 连接欢迎
	msgCode         = "code"          // 下发短码
	msgPaired       = "paired"        // 配对成功（重连场景不含证书字段）
	msgWaitingPeer  = "waiting_peer"  // 证书有效，等待对端上线
	msgPeerOffline  = "peer_offline"  // 对端已断开
	msgRevoked      = "revoked"       // 通道已被吊销
	msgReady        = "ready"         // 鉴权通过，可承载业务帧
	msgTargetOnline = "target_online" // 账号 Hub 目标设备在线
	msgError        = "error"         // 错误
)

// 客户端消息类型
const (
	msgSubmitCode = "submit_code" // 提交短码（桌面端不使用）
	msgAuthCert   = "auth_cert"   // 携带设备证书重连鉴权
	msgAuth       = "auth"        // 账号令牌鉴权（新中继通路）
)

// 连接角色（新中继通路）
const (
	RoleDaemon = "daemon"
	RolePhone  = "phone"
)

// 服务端错误码（仅客户端需要识别的子集）
const (
	errPairExists  = "pair_exists"  // 个人版已存在有效配对
	errCertRevoked = "cert_revoked" // 证书已被吊销
)

// 保活与传输参数，与服务端默认配置（PongWait=60s）匹配
const (
	writeWait      = 10 * time.Second // 单次写超时
	pongWait       = 60 * time.Second // 读超时（依赖 pong/消息续期）
	pingPeriod     = 20 * time.Second // 客户端 ping 周期（须小于 pongWait；明显小于中间链路 ~50s 空闲回收阈值）
	sendBufSize    = 256              // 发送队列长度（与服务端默认一致）
	maxMessageSize = int64(4 << 20)   // 单条消息上限 4MB（与服务端一致）
)

// clientMsg 客户端控制消息（JSON 文本帧）
type clientMsg struct {
	Type string `json:"type"`
	Code string `json:"code,omitempty"`
	Cert string `json:"cert,omitempty"`
	// 新中继通路：账号令牌鉴权
	Token  string `json:"token,omitempty"`
	Role   string `json:"role,omitempty"`
	Device string `json:"device,omitempty"`
	// Target 主动呼入（phone 角色）的目标设备寻址键。
	Target string `json:"target,omitempty"`
}

// serverMsg 服务端控制消息（JSON 文本帧），字段按消息类型选用
type serverMsg struct {
	Type string `json:"type"`

	// hello
	ConnID string `json:"conn_id,omitempty"`
	Mode   string `json:"mode,omitempty"`

	// code
	Code      string `json:"code,omitempty"`
	ExpiresIn int    `json:"expires_in,omitempty"`

	// paired
	GroupID    string `json:"group_id,omitempty"`
	DeviceID   string `json:"device_id,omitempty"`
	DeviceCert string `json:"device_cert,omitempty"`
	DeviceKey  string `json:"device_key,omitempty"`

	// error / 通用
	ErrCode string `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
}

// outMsg 发送队列元素：控制消息为文本帧，桥接数据为二进制帧
type outMsg struct {
	typ  int
	data []byte
}

// conn 与中继的一条 WebSocket 连接封装：发送队列 + 读写泵。
// 生命周期由 Manager 驱动：close 触发读循环退出，Manager 据此进入重连流程。
type conn struct {
	ws   *websocket.Conn
	send chan outMsg

	closed chan struct{} // 读循环退出信号（读泵退出时关闭）
	// done 是「本端不再发送」的信号，由 close() 关闭。
	// 刻意不关闭 send：一旦关闭，任何并发 enqueue 都会命中
	// 「send on closed channel」直接 panic（select 里的 send 分支不会退化到
	// default），而「客户端断连 + 并发广播」是常态。现在 send 永不关闭，
	// 关闭语义只由 done 表达，写泵收到 done 后排空再退。
	done      chan struct{}
	closeOnce sync.Once

	onText   func(data []byte) // 控制消息回调（Manager 分发）
	onBinary func(data []byte) // 透传数据回调（桥接转发）
	onClose  func()            // 连接断开回调（Manager 清理状态）
}

// newConn 建立连接封装并启动读写泵；三个回调由 Manager 注入。
func newConn(ws *websocket.Conn, onText, onBinary func([]byte), onClose func()) *conn {
	c := &conn{
		ws:       ws,
		send:     make(chan outMsg, sendBufSize),
		closed:   make(chan struct{}),
		done:     make(chan struct{}),
		onText:   onText,
		onBinary: onBinary,
		onClose:  onClose,
	}
	ws.SetReadLimit(maxMessageSize)
	go c.readPump()
	go c.writePump()
	return c
}

// enqueue 非阻塞入队；队列满或连接已关闭返回错误（慢速对端直接丢弃，与服务端语义一致）。
//
// 两个 select 都监听 done：close() 与并发发送之间没有窗口可以让发送落到
// 已关闭的通道上（send 永不关闭，见 conn.done 的注释）。
func (c *conn) enqueue(typ int, data []byte) error {
	select {
	case <-c.done:
		return errors.New("连接已关闭")
	default:
	}
	select {
	case c.send <- outMsg{typ: typ, data: data}:
		return nil
	case <-c.done:
		return errors.New("连接已关闭")
	default:
		return errors.New("发送队列已满")
	}
}

// sendText 序列化并发送控制消息。
func (c *conn) sendText(m clientMsg) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return c.enqueue(websocket.TextMessage, data)
}

// sendBinary 发送透传二进制帧。
func (c *conn) sendBinary(data []byte) error {
	return c.enqueue(websocket.BinaryMessage, data)
}

// close 幂等关闭：只发 done 信号，不关闭发送队列（关闭队列会让并发 enqueue
// panic）。写泵收到 done 后排空已入队消息，下发关闭帧并断开底层连接，
// 读循环随底层连接关闭而退出并触发 onClose。
func (c *conn) close() {
	c.closeOnce.Do(func() {
		close(c.done)
	})
}

// closedCh 暴露读循环退出信号。
func (c *conn) closedCh() <-chan struct{} { return c.closed }

// readPump 读泵：文本帧回调 onText，二进制帧回调 onBinary，退出时统一收尾。
func (c *conn) readPump() {
	defer func() {
		close(c.closed)
		c.onClose()
	}()

	_ = c.ws.SetReadDeadline(time.Now().Add(pongWait))
	c.ws.SetPongHandler(func(string) error {
		return c.ws.SetReadDeadline(time.Now().Add(pongWait))
	})
	// 显式回 pong 并续期读超时（与写泵并发安全）
	c.ws.SetPingHandler(func(appData string) error {
		_ = c.ws.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(writeWait))
		return c.ws.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		msgType, data, err := c.ws.ReadMessage()
		if err != nil {
			return
		}
		switch msgType {
		case websocket.TextMessage:
			c.onText(data)
		case websocket.BinaryMessage:
			c.onBinary(data)
		}
	}
}

// drainSend 把发送队列里已入队的消息尽量发完（非阻塞，队列空即返回）。
func (c *conn) drainSend() {
	for {
		select {
		case m := <-c.send:
			_ = c.ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.ws.WriteMessage(m.typ, m.data); err != nil {
				return
			}
		default:
			return
		}
	}
}

// writePump 写泵：唯一写出口；定期 ping 保活；收到 done 后排空剩余消息、
// 下发关闭帧，退出时关闭底层连接以解除读泵阻塞。
func (c *conn) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.ws.Close()
	}()

	for {
		select {
		case m := <-c.send:
			_ = c.ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.ws.WriteMessage(m.typ, m.data); err != nil {
				return
			}
		case <-c.done:
			// 关闭信号：把已入队的消息发完，再下发关闭帧退出
			c.drainSend()
			_ = c.ws.SetWriteDeadline(time.Now().Add(writeWait))
			_ = c.ws.WriteMessage(websocket.CloseMessage, []byte{})
			return
		case <-ticker.C:
			_ = c.ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.ws.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
