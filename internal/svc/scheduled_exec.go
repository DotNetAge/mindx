package svc

// 调度任务后台执行链：
// Scheduler 供 Agent 用 Cron 工具创建定时任务；到点后由 daemon 直接拉起
// Runtime Ask Agent 在后台执行，不依赖任何客户端在线。执行事件经
// newBroadcastAskHandlers 广播到在线客户端仅作通知呈现（无人在线则事件
// 自然丢弃），会话历史照常落盘，前端打开绑定会话即可回放。执行结束
// ReportResult 回写任务状态并广播 completed/failed，前端日历据此刷新。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/DotNetAge/goharness/agents"
	"github.com/DotNetAge/goharness/events"
	goharnesssession "github.com/DotNetAge/goharness/session"
	"github.com/DotNetAge/gort/pkg/gateway"

	"github.com/DotNetAge/mindx/internal/i18n"
	"github.com/DotNetAge/mindx/pkg/scheduler"
)

// scheduledCancelClientID 是后台执行在 clientCancels 中的虚拟客户端键：
// 调度任务不属于任何客户端，message.cancel 按会话取消时需一并查此集合。
const scheduledCancelClientID = "__scheduled__"

// withAskBypassSinks 注入子智能体授权/提问冒泡旁路（前台与后台执行共用）。
//
// 子会话（spawn 的子 Agent 执行循环）触发授权请求或 AskUser 提问时，不依赖
// 父 exec EventBus 的存活（父 exec 结束/被取消后订阅销毁，parentEmit 转发
// 链路会静默丢事件），而是经此发送器直接广播到所有客户端。envelope 结构
// （session_id / meta.agent_name / title / data / type）与 wireAskEvents 中
// 对应 emitter 的发送一致，前端解析无差异；data.session_id 为发起方子会话 ID，
// 前端据此精确渲染/作答。主会话自身的授权与提问不走旁路（b.permissionCh ==
// nil / b.askCh == nil），仍经原 EventBus 转发链路。
// agentName 按闭包引用：闭包读取的是调用方 currentAgentName 的最新值
// （子会话事件会更新它）。
func (d *Daemon) withAskBypassSinks(ctx context.Context, sid string, agentName func() string) context.Context {
	ctx = agents.WithPermissionSink(ctx, func(data events.PermissionPendingData) {
		// 挂起登记（蜂群侧栏气球）：子会话授权冒泡时统一登记到父会话，
		// 留下回答反查线索（魔法词于父会话新一轮解析）。
		d.markSessionBlock(sid, "permission")
		if data.SessionID != "" && data.SessionID != sid {
			d.markSubBlockParent(data.SessionID, sid)
		}
		if d.gw == nil {
			return
		}
		d.gw.BroadcastNotification(string(gateway.RespPermissionRequest), map[string]any{
			"session_id": sid,
			"meta":       map[string]any{"agent_name": agentName()},
			"title":      i18n.T("svc.event.permission.request"),
			"data": map[string]any{
				"tool_name":      data.ToolName,
				"reason":         data.Reason,
				"security_level": data.SecurityLevel,
				"params":         data.Params,
				"session_id":     data.SessionID,
			},
			"type": gateway.RespPermissionRequest,
		})
	})

	ctx = agents.WithAskSink(ctx, func(data events.AskUserPendingData) {
		// 挂起登记（蜂群侧栏气球）：与 PermissionSink 同语义。
		d.markSessionBlock(sid, "ask")
		if data.SessionID != "" && data.SessionID != sid {
			d.markSubBlockParent(data.SessionID, sid)
		}
		if d.gw == nil {
			return
		}
		askType := gateway.ResponseType(events.AskUserRequest)
		d.gw.BroadcastNotification(string(askType), map[string]any{
			"session_id": sid,
			"meta":       map[string]any{"agent_name": agentName()},
			"title":      i18n.T("svc.event.ask.user"),
			"data": map[string]any{
				"questions":  data.Questions,
				"session_id": data.SessionID,
			},
			"type": askType,
		})
	})

	return ctx
}

// runScheduledJob 后台执行一次到点的调度任务：加载绑定会话 → 组装 AskBuilder
// （广播版事件链，与 defaultHandler 的会话装配同源）→ Run → ReportResult 收尾。
// 由 OnLifecycle 的 started 分支异步调用；panic 必须在此收敛，不能拖垮
// cron goroutine，且执行异常要按失败回写，任务状态不留悬空 started。
func (d *Daemon) runScheduledJob(info scheduler.JobLifecycleInfo) {
	if d.scheduler == nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			d.scheduler.ReportResult(info.EntryID, info.RunID, fmt.Errorf("执行异常: %v", r))
		}
	}()

	entry, err := d.schedulerDB.Load(context.Background(), info.EntryID)
	if err != nil {
		d.logger.Error("scheduled job: load entry failed", err,
			"entry_id", info.EntryID, "run_id", info.RunID)
		d.scheduler.ReportResult(info.EntryID, info.RunID, err)
		return
	}
	// 会话未绑定（空 ID 或 "new" 哨兵）：现场落实（新建任务专属会话线）。
	// 两处都会落库：GUI/CLI 走 schedule.add 时已在入口解析成真实 ID，但 Agent 的
	// Cron 工具直写存储、会把 "new" 原样写进来（工具参数说明就允许传 "new"），
	// 执行侧必须一并兜底，否则到点即报「会话 new 未找到」、一次性机会直接作废。
	// 仅内存态生效，不回写存储（避免与调度器一次性禁用/执行统计落盘竞态）；
	// 落实失败才按失败回写，任务状态不留悬空 started。
	// 一次性任务按用户的节奏规则：每次执行都新开一条会话，不继承历史绑定；
	// 重复任务复用同一条会话线（周期任务的历史需要连续）。
	if entry.OneShot {
		sid, serr := d.ensureScheduleSession(entry.Agent, "", entry.ProjectDir, entry.Content, entry.Title)
		if serr != nil {
			d.scheduler.ReportResult(info.EntryID, info.RunID, serr)
			return
		}
		entry.SessionID = sid
	} else if entry.SessionID == "" || entry.SessionID == "new" {
		// 首跑需要新建会话时，ensureScheduleSession 内部先阻塞式提炼标题
		// （entry.Content 为提炼原料），得到标题后再创建会话（见 session_title.go）；
		// 提炼失败也不重试，避免双重阻塞
		sid, serr := d.ensureScheduleSession(entry.Agent, entry.SessionID, entry.ProjectDir, entry.Content, entry.Title)
		if serr != nil {
			serr = fmt.Errorf("任务未绑定会话且自动落实失败: %w", serr)
			d.logger.Error("scheduled job: resolve session failed", serr, "entry_id", info.EntryID, "agent", entry.Agent)
			d.scheduler.ReportResult(info.EntryID, info.RunID, serr)
			return
		}
		entry.SessionID = sid
		// 重复任务必须把解析出的会话写回存储：否则条目里始终是 "new"，
		// 下一期又会新开一条会话，周期任务的历史就断了。
		if !entry.OneShot {
			if berr := d.schedulerDB.BindSession(info.EntryID, sid); berr != nil {
				d.logger.Warn("scheduled job: persist session binding failed", "entry_id", info.EntryID, "error", berr)
			}
		}
	} else {
		// 复用已有会话（含客户端/上次运行留下的空壳）：全新会话的首跑在执行前
		// 阻塞式提炼标题并落库（已有标题或已有消息的会话被门控跳过，见 session_title.go）
		meta, metaErr := d.getSessionMeta(entry.SessionID)
		d.maybeGenerateSessionTitle(entry.SessionID, entry.Agent, entry.Content, meta, metaErr)
	}
	// 预检：agent 可解析才入队（执行体 runBackgroundTurn 内会重新解析）
	if _, err := d.app.ResolveRuntime(entry.Agent); err != nil {
		d.logger.Error("scheduled job: resolve runtime failed", err,
			"entry_id", info.EntryID, "agent", entry.Agent)
		d.scheduler.ReportResult(info.EntryID, info.RunID, err)
		return
	}

	// 后台执行链与收割回灌共用 runBackgroundTurn（广播版事件链、串行队列、
	// 虚拟客户端取消登记）；调度任务按本轮结果回写任务状态。
	d.runBackgroundTurn(entry.SessionID, entry.Agent, entry.Content, entry.Content, scheduledCancelClientID, "", func(err error) {
		// 终态回写：取消按 missed，其余失败按 failed，成功按 success；
		// ReportResult 内部广播 completed/failed/missed，前端日历据此刷新。
		d.scheduler.ReportResult(info.EntryID, info.RunID, err)
	}, false)
}

// runBackgroundTurn 程序化发起主会话一轮执行（后台通道共用实现）。
//
// 两条通道复用：①调度任务到点执行（runScheduledJob）；②收割回灌
// （reportHarvestToSession，非阻塞 CollectResults 的结果送达）。要点：
//   - 会话装配与前台 defaultHandler 同源（Runtime 统一注入压缩/沙箱配置、
//     动态窗口 resolver、文件记忆 SummarySink）；
//   - 执行经会话串行队列（sessionQueueFor）：与用户消息天然顺序化，
//     用户间隙继续与主 Agent 聊天互不干扰；
//   - 事件走广播版链路（无人在线自然丢弃，会话历史照常落盘）；
//   - 取消登记在虚拟客户端集合：message.cancel 按会话取消一并覆盖；
//   - onDone 在本轮结束后调用（含排队取消场景，err=ctx.Err()）。
//
// question 是注入 AskBuilder 的用户提问；hint 仅用于计量埋点与轮次日志
// （续跑场景 question 为空、hint 取上一条用户原文）。reuseHistory 开启续跑
// 模式：不向会话追加新消息，直接以当前窗口驱动循环（失败重试语义）。
func (d *Daemon) runBackgroundTurn(sid, agentName, question, hint, virtualClientID, source string, onDone func(error), reuseHistory bool) {
	rt, err := d.app.ResolveRuntime(agentName)
	if err != nil {
		d.logger.Error("background turn: resolve runtime failed", err,
			"agent", agentName, "session_id", sid)
		onDone(err)
		return
	}

	gw := d.gw
	currentAgentName := agentName
	var eventSubSessionID string
	getAgentName := func() string { return currentAgentName }
	getSubSessionID := func() string { return eventSubSessionID }
	withAgent := func() gateway.ResponseOption {
		return gateway.WithResponseMeta(map[string]any{"agent_name": currentAgentName})
	}

	d.logger.Info("background turn: execution started",
		"agent", agentName, "session_id", sid)

	ctx, cancel := context.WithCancel(context.Background())
	// 后台执行登记在虚拟客户端集合：message.cancel 按会话取消时一并覆盖。
	cancelSet := d.clientCancelSetFor(virtualClientID)
	cancelEntry := cancelSet.Add(sid, cancel)
	// 子智能体授权/提问冒泡旁路：与前台执行共用实现。
	ctx = d.withAskBypassSinks(ctx, sid, getAgentName)

	d.sessionQueueFor(sid).Enqueue(func() {
		defer func() {
			cancelSet.Remove(cancelEntry)
			cancel()
		}()
		defer func() {
			d.activeSessions.Delete(sid)
			if r := recover(); r != nil {
				d.logger.Error("background turn: AskBuilder panic", fmt.Errorf("%v", r),
					"session_id", sid)
				// panic 也必须抵达 onDone：调用方（收割轮询器 / 定时任务）以
				// onDone 计数重投与放弃，onDone 丢失会让收割意图永远停在
				// reporting、每 5 分钟停滞回退无限重注入注定 panic 的轮次
				//（第三轮审计：全落定场景无上限检查，活锁）。
				onDone(fmt.Errorf("后台回灌执行异常退出: %v", r))
			}
		}()

		// 排队等待期间被取消（停止按钮）：按取消收尾。
		if ctx.Err() != nil {
			d.logger.Info("background turn: skipped, cancelled while queued",
				"session_id", sid)
			onDone(ctx.Err())
			return
		}

		// 新任务开工即解除挂起登记：用户回应 / 上一轮挂起重启是挂起消费点
		//（与 defaultHandler 同语义，详见 session_queue.go clearSessionBlock 注）。
		d.clearSessionBlock(sid)

		// 会话装配与 defaultHandler 同源：Runtime 统一注入压缩/沙箱配置，
		// 动态窗口 resolver，文件记忆 SummarySink 落到会话项目目录。
		var sessOpts []goharnesssession.SessionConfig
		sessOpts = append(sessOpts, rt.SessionConfigs()...)
		sessOpts = append(sessOpts,
			goharnesssession.WithModelContextResolver(d.resolveSessionModelContextLength),
		)
		memoryDir := d.app.FileMemory().MemoryDirFor(d.sessionProjectDir(sid))
		sessOpts = append(sessOpts, goharnesssession.WithSummarySink(func(ctx context.Context, summary string) error {
			return d.app.FileMemory().Write(ctx, memoryDir, agentName, sid, summary)
		}))
		s, err := goharnesssession.Load(context.Background(), sid, agentName, d.app.SessDB(), d.logger, sessOpts...)
		if err != nil {
			d.logger.Error("background turn: failed to load session", err, "session_id", sid)
			onDone(err)
			return
		}
		d.activeSessions.Store(sid, s)

		// 文件追踪事件广播（DiffView）：仅 tracked 动作，与前台同语义。
		s.SetFileModifyHandler(func(ev goharnesssession.FileModifyEvent) {
			if ev.Action != "tracked" {
				return
			}
			if ev.FilePath == "" {
				return
			}
			payload, _ := json.Marshal(map[string]any{
				"files":  []string{ev.FilePath},
				"action": ev.Action,
			})
			broadcastEvent(gw, sid, gateway.RespFileModified,
				i18n.T("svc.event.file_modified"), string(payload))
		})

		// 广播版事件链：事件以与定向版同构的信封广播到所有在线客户端。
		emitter := newBroadcastAskHandlers(d, gw, sid, withAgent, s, getAgentName, getSubSessionID)

		// 轮次日志：与前台同源采集（mindx report collect / daily-report 消费）。
		turnLogLenBefore := len(s.All())
		turnLogStart := time.Now()

		builder := rt.Ask(agentName, question, s).
			WithContext(ctx).
			OnEvent(func(ev events.ReactEvent) {
				currentAgentName = ev.AgentName
				eventSubSessionID = ev.SessionID
			})
		if reuseHistory {
			builder = builder.ReuseHistory()
		}
		builder = builder.WithSource(source)
		builder = d.withMetricHook(builder, sid, agentName, getSubSessionID, hint, false).
			OnEvent(func(ev events.ReactEvent) {
				// Compact 事件广播：与 defaultHandler 同款（MicroCompact 已拆除）。
				switch ev.Type {
				case events.CompactStart:
					data, _ := ev.Data.(events.CompactStartData)
					if gw != nil {
						gw.BroadcastNotification("compact_start", map[string]any{
							"session_id": sid, "data": data,
						})
					}
				case events.CompactDone:
					data, _ := ev.Data.(events.CompactDoneData)
					if gw != nil {
						gw.BroadcastNotification("compact_done", map[string]any{
							"session_id": sid, "data": data,
						})
					}
				}
			})
		builder = wireAskEvents(builder, emitter)

		_, err = builder.
			OnPermissionDenied(func(reason string) {
				broadcastEvent(gw, sid, gateway.RespPermissionDenied, i18n.T("svc.event.permission.denied"), reason, withAgent())
			}).
			Run()

		if err != nil && !errors.Is(err, context.Canceled) {
			d.logger.Error("background turn: execution failed", err,
				"session_id", sid, "agent", agentName)
		} else {
			d.logger.Info("background turn: execution finished",
				"session_id", sid, "agent", agentName)
		}

		// 轮次日志落盘（旁路采集，失败不影响执行结果）。
		d.appendTurnLog(s, agentName, hint, turnLogLenBefore, turnLogStart)
		onDone(err)
	})
}
