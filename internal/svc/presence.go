package svc

import (
	"context"
	"net"
	"strconv"
	"time"

	"github.com/DotNetAge/mindx/internal/core"
)

// presenceInterval 活跃心跳上报周期：刷新服务端 last_seen_at（设备列表「最近活跃」）。
// 与 online 实时判定解耦——online 由 Hub 注册表负责，本循环只回写活跃时间；
// 频率低于 relay 保活，避免无谓写库。
const presenceInterval = 60 * time.Second

// startPresenceLoop 周期上报本机设备活跃时间。未登录社区直接跳过；
// 单轮上报失败不中断循环，下一轮重试。
func (d *Daemon) startPresenceLoop(ctx context.Context) {
	go func() {
		// 首轮延迟：避开 daemon 启动尖峰，等网关、relay 等就绪后再上报。
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Second):
		}
		ticker := time.NewTicker(presenceInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				d.presenceOnce()
			}
		}
	}()
}

// lanAddr 拼装本机私网可达地址 ip:port（桌面同网段直连用）。
// 探不到私网 IP 或监听端口时返回空串——对端据此判定不可直连，不兜底跨网段通路。
func (d *Daemon) lanAddr() string {
	ip := detectLANIP()
	port := d.daemonPort()
	if ip == "" || port == 0 {
		return ""
	}
	return net.JoinHostPort(ip, strconv.Itoa(port))
}

// presenceOnce 一轮活跃上报：取本机设备元数据，提交到市场服务端刷新 last_seen_at。
func (d *Daemon) presenceOnce() {
	if d.app == nil || d.app.MarketAuthToken() == "" {
		return
	}
	deviceName, platform := core.MarketDeviceMeta()
	if err := d.app.Market().Presence(deviceName, platform, d.lanAddr()); err != nil {
		if d.logger != nil {
			d.logger.Debug("presence: 活跃时间上报失败，下轮重试", "error", err.Error())
		}
	}
}
