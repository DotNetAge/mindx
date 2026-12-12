package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"

	"charm.land/bubbles/v2/timer"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/DotNetAge/goharness/config"
	"github.com/DotNetAge/goharness/events"
	goharnesslogging "github.com/DotNetAge/goharness/logging"
	goharnesssession "github.com/DotNetAge/goharness/session"
	"github.com/DotNetAge/mindx/internal/client/component/changes"
	"github.com/DotNetAge/mindx/internal/client/component/choices"
	"github.com/DotNetAge/mindx/internal/client/component/conv"
	"github.com/DotNetAge/mindx/internal/client/component/dialog"
	"github.com/DotNetAge/mindx/internal/client/component/input"
	"github.com/DotNetAge/mindx/internal/client/component/notify"
	"github.com/DotNetAge/mindx/internal/client/component/permission"
	"github.com/DotNetAge/mindx/internal/client/component/picker"
	"github.com/DotNetAge/mindx/internal/client/component/sidebar"
	"github.com/DotNetAge/mindx/internal/client/component/statusbar"
	"github.com/DotNetAge/mindx/internal/client/component/welcome"
	"github.com/DotNetAge/mindx/internal/client/data"
	clientmsg "github.com/DotNetAge/mindx/internal/client/msg"
	"github.com/DotNetAge/mindx/internal/client/style"
	appcore "github.com/DotNetAge/mindx/internal/core"
	"github.com/DotNetAge/mindx/internal/i18n"
	"github.com/charmbracelet/x/ansi"
)

const (
	overlayNone = iota
	overlayConnectProvider
	overlayConnectAPIKey
	overlayConnectModel
	// overlayModelSelect 是 /model 无参数回车触发的模型选择浮层，
	// 与 connect 流程的 overlayConnectModel 互不干扰（后者绑定 connectModels）。
	overlayModelSelect
	// overlayAgentSelect 是 /agent 无参数回车触发的 Agent 选择浮层。
	overlayAgentSelect
)

type rootModel struct {
	program              *tea.Program
	streamList           conv.StreamList
	welcome              *welcome.WelcomePanel
	statusBar            *statusbar.StatusBar
	sidebar              *sidebar.Sidebar
	input                *input.InputArea
	notifBar             *notify.NotificationBar
	askChoices           *choices.ChoicesPanel // AskUser 内联选项面板（替代浮层对话框）
	askChoicesActive     bool                  // 区分 ChoiceSelectedMsg 来自 AskUser 面板还是授权栏
	picker               *picker.Picker        // 贴在输入框上方的内联列表（/agent /model /skills）
	pickerKind           string                // 当前内联列表的数据来源：agents | models | skills
	providerDlg          *dialog.ListDialog
	apiKeyDlg            *dialog.InputDialog
	modelDlg             *dialog.ListDialog    // connect 流程的模型选择
	modelSelectDlg       *dialog.ListDialog    // /model 命令的模型选择浮层
	modelSelectModels    []*config.ModelConfig // 浮层打开时的模型快照，选中后按索引映射（注册表 List 顺序可能变化，禁止二次拉取）
	agentSelectDlg       *dialog.ListDialog    // /agent 命令的 Agent 选择浮层
	agentSelectNames     []string              // 浮层列表项与 HiredAgents() 雇佣视图的名称映射
	agentSelectTeams     []string              // 与 agentSelectNames 平行的团队名映射（个人条目为空串）
	connectProvider      string
	connectProviderNames []string
	connectAPIKey        string
	connectModels        []string
	connectModelNames    []string
	daemonAddr           string
	fileTracker          *changes.Tracker
	activeOverlay        int
	permBar              permission.PermissionBar
	viewport             viewport.Model
	termWidth            int
	termHeight           int
	leftWidth            int
	rightWidth           int
	scrollToBottom       bool

	app      *appcore.App
	registry *SlashCommandRegistry

	executing   bool
	postExitCmd string

	// currentCancel cancels the running agent execution (for interrupt/stop).
	currentCancel context.CancelFunc

	// executingSessionID 记录当前本地执行所属的会话 ID（发起 Ask 时捕获的快照）。
	// 停止时据此级联强停派生子代理——不能用停止时刻的实时会话元数据：
	// 执行中允许切换会话/Agent，实时值可能已指向别的会话而漏杀旧会话的子代理。
	executingSessionID string

	// pendingAskUserData tracks an active AskUserPending event (non-blocking) for the dialog overlay.
	pendingAskUserData *events.AskUserPendingData

	// rpcAskUserQuestions stores AskUser questions received via RPC (used when daemon is connected).
	rpcAskUserQuestions []askQuestion

	// 多题表单的逐题作答进度：一次 AskUser 可带 1–4 题，面板一次呈现一题，
	// 答完自动进下一题，整组答完后一次性提交（协议只接受一条作答消息）。
	askFormQueue   []askQuestion
	askFormAnswers []askAnswer
	askFormIndex   int

	// rpcAskUserTargetSession 是子智能体提问冒泡时发起提问的子会话 ID。
	// 空表示主会话自身的提问，走原有恢复路径（答案发给当前会话）。
	rpcAskUserTargetSession string

	// RPC client for daemon communication.
	rpc          *daemonRPCClient
	rpcConnected bool

	// currentSessionID tracks the active session ID used in RPC messages.
	currentSessionID string

	// taskTracker 从 TaskCreate/TaskUpdate 工具结果中提取任务进度并同步到侧栏。
	taskTracker *taskTracker
}

func (m *rootModel) getLogger() goharnesslogging.Logger {
	if m.app != nil {
		return m.app.Logger()
	}
	return nil
}

var pendingPostExitCmd string

func NewProgram(cfg *appcore.MindxConfig) error {
	m := &rootModel{
		streamList:     conv.NewStreamList(),
		welcome:        welcome.New(),
		statusBar:      statusbar.New(),
		sidebar:        sidebar.New(),
		input:          input.New(),
		notifBar:       notify.New(),
		askChoices:     choices.New(),
		picker:         picker.New(),
		providerDlg:    dialog.NewListDialog(i18n.T("client.ui.dialog.provider.select")),
		apiKeyDlg:      dialog.NewInputDialog("API key", "API key"),
		modelDlg:       dialog.NewListDialog(i18n.T("client.ui.dialog.model.select")),
		modelSelectDlg: dialog.NewListDialog(i18n.T("client.ui.dialog.model.select")),
		agentSelectDlg: dialog.NewListDialog(i18n.T("client.ui.dialog.agent.select")),
		viewport:       newWrapViewport(),
		daemonAddr:     ":1314",
	}
	m.taskTracker = newTaskTracker()

	var err error
	m.app, err = appcore.DefaultApp(cfg, appcore.WithConsoleLog(false))
	if err != nil {
		m.notifBar.Add(data.Notification{Message: fmt.Sprintf(i18n.T("client.notify.init.failed"), err), Level: data.NotifError})
	} else {
		m.registry = BuiltinCommands(CommandDeps{
			App:     m.app,
			OnClear: func() { m.program.Send(clientmsg.ClearScreenMsg{}) },
			OnExit:  func() { m.program.Send(clientmsg.ExitMsg{}) },
			OnDoctor: func() {
				m.postExitCmd = "doctor"
			},
			OnConnect: func() { m.startConnectFlow() },
			OnAgentSwitch: func(name string) {
				m.program.Send(clientmsg.AgentSwitchMsg{AgentName: name})
			},
		})
		m.loadCommands()

		if m.app != nil {
			if _, err := m.app.EnsureSession(); err != nil {
				fmt.Fprintf(os.Stderr, "\nFATAL: EnsureSession failed at startup: %v\n", err)
				os.Exit(1)
			}
		}
		m.populateWelcome()

		// Wire ModelConfig pricing into TUI components
		m.wirePricing()
	}

	fmt.Print("\x1b[2J\x1b[H")
	p := tea.NewProgram(m)
	m.program = p

	// Resolve initial session ID for RPC messages
	if m.app != nil {
		meta := m.app.CurrentSessionMeta()
		if meta != nil {
			m.currentSessionID = meta.SessionID
		}
	}

	// Connect to daemon for RPC mode
	m.connectDaemon()

	if _, err := p.Run(); err != nil {
		return err
	}

	if pendingPostExitCmd == "doctor" {
		fmt.Print("\n🔧 " + i18n.T("client.doctor.starting") + "\n\n")
		self, err := os.Executable()
		if err != nil {
			return fmt.Errorf(i18n.T("error.executable.path"), err)
		}
		cmd := exec.Command(self, "doctor")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf(i18n.T("error.doctor.execute"), err)
		}
	}

	return nil
}

func (m *rootModel) handlePostExit() {
	pendingPostExitCmd = m.postExitCmd
}

func (m *rootModel) loadCommands() {
	cmds := m.registry.List()
	for _, c := range cmds {
		m.input.Commands = append(m.input.Commands, input.SlashCommand{
			Name:        c.Name,
			Description: c.Description,
		})
	}

	// @ 补全提供雇佣视图中的 Agent：未雇佣 Agent 不允许作为会话对象。
	// 已雇佣团队的负责人条目带团队标识（与团队对话 = 与负责人对话，由当前
	// 会话是否绑定团队决定注入）。
	teamLeader := make(map[string]string)
	for _, t := range m.app.HiredTeams() {
		teamLeader[t.Meta.Leader] = t.Meta.Name
	}
	for _, a := range m.app.HiredAgents() {
		desc := a.Meta.Description
		if team, ok := teamLeader[a.Meta.Name]; ok {
			desc = fmt.Sprintf("「%s」团队负责人 · %s", team, desc)
		}
		m.input.Agents = append(m.input.Agents, data.AgentInfo{
			Name:        a.Meta.Name,
			Description: desc,
		})
	}

	models := m.app.Models().List()
	for _, ml := range models {
		m.input.Models = append(m.input.Models, input.ModelItem{
			Name:        ml.Name,
			Description: ml.Description,
		})
	}

	sessions, _ := loadRecentSessions(m.app)
	m.input.Sessions = sessions
}

func loadRecentSessions(app *appcore.App) ([]input.SessionItem, error) {
	sessDB := app.SessDB()
	if sessDB == nil {
		return []input.SessionItem{
			{ID: "new", IsSpecial: true, SpecialType: "new"},
			{ID: "clear", IsSpecial: true, SpecialType: "clear"},
		}, nil
	}

	ctx := context.Background()
	sessions, err := goharnesssession.ListSessions(ctx, sessDB)
	if err != nil || len(sessions) == 0 {
		return []input.SessionItem{
			{ID: "new", IsSpecial: true, SpecialType: "new"},
			{ID: "clear", IsSpecial: true, SpecialType: "clear"},
		}, nil
	}

	var items []input.SessionItem
	maxSessions := 10
	if len(sessions) < maxSessions {
		maxSessions = len(sessions)
	}
	for i := 0; i < maxSessions; i++ {
		s := sessions[i]
		preview := ""
		if len(s.Messages) > 0 {
			preview = s.Messages[0].Content
			if len(preview) > 50 {
				preview = preview[:50] + "..."
			}
		}
		items = append(items, input.SessionItem{
			ID:        s.SessionID,
			AgentName: s.AgentName,
			Preview:   preview,
		})
	}

	items = append(items, input.SessionItem{ID: "new", IsSpecial: true, SpecialType: "new"})
	items = append(items, input.SessionItem{ID: "clear", IsSpecial: true, SpecialType: "clear"})

	return items, nil
}

func (m *rootModel) loadSessionHistory() {
	if m.app == nil {
		return
	}
	sessDB := m.app.SessDB()
	if sessDB == nil {
		return
	}

	sessionMeta := m.app.CurrentSessionMeta()
	sessionID := ""
	agentName := ""
	if sessionMeta != nil && sessionMeta.SessionID != "" {
		sessionID = sessionMeta.SessionID
		agentName = sessionMeta.AgentName
	}
	if sessionID == "" {
		return
	}
	if agentName == "" {
		agentName = m.app.CurrentAgentName()
	}

	s, loadErr := goharnesssession.Load(context.Background(), sessionID, agentName, sessDB, m.getLogger(),
		goharnesssession.WithModelContextResolver(m.app.ModelContextLength),
	)
	if loadErr != nil || s == nil {
		return
	}
	msgs := s.All()
	m.streamList.Streams = append(m.streamList.Streams,
		conv.StreamsFromMessages(sessionID, agentName, msgs)...)
	m.scrollToBottom = true
}

func (m *rootModel) loadSessionTokenUsage(sessionID, agentName string) {
	if m.app == nil || m.app.TokenUsageStore() == nil {
		return
	}
	if sessionID == "" {
		return
	}

	ctx := context.Background()
	records, err := m.app.TokenUsageStore().Query(ctx, goharnesssession.TokenUsageFilter{
		SessionID: sessionID,
	})
	if err != nil || len(records) == 0 {
		return
	}

	// Accumulate all historical records and seed the TUI components
	var totalInput, totalOutput, totalCached, totalAll int
	for _, r := range records {
		totalInput += r.PromptTokens
		totalOutput += r.CompletionTokens
		totalCached += r.CachedTokens
		// 计费口径：prompt + completion - cached，与后端 chargeableTokens 保持一致
		actual := r.PromptTokens + r.CompletionTokens - r.CachedTokens
		if actual < 0 {
			actual = 0
		}
		totalAll += actual
	}

	// Reset and seed StatusBar
	m.statusBar.TokensTotal = totalAll
	m.statusBar.PromptTokens = totalInput
	m.statusBar.CompletionTokens = totalOutput
	m.statusBar.CachedTokens = totalCached

	// Reset and seed Sidebar
	m.sidebar.PromptTokens = totalInput
	m.sidebar.CompletionTokens = totalOutput
	m.sidebar.CachedTokens = totalCached
	m.sidebar.TotalTokens = totalAll
	if len(records) > 0 {
		if records[len(records)-1].ModelName != "" {
			m.sidebar.ModelName = records[len(records)-1].ModelName
		}
	}
}

func (m *rootModel) populateWelcome() {
	if m.app == nil {
		return
	}
	m.welcome.Data = data.WelcomeData{
		Version:   m.app.Config().AppVersion,
		ModelName: "unknown",
	}

	sessionMeta := m.app.CurrentSessionMeta()
	if sessionMeta != nil {
		m.welcome.Data.Workspace = sessionMeta.ProjectDir
		m.welcome.Data.SessionID = sessionMeta.SessionID
	}
	// Fallback to actual working directory when no session is loaded yet
	if m.welcome.Data.Workspace == "" {
		if wd, err := os.Getwd(); err == nil {
			m.welcome.Data.Workspace = wd
		}
	}

	// Initialize file change tracker with the project directory
	if m.fileTracker == nil && m.welcome.Data.Workspace != "" {
		m.fileTracker = changes.NewTracker(m.welcome.Data.Workspace)
	}

	agentName := m.app.CurrentAgentName()
	// 展示主名 = Agent 昵称（IDENTITY.md nick_name），未配置时回退内部名
	displayAgent := agentName
	if ag := m.app.Agents().Get(agentName); ag != nil && ag.Meta.NickName != "" {
		displayAgent = ag.Meta.NickName
	}
	m.welcome.Data.AgentName = displayAgent
	m.statusBar.AgentName = displayAgent

	// Get model info from config
	if cfg := m.app.Config(); cfg != nil && cfg.LastModel != "" {
		if modelCfg := m.app.Models().Get(cfg.LastModel); modelCfg != nil {
			m.welcome.Data.ModelName = displayName(modelCfg.Title, modelCfg.Name)
			m.updateModelDisplay(modelCfg)
		}
	}

	if sessionMeta != nil && sessionMeta.SessionID != "" {
		m.welcome.Data.SessionID = sessionMeta.SessionID
	}
	m.loadSessionHistory()
	m.sidebar.SetWelcomeData(m.welcome.Data)
}

func (m *rootModel) wirePricing() {
	if m.app == nil {
		return
	}

	// StatusBar: total cost function using ModelConfig or default fallback
	m.statusBar.CostFn = func(modelName string, promptTokens, completionTokens, cachedTokens int) float64 {
		per1MIn, per1MOut, per1MInCache := appcore.DefaultInputCost, appcore.DefaultOutputCost, 0.0
		if model := m.app.Models().Get(modelName); model != nil {
			per1MIn, per1MOut, per1MInCache = model.CostPer1MIn, model.CostPer1MOut, model.CostPer1MInCache
		}
		return appcore.CalculateCost(per1MIn, per1MOut, per1MInCache, int64(promptTokens), int64(completionTokens), int64(cachedTokens))
	}

	// Sidebar: per-component cost breakdown using ModelConfig or default fallback
	m.sidebar.CostFunc = func(modelName string, promptTokens, completionTokens, cachedTokens int) (float64, float64, float64) {
		per1MIn, per1MOut, per1MInCache := appcore.DefaultInputCost, appcore.DefaultOutputCost, 0.0
		if model := m.app.Models().Get(modelName); model != nil {
			per1MIn, per1MOut, per1MInCache = model.CostPer1MIn, model.CostPer1MOut, model.CostPer1MInCache
		}
		netInput := promptTokens - cachedTokens
		if netInput < 0 {
			netInput = 0
		}
		inputCost := per1MIn / 1_000_000 * float64(netInput)
		outputCost := per1MOut / 1_000_000 * float64(completionTokens)
		cachedCost := per1MInCache / 1_000_000 * float64(cachedTokens)
		return inputCost, outputCost, cachedCost
	}
}

func displayName(title, name string) string {
	if title != "" {
		return title
	}
	return name
}

// modelKeyOf 构造模型参照组合串：Provider + "/" + Name；Provider 为空时退化为仅 Name。
// 与 goharness config 的 modelKey 格式保持一致，参照字段（LastModel/DefaultModel）用它消除同名歧义。
func modelKeyOf(provider, name string) string {
	if provider == "" {
		return name
	}
	return provider + "/" + name
}

func (m *rootModel) providerDisplayName(providerName string) string {
	if m.app == nil || providerName == "" {
		return providerName
	}
	p := m.app.Models().GetProvider(providerName)
	if p != nil && p.Title != "" {
		return p.Title
	}
	return providerName
}

func (m *rootModel) updateModelDisplay(model *config.ModelConfig) {
	if model == nil {
		return
	}
	m.statusBar.ModelName = displayName(model.Title, model.Name)
	if model.Provider != "" {
		m.statusBar.Provider = m.providerDisplayName(model.Provider)
	}
}

func (m *rootModel) updateActiveDialog(msg any) (tea.Model, tea.Cmd) {
	switch m.activeOverlay {
	case overlayConnectProvider:
		newDlg, cmd := m.providerDlg.Update(msg)
		m.providerDlg = newDlg
		return m, cmd
	case overlayConnectAPIKey:
		newDlg, cmd := m.apiKeyDlg.Update(msg)
		m.apiKeyDlg = newDlg
		return m, cmd
	case overlayConnectModel:
		newDlg, cmd := m.modelDlg.Update(msg)
		m.modelDlg = newDlg
		return m, cmd
	case overlayModelSelect:
		newDlg, cmd := m.modelSelectDlg.Update(msg)
		m.modelSelectDlg = newDlg
		return m, cmd
	case overlayAgentSelect:
		newDlg, cmd := m.agentSelectDlg.Update(msg)
		m.agentSelectDlg = newDlg
		return m, cmd
	}
	return m, nil
}

func (m *rootModel) windowSizeMsg() tea.WindowSizeMsg {
	return tea.WindowSizeMsg{Width: m.termWidth, Height: m.termHeight}
}

func (m *rootModel) updateWithState(msg tea.Msg, state string, scroll bool) (tea.Model, tea.Cmd) {
	m.statusBar.CurrentState = state
	return m.updateConversation(msg, scroll)
}

// updateConversation updates the conversation list with msg and optionally
// scrolls the viewport to the bottom. Used by most Update cases to eliminate
// the repeated 3-line pattern.
func (m *rootModel) updateConversation(msg tea.Msg, scrollToBottom bool) (tea.Model, tea.Cmd) {
	if scrollToBottom {
		m.scrollToBottom = true
	}
	newList, cmd := m.streamList.Update(msg)
	m.streamList = newList
	return m, cmd
}

// ============================================================
// Overlay key routing (AskUser dialog)
// ============================================================

func (m *rootModel) handleOverlayKey(e tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	return m.updateActiveDialog(e)
}

func (m *rootModel) handleOverlayPaste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	return m.updateActiveDialog(msg)
}

// activateInlineAskUser 把 AskUser 问题内联渲染进对话流，并激活选项面板。
// 一次提问可能带 1–4 题：面板一次只呈现一题（终端一张表单放不下），
// 答完自动进下一题，整组答完后一次性提交。面板活动期间输入栏隐藏（见 View）。
func (m *rootModel) activateInlineAskUser() {
	var questions []askQuestion
	switch {
	case m.pendingAskUserData != nil && len(m.pendingAskUserData.Questions) > 0:
		for _, q := range m.pendingAskUserData.Questions {
			questions = append(questions, askQuestion{
				ID:          q.ID,
				Question:    q.Question,
				Options:     q.Options,
				MultiSelect: q.MultiSelect,
			})
		}
	case len(m.rpcAskUserQuestions) > 0:
		questions = m.rpcAskUserQuestions
	default:
		return
	}

	m.askFormQueue = questions
	m.askFormAnswers = nil
	m.askFormIndex = 0
	m.showAskFormQuestion()
}

// showAskFormQuestion 呈现当前题；多题时标题带「第 i/N 题」。
func (m *rootModel) showAskFormQuestion() {
	if m.askFormIndex < 0 || m.askFormIndex >= len(m.askFormQueue) {
		return
	}
	q := m.askFormQueue[m.askFormIndex]
	prompt := q.Question
	if len(m.askFormQueue) > 1 {
		prompt = fmt.Sprintf("（第 %d/%d 题）%s", m.askFormIndex+1, len(m.askFormQueue), q.Question)
	}

	sessionID := m.currentSessionID
	if sessionID == "" && m.app != nil {
		if meta := m.app.CurrentSessionMeta(); meta != nil {
			sessionID = meta.SessionID
		}
	}
	if sessionID != "" {
		m.streamList.AppendQuestion(sessionID, prompt)
	}

	newPanel, _ := m.askChoices.Update(clientmsg.ShowChoicesMsg{
		Prompt:         prompt,
		Options:        q.Options,
		MultiSelect:    q.MultiSelect,
		AllowTextInput: true,
	})
	m.askChoices = newPanel
	// 逐题推进时也要重新认领后续 ChoiceSelectedMsg：这个标记原本只在
	// AskUserEventMsg 分支里置位，答完第一题后被清掉，第二题的回车会被
	// 当成授权栏选择（发 PermissionAllow 魔术词），面板直接消失、整组
	// 提问卡在挂起态。面板每次呈现都要同步一次。
	m.askChoicesActive = newPanel.Visible
}

// resetAskForm 清空逐题作答状态（取消或整组提交后调用）。
func (m *rootModel) resetAskForm() {
	m.askFormQueue = nil
	m.askFormAnswers = nil
	m.askFormIndex = 0
	m.pendingAskUserData = nil
	m.rpcAskUserQuestions = nil
	m.rpcAskUserTargetSession = ""
}

// renderAskAnswers 生成提交文本：
//   - 纯单选/开放的单题发答案原文本（对 LLM 最自然，也是旧客户端口径）；
//   - 其余情况（多题，或单题但涉及多选）发结构化 JSON，按 id 对齐。
//
// 多选的勾选放在 selected 数组里而不是拼成「A、B」：拼串后模型无法区分
// 「勾了两个选项」和「选了一个本身带顿号的标签」。answer 字段只承载单选
// 选项文本与用户自由输入。
func renderAskAnswers(answers []askAnswer) string {
	if len(answers) == 0 {
		return ""
	}
	if len(answers) == 1 && len(answers[0].Selected) == 0 {
		return answers[0].Answer
	}
	type wireAnswer struct {
		ID       string   `json:"id"`
		Selected []string `json:"selected,omitempty"`
		Answer   string   `json:"answer,omitempty"`
	}
	payload := struct {
		Answers []wireAnswer `json:"answers"`
	}{}
	for _, a := range answers {
		payload.Answers = append(payload.Answers, wireAnswer{
			ID:       a.ID,
			Selected: a.Selected,
			Answer:   a.Answer,
		})
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		parts := make([]string, 0, len(answers))
		for _, a := range answers {
			parts = append(parts, a.Answer)
		}
		return strings.Join(parts, "\n")
	}
	return string(raw)
}

// askCancelledText 是用户中途取消整组提问时提交的应答。
//
// 为什么要发而不是什么都不发：挂起的提问在会话侧仍登记着 ToolCallID，用户
// 下一条消息（哪怕与提问无关）会被当成「本条即回答」取走，问题被静默吞掉。
// 显式发一条放弃说明，既闭合挂起，也让模型知道该基于已有信息继续。
const askCancelledText = "（用户取消了本次提问，未作答。请基于已有信息继续，或稍后重新提问。）"

// recordAskAnswer 记录当前题的答案并推进游标。
//
// answer 是单选选项文本或自由输入，selected 是多选勾选项（保留原样，不拼接）。
// 返回 done=true 表示整组已答完，text 为可提交的应答文本；
// 返回 done=false 表示还有后续题目（调用方负责呈现下一题）。
// 单独抽出来是为了让「逐题推进 / 整组收口」这段状态机可以脱离 tea.Program
// 直接测（mapAskUserReply 负责渲染与发送，这里只动数据）。
func (m *rootModel) recordAskAnswer(answer string, selected []string) (done bool, text string) {
	if (answer == "" && len(selected) == 0) || m.askFormIndex < 0 || m.askFormIndex >= len(m.askFormQueue) {
		return false, ""
	}
	q := m.askFormQueue[m.askFormIndex]
	m.askFormAnswers = append(m.askFormAnswers, askAnswer{ID: q.ID, Answer: answer, Selected: selected})
	if m.askFormIndex+1 < len(m.askFormQueue) {
		m.askFormIndex++
		return false, ""
	}
	return true, renderAskAnswers(m.askFormAnswers)
}

// dispatchAskText 把一条作答文本按当前通路送出：
// RPC 模式下优先精确路由到发起提问的子会话，否则发主会话；本地模式走控制应答。
func (m *rootModel) dispatchAskText(text string, useRPC bool, targetSession string) {
	if text == "" {
		return
	}
	if !useRPC {
		// Local path: AskUser 作答是当前轮的控制应答，不能开新轮。
		m.program.Send(clientmsg.UserSendMsg{Text: text, ControlReply: "ask-answer"})
		return
	}
	if targetSession != "" {
		// 子代理提问冒泡：答案精确送达发起提问的子会话，daemon 据此
		// 注入挂起等待的子 exec（askCh）恢复其执行循环。
		if err := m.sendUserMessageTo(targetSession, text); err != nil {
			if l := m.getLogger(); l != nil {
				l.Error("send user message to sub-session failed", err, "session", targetSession)
			}
			m.notifBar.Add(data.Notification{
				Message: i18n.T("client.notify.rpc.send.failed"),
				Level:   data.NotifError,
			})
		}
		return
	}
	if m.currentSessionID != "" {
		m.rpcSendMessage(text)
	}
}

// mapAskUserReply 处理一次面板作答：记录当前题答案，未答完则进下一题，
// 整组答完后把答案作为一条用户消息提交（协议只接受一条作答消息）。
// 非阻塞流程下 LLM 循环已退出，答案以用户消息重入循环。
func (m *rootModel) mapAskUserReply(isMulti bool, index int, indices []int, customText string, cancelled bool) {
	useRPC := m.rpcConnected && len(m.rpcAskUserQuestions) > 0
	targetSession := m.rpcAskUserTargetSession

	if cancelled {
		// 半途取消也要闭环：已答的题不丢，未答的显式声明放弃。整组提问在
		// 协议上只有一个挂起点，中途取消只能用一条应答收口。
		m.resetAskForm()
		m.dispatchAskText(askCancelledText, useRPC, targetSession)
		return
	}
	if len(m.askFormQueue) == 0 || m.askFormIndex >= len(m.askFormQueue) {
		return
	}

	q := m.askFormQueue[m.askFormIndex]
	var answer string
	var selected []string
	if isMulti {
		for _, idx := range indices {
			if idx >= 0 && idx < len(q.Options) {
				selected = append(selected, q.Options[idx])
			}
		}
		// 多选的「其它」是自由文本，进 answer 字段；勾选项保持数组原样，
		// 不与文本混在一串里（否则模型分不清几个选项和带顿号的标签）。
		answer = customText
	} else {
		if customText != "" {
			answer = customText
		} else if index >= 0 && index < len(q.Options) {
			answer = q.Options[index]
		}
	}
	if answer == "" && len(selected) == 0 {
		// 没作答（如误触空提交）：保持当前题，不要吞掉整组提问。
		return
	}

	done, answerText := m.recordAskAnswer(answer, selected)
	if !done {
		// 还有下一题：推进面板，先不提交。
		m.showAskFormQuestion()
		return
	}
	m.resetAskForm()
	m.dispatchAskText(answerText, useRPC, targetSession)
}

// ============================================================
// Connect flow: Provider → API Key → Model
// ============================================================

func (m *rootModel) startConnectFlow() {
	if m.app == nil {
		m.notifBar.Add(data.Notification{Message: i18n.T("client.notify.system.uninitialized"), Level: data.NotifError})
		return
	}
	providers := m.app.Models().Providers()
	displayNames := make([]string, 0, len(providers))
	m.connectProviderNames = make([]string, 0, len(providers))
	for _, p := range providers {
		displayNames = append(displayNames, displayName(p.Title, p.Name))
		m.connectProviderNames = append(m.connectProviderNames, p.Name)
	}
	if len(displayNames) == 0 {
		m.notifBar.Add(data.Notification{Message: i18n.T("client.notify.no.provider"), Level: data.NotifWarning})
		return
	}
	m.providerDlg.SetItems(displayNames)
	m.providerDlg.Update(m.windowSizeMsg())
	m.activeOverlay = overlayConnectProvider
}

func (m *rootModel) modelsForProvider(providerName string) []string {
	if m.app == nil {
		return nil
	}
	allModels := m.app.Models().ListRaw()
	var display []string
	var names []string
	for _, mc := range allModels {
		if mc.Provider == providerName {
			display = append(display, displayName(mc.Title, mc.Name))
			names = append(names, mc.Name)
		}
	}
	m.connectModelNames = names
	return display
}

func (m *rootModel) saveConnectResult(modelName string) {
	if m.app == nil || m.connectProvider == "" {
		return
	}

	reg := m.app.Models()

	// 规则3: TUI不应修改Provider的APIKey字段，应将实际值存入CredentialStore。
	if m.connectAPIKey != "" {
		credStore := appcore.NewCredentialStore(m.app.Settings().UserPreferences())
		_ = credStore.Set(m.connectProvider, m.connectAPIKey)
	}

	cfg := m.app.Config()
	if cfg != nil {
		cfg.DefaultProvider = m.connectProvider
		if modelName != "" {
			cfg.LastModel = modelKeyOf(m.connectProvider, modelName)
		}
		_ = cfg.Save()
	}

	if modelName != "" {
		if modelCfg := reg.Get(modelName); modelCfg != nil {
			m.welcome.Data.ModelName = displayName(modelCfg.Title, modelCfg.Name)
			m.updateModelDisplay(modelCfg)
			if cfg := m.app.Config(); cfg != nil {
				cfg.LastModel = modelKeyOf(modelCfg.Provider, modelName)
				_ = cfg.Save()
			}
			_ = reg.Save(modelCfg)
		}
		// no-op
		_ = m.connectAPIKey // nolint:SA9003
		// APIKey已存入CredentialStore（上方），无需再持久化模型配置
		// no-op
	}

	label := fmt.Sprintf(i18n.T("client.notify.connected"), m.connectProvider)
	if modelName != "" {
		label += fmt.Sprintf(" / %s", modelName)
	}
	m.notifBar.Add(data.Notification{Message: label, Level: data.NotifSuccess})

	m.connectProvider = ""
	m.connectAPIKey = ""
	m.connectModels = nil
}

// ============================================================
// Daemon health check (1-minute interval)
// ============================================================

type daemonCheckResultMsg struct {
	Status clientmsg.DaemonConnStatus
}

func checkDaemonCmd(addr string) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(60 * time.Second)
		status := probeDaemon(addr)
		return daemonCheckResultMsg{Status: status}
	}
}

func probeDaemon(addr string) clientmsg.DaemonConnStatus {
	var host string
	if strings.HasPrefix(addr, ":") {
		host = "localhost" + addr
	} else if !strings.Contains(addr, ":") {
		host = addr + ":1314"
	} else {
		host = addr
	}

	conn, err := net.DialTimeout("tcp", host, 3*time.Second)
	if err != nil {
		return clientmsg.DaemonDisconnected
	}
	_ = conn.Close()
	return clientmsg.DaemonConnected
}

// ============================================================
// Main bubbletea update loop
// ============================================================

func (m *rootModel) Init() tea.Cmd {
	return tea.Batch(
		m.streamList.Init(),
		checkDaemonCmd(m.daemonAddr),
	)
}

func (m *rootModel) Update(e tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := e.(type) {
	case tea.WindowSizeMsg:
		w := clientmsg.WindowResizeMsg{Width: msg.Width, Height: msg.Height}
		m.dispatchToAll(w)
		m.resizeViewport(msg.Width, msg.Height)
		m.providerDlg.Update(msg)
		m.apiKeyDlg.Update(msg)
		m.modelDlg.Update(msg)
		m.modelSelectDlg.Update(msg)
		m.agentSelectDlg.Update(msg)

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			// 执行中 Ctrl+C 是“打断这一轮”，不是退出程序；
			// 只有真正空闲时才按退出处理（有草稿则先清空）。
			if m.executing {
				return m.Update(clientmsg.ExecutionCancelMsg{})
			}
			if m.input.TextBuffer.Len() > 0 {
				m.input.TextBuffer.Reset()
				m.input.CursorPos = 0
				return m, nil
			}
			m.handlePostExit()
			return m, tea.Quit
		}

		// Priority 1: dialog overlay (connect flow)
		if m.activeOverlay != overlayNone {
			return m.handleOverlayKey(msg)
		}

		// Priority 2: inline AskUser choices（输入栏此时隐藏）
		if m.askChoices.Visible {
			newPanel, cmd := m.askChoices.Update(msg)
			m.askChoices = newPanel
			return m, cmd
		}

		// Priority 2.5: 内联选择列表（/agent /model /skills）。面板开着时
		// 按键只归它，不能漏到输入框，否则回车会把半截命令当消息发出去。
		if m.picker.Visible {
			if msg.String() == "esc" {
				m.picker.Close()
				m.pickerKind = ""
				return m, nil
			}
			if m.picker.Update(msg) {
				return m.confirmPicker()
			}
			if isPickerKey(msg) {
				return m, nil
			}
			m.picker.Close()
			m.pickerKind = ""
		}

		// Priority 3: permission bar (tool security)
		if m.permBar.Visible {
			newBar, cmd := permission.UpdatePermissionBar(m.permBar, msg)
			m.permBar = newBar
			return m, cmd
		}

		m.input.Executing = m.executing
		_, inputCmd := m.input.Update(msg)
		newVp, vpCmd := m.viewport.Update(msg)
		m.viewport = newVp
		return m, tea.Batch(inputCmd, vpCmd)

	case tea.PasteMsg:
		if m.activeOverlay != overlayNone {
			return m.handleOverlayPaste(msg)
		}
		inp, cmd := m.input.Update(msg)
		m.input = inp
		return m, cmd

	case tea.MouseWheelMsg:
		newVp, cmd := m.viewport.Update(msg)
		m.viewport = newVp
		return m, cmd

	case clientmsg.WindowResizeMsg:
		m.dispatchToAll(msg)

	case clientmsg.UserSendMsg:
		return m.handleSend(msg)

	case clientmsg.AgentSwitchMsg:
		return m.handleAgentSwitch(msg)

	case clientmsg.SlashCommandMsg:
		return m.handleSlashCommand(msg)

	case clientmsg.SessionDoneMsg:
		m.executing = false
		m.currentCancel = nil
		return m.updateWithState(msg, i18n.T("client.status.idle"), true)

	case clientmsg.AgentErrorMsg:
		m.executing = false
		if !errors.Is(msg.Error, context.Canceled) {
			m.statusBar.CurrentState = i18n.T("client.status.error")
		}
		return m.updateConversation(msg, false)

	case timer.TickMsg:
		m.statusBar.Tick()
		return m.updateConversation(msg, false)

	case daemonCheckResultMsg:
		m.statusBar.DaemonStatus = msg.Status
		// 连接自愈：daemon 活着但 RPC 已断（心跳超时、daemon 重启等）时重连，
		// 否则所有入站事件永久丢失。
		if msg.Status == clientmsg.DaemonConnected && !m.rpcIsConnected() {
			m.connectDaemon()
		}
		return m, checkDaemonCmd(m.daemonAddr)

	case clientmsg.ThinkingDeltaMsg, clientmsg.ThinkingDoneMsg:
		return m.updateWithState(msg, i18n.T("client.status.thinking"), true)

	case clientmsg.ContentDeltaMsg:
		return m.updateWithState(msg, i18n.T("client.status.thinking"), true)

	case clientmsg.ToolExecEndMsg:
		// 任务工具的结果驱动侧栏任务面板实时刷新（非任务工具无副作用）。
		if m.taskTracker.applyToolResult(msg.ToolName, msg.Result) {
			m.sidebar.SetTasks(m.taskTracker.snapshot())
		}
		return m.updateWithState(msg, i18n.T("client.status.executing"), true)

	case clientmsg.ToolUseDeltaMsg, clientmsg.ToolExecStartMsg:
		return m.updateWithState(msg, i18n.T("client.status.executing"), true)

	case clientmsg.ExecutionSummaryMsg:
		m.statusBar.Update(msg)
		m.sidebar.AddTokenUsage(
			msg.TokensUsed.PromptTokens,
			msg.TokensUsed.CompletionTokens,
			msg.TokensUsed.CachedTokens,
			msg.TokensUsed.TotalTokens,
			m.statusBar.ModelName,
		)
		return m.updateConversation(msg, true)

	case clientmsg.FinalAnswerMsg:
		m.statusBar.CurrentState = i18n.T("client.status.complete")
		m.statusBar.Update(msg)
		return m.updateConversation(msg, true)

	case clientmsg.CollapseToggleMsg, clientmsg.ThinkCollapseMsg:
		return m.updateConversation(msg, false)

	case clientmsg.ToggleToolsFoldMsg:
		// 输入栏发出时不携带会话归属，此处补齐后转发给对话流。
		if msg.SessionID == "" {
			msg.SessionID = m.currentSessionID
		}
		return m.updateConversation(msg, false)

	case clientmsg.ClearScreenMsg:
		return m.updateWithState(msg, i18n.T("client.status.idle"), false)

	case clientmsg.MaxTurnsReachedMsg:
		// 正常边界（非错误）：结束执行态并给出建议提示。
		m.executing = false
		m.statusBar.CurrentState = i18n.T("client.status.complete")
		return m.updateConversation(msg, true)

	case clientmsg.TaskSummaryMsg, clientmsg.SubtaskSpawnedMsg, clientmsg.SubtaskCompletedMsg:
		return m.updateConversation(msg, true)

	// --- Inline AskUser: 问题入对话流 + 内联 Choices ---

	case clientmsg.AskUserEventMsg:
		m.statusBar.CurrentState = i18n.T("client.status.waiting.answer")
		m.activateInlineAskUser()
		m.askChoicesActive = m.askChoices.Visible
		return m, nil

	// --- Connect flow: Provider → API Key → Model ---

	case dialog.ListDialogResult:
		switch m.activeOverlay {
		case overlayConnectProvider:
			m.activeOverlay = overlayNone
			if !msg.Cancelled && msg.Index >= 0 && msg.Index < len(m.connectProviderNames) {
				m.connectProvider = m.connectProviderNames[msg.Index]
				m.activeOverlay = overlayConnectAPIKey
				m.apiKeyDlg = dialog.NewInputDialog("API key", "API key")
				m.apiKeyDlg.Visible = true
				m.apiKeyDlg.Update(m.windowSizeMsg())
			}
		case overlayConnectModel:
			m.activeOverlay = overlayNone
			if !msg.Cancelled && msg.Index >= 0 && msg.Index < len(m.connectModelNames) {
				m.saveConnectResult(m.connectModelNames[msg.Index])
			}
		case overlayModelSelect:
			m.activeOverlay = overlayNone
			// 按打开浮层时的快照映射索引；二次 List() 顺序可能与打开时不一致（map 遍历随机），
			// 曾导致选中的模型与实际切换的模型错位。
			if !msg.Cancelled && msg.Index >= 0 && msg.Index < len(m.modelSelectModels) {
				return m.handleSlashCommand(clientmsg.SlashCommandMsg{Name: "model", Args: []string{m.modelSelectModels[msg.Index].Name}})
			}
		case overlayAgentSelect:
			m.activeOverlay = overlayNone
			if !msg.Cancelled && msg.Index >= 0 && msg.Index < len(m.agentSelectNames) {
				// 团队条目：直接走团队切换（新建团队会话），不走 /agent 个人命令
				if team := m.agentSelectTeams[msg.Index]; team != "" {
					return m.handleAgentSwitch(clientmsg.AgentSwitchMsg{
						AgentName: m.agentSelectNames[msg.Index],
						TeamName:  team,
					})
				}
				return m.handleSlashCommand(clientmsg.SlashCommandMsg{Name: "agent", Args: []string{m.agentSelectNames[msg.Index]}})
			}
		}
		return m, nil

	case dialog.InputDialogResult:
		if m.activeOverlay == overlayConnectAPIKey {
			m.activeOverlay = overlayNone
			if !msg.Cancelled && msg.Value != "" {
				m.connectAPIKey = msg.Value
				m.connectModels = m.modelsForProvider(m.connectProvider)
				if len(m.connectModels) > 0 {
					m.modelDlg = dialog.NewListDialog(i18n.T("client.ui.dialog.model.select"))
					m.modelDlg.SetItems(m.connectModels)
					m.modelDlg.Update(m.windowSizeMsg())
					m.activeOverlay = overlayConnectModel
				} else {
					m.saveConnectResult("")
				}
			}
		}
		return m, nil

	// --- Permission request (tool security) ---

	case clientmsg.PermissionRequestMsg:
		m.statusBar.CurrentState = i18n.T("client.status.waiting.choice")
		newBar, _ := permission.UpdatePermissionBar(m.permBar, msg)
		m.permBar = newBar
		return m, nil

	case clientmsg.ChoiceSelectedMsg:
		// 来源分流：内联 AskUser 面板 → 组装答案作为用户消息重入对话循环；
		// 授权栏 → 发送对应魔术词。
		if m.askChoicesActive {
			m.askChoicesActive = false
			m.statusBar.CurrentState = i18n.T("client.status.idle")
			cancelled := msg.Index < 0 && len(msg.Indices) == 0
			m.mapAskUserReply(len(msg.Indices) > 0, msg.Index, msg.Indices, msg.CustomText, cancelled)
			return m, nil
		}

		m.statusBar.CurrentState = i18n.T("client.status.idle")
		// 记录授权请求来源会话 ID，用于构造带目标魔法词；随后清空 permBar。
		pendingSessionID := m.permBar.SessionID
		m.permBar = permission.PermissionBar{}

		if msg.Index < 0 {
			// User cancelled → nothing to do (LLM loop already paused)
			return m, nil
		}

		switch msg.Index {
		case permission.PermissionAllow, permission.PermissionAllowSession:
			magicWord := "PermissionAllow"
			if msg.Index == permission.PermissionAllowSession {
				magicWord = "PermissionAllowSession"
			}
			// 子智能体授权冒泡：携带目标子会话 ID 精确路由，避免多个子会话
			// 并发挂起时按先到先服务错位；主会话自身授权请求 SessionID 为空，
			// 保持无目标旧行为。
			if pendingSessionID != "" {
				magicWord += ": " + pendingSessionID
			}
			m.rpcSendMagicWord(magicWord)
		case permission.PermissionDeny:
			// 拒绝同样需要送达：主会话自身授权 → 合成拒绝结果并继续循环；
			// 子会话授权冒泡 → 路由拒绝让子会话换路执行，而非挂到 10 分钟超时。
			magicWord := "PermissionDeny"
			if pendingSessionID != "" {
				magicWord += ": " + pendingSessionID
			}
			m.rpcSendMagicWord(magicWord)
		}
		return m, nil

	// --- svc 事件对齐：会话队列 / 压缩 / 中断 / 用量 / 调度与升级广播 ---

	case clientmsg.MessageQueuedMsg:
		return m.updateWithState(msg, i18n.T("client.status.queued"), false)

	case clientmsg.MessageProcessingMsg:
		return m.updateWithState(msg, i18n.T("client.status.executing"), false)

	case clientmsg.LLMCancelledMsg:
		m.executing = false
		m.statusBar.CurrentState = i18n.T("client.status.cancelled")
		return m.updateConversation(msg, false)

	case clientmsg.LLMTimeoutMsg:
		return m.updateConversation(msg, false)

	case clientmsg.CompactionMsg, clientmsg.ContextCompactionMsg:
		m.notifBar.Add(data.Notification{
			Message: i18n.T("client.notify.context.compacted"),
			Level:   data.NotifInfo,
		})
		return m, nil

	case clientmsg.PermissionDeniedMsg:
		m.notifBar.Add(data.Notification{
			Message: fmt.Sprintf(i18n.T("client.notify.permission.denied"), msg.Reason),
			Level:   data.NotifWarning,
		})
		return m, nil

	case clientmsg.TokenUsageRecordedMsg:
		rec := msg.Record
		m.sidebar.AddTokenUsage(rec.PromptTokens, rec.CompletionTokens, rec.CachedTokens, rec.TotalTokens, rec.ModelName)
		return m, nil

	case clientmsg.ScheduleJobMsg:
		m.notifBar.Add(data.Notification{
			Message: fmt.Sprintf(i18n.T("client.notify.schedule.job"), msg.Status, msg.Content),
			Level:   data.NotifInfo,
		})
		return m, nil

	case clientmsg.DaemonUpdateMsg:
		if msg.Phase == "installed" {
			m.notifBar.Add(data.Notification{
				Message: fmt.Sprintf(i18n.T("client.notify.update.installed"), msg.Version),
				Level:   data.NotifWarning,
			})
		} else {
			m.notifBar.Add(data.Notification{
				Message: fmt.Sprintf(i18n.T("client.notify.update.available"), msg.Version),
				Level:   data.NotifInfo,
			})
		}
		return m, nil

	// --- Notifications ---

	case clientmsg.NotifTimeoutMsg:
		_, cmd := m.notifBar.Update(msg)
		return m, cmd

	case clientmsg.SessionLoadedMsg:
		m.statusBar.Update(msg)
		m.loadSessionTokenUsage(msg.SessionID, msg.AgentName)
		return m, nil

	case clientmsg.ExecutionCancelMsg:
		m.executing = false
		m.statusBar.CurrentState = i18n.T("client.status.cancelled")
		if m.rpcConnected {
			m.rpcCancelExecution()
		} else if m.currentCancel != nil {
			m.currentCancel()
			m.currentCancel = nil
			// 级联强停派生子代理：子执行循环运行在 Runtime.Ask 新建的独立
			// Background ctx 上，不随主 exec ctx（currentCancel）级联取消，
			// 必须经 CancelSubAgents 显式强停（与 daemon 侧停止路径同语义）。
			// 会话 ID 用发起 Ask 时捕获的快照 executingSessionID——执行中允许
			// 切换会话，停止时刻的实时元数据可能已指向别的会话。
			if m.executingSessionID != "" {
				if rt, rtErr := m.app.CurrentRuntime(); rtErr == nil {
					if n := rt.CancelSubAgents(m.executingSessionID); n > 0 {
						if l := m.getLogger(); l != nil {
							l.Info("主会话停止，已级联强停派生子代理",
								"session", m.executingSessionID, "count", n)
						}
					}
				}
			}
		}
		return m, nil

	case tea.InterruptMsg:
		m.executing = false
		m.handlePostExit()
		return m, tea.Quit

	case clientmsg.ExitMsg:
		m.handlePostExit()
		return m, tea.Quit
	}

	return m, nil
}

func (m *rootModel) dispatchToAll(w clientmsg.WindowResizeMsg) {
	m.welcome.Update(w)
	m.statusBar.Update(w)
	m.input.Update(w)
	m.notifBar.Update(w)
	newPanel, _ := m.askChoices.Update(w)
	m.askChoices = newPanel
	// streamList 不在此分发：它必须使用 viewport 实际宽度（leftWidth），
	// 全屏宽度会导致 markdown 按整屏渲染、右侧被 Sidebar 遮挡（见 resizeViewport）。
}

const (
	// resizeViewport 在首帧前无法得知各区域实际行数，只能用保守估计初始化；
	// 首帧起由 View() 的逐行统计经 updateViewportHeights 接管，消除双轨制抖动。
	resizeHeaderEstimate = 0
	resizeFooterEstimate = 4
	layoutSeparators     = 0
	resizeMinViewport    = 5
	viewMinViewport      = 3
)

func (m *rootModel) resizeViewport(termWidth, termHeight int) {
	m.termWidth = termWidth
	m.termHeight = termHeight

	// 两块独立面板：侧栏是固定宽度的次要面板，主区吃剩余列（flex:1）。
	// 侧栏宽度随窗口缩放，但保底 24 列，避免内容被挤成柱状。
	m.rightWidth = termWidth * 3 / 10
	if m.rightWidth < 22 {
		m.rightWidth = 22
	}
	if m.rightWidth > 30 {
		m.rightWidth = 30
	}
	m.leftWidth = termWidth - m.rightWidth

	vpHeight := termHeight - resizeHeaderEstimate - resizeFooterEstimate - layoutSeparators
	if vpHeight < resizeMinViewport {
		vpHeight = resizeMinViewport
	}
	m.updateViewportHeights(vpHeight)

	// 对话流宽度 = 主区内容宽（主区总宽减左右各一列内边距）。
	// 全屏宽度会让内容渲染到 Sidebar 底下。
	m.streamList.Update(clientmsg.WindowResizeMsg{Width: m.leftWidth - 2, Height: vpHeight})

	// 侧栏内容宽 = 侧栏总宽 - 竖线 1 列 - 左右内边距各 1 列。
	m.sidebar.Update(clientmsg.WindowResizeMsg{Width: m.rightWidth - 3, Height: vpHeight})
}

// updateViewportHeights 是视口高度写入的唯一入口：viewport 与侧边栏必须同帧一致，
// 分散写入正是原先 resizeViewport 固定值与 View 动态值互相打架的根源。
func (m *rootModel) updateViewportHeights(vpHeight int) {
	m.viewport.SetWidth(m.leftWidth - 2)
	m.viewport.SetHeight(vpHeight)
	m.sidebar.SyncHeight(vpHeight)
}

func (m *rootModel) handleSend(e clientmsg.UserSendMsg) (tea.Model, tea.Cmd) {
	if m.executing {
		return m, m.notifBar.Add(data.Notification{Message: i18n.T("client.notify.message.processing"), Level: data.NotifWarning})
	}

	agentName := m.app.CurrentAgentName()
	sessionMeta := m.app.CurrentSessionMeta()
	sessionID := ""
	if sessionMeta != nil {
		sessionID = sessionMeta.SessionID
	}

	preview := e.Text
	if len([]rune(preview)) > 80 {
		preview = string([]rune(preview)[:80]) + "..."
	}

	// 控制应答（AskUser 作答 / 授权决策）不是新提问：归入当前轮，
	// 授权魔术词只用于放行挂起的权限，不能作为用户气泡落进会话流。
	switch e.ControlReply {
	case "ask-answer":
		m.streamList.AppendReply(sessionID, agentName, e.Text)
	case "permission-answer":
		// 不渲染：魔术词是协议载荷，不是用户可见内容。
	default:
		m.streamList.AppendUserMessage(sessionID, agentName, e.Text)
	}

	// Use RPC path when connected to daemon
	if m.rpcConnected {
		text := e.Text
		if !strings.HasPrefix(text, "@") {
			text = "@" + agentName + " " + text
		}
		m.currentSessionID = sessionID
		m.rpcSendMessage(text)
		return m, nil
	}

	// Fallback: in-process execution
	m.executing = true
	// 捕获本次执行的会话 ID 快照：停止时级联强停派生子代理的登记键
	// （执行中切换会话不影响该值，保证停止动作作用于发起执行的会话）。
	m.executingSessionID = sessionID
	m.statusBar.CurrentState = i18n.T("client.status.thinking")
	m.statusBar.SessionStart = time.Now()
	m.statusBar.SessionDuration = 0

	if sessionMeta == nil || sessionMeta.SessionID == "" {
		panic(fmt.Sprintf("FATAL: no active session meta (app.EnsureSession must be called before send), agent=%s", m.app.CurrentAgentName()))
	}

	if l := m.getLogger(); l != nil {
		l.Info("user send (local)", "session", sessionID, "preview", preview)
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.currentCancel = cancel

	go func() {
		defer cancel()
		defer func() {
			if p := recover(); p != nil {
				if l := m.getLogger(); l != nil {
					l.Error("handleSend panic", fmt.Errorf("%v", p), "session", sessionID)
				}
				m.program.Send(clientmsg.AgentErrorMsg{
					SessionID: sessionID,
					Error:     fmt.Errorf("handleSend panic: %v", p),
				})
			}
		}()

		rt, err := m.app.CurrentRuntime()
		if err != nil {
			m.program.Send(clientmsg.AgentErrorMsg{SessionID: sessionID, Error: fmt.Errorf(i18n.T("client.notify.runtime.unavailable"), err)})
			m.program.Send(clientmsg.SessionDoneMsg{SessionID: sessionID})
			return
		}

		s := m.app.NewSessionFromMeta()
		if s == nil {
			m.program.Send(clientmsg.AgentErrorMsg{SessionID: sessionID, Error: fmt.Errorf("%s", i18n.T("client.notify.session.create.failed"))})
			m.program.Send(clientmsg.SessionDoneMsg{SessionID: sessionID})
			return
		}

		ask := rt.Ask(agentName, e.Text, s).WithContext(ctx)

		ask.OnContent(func(c string) {
			m.program.Send(clientmsg.ContentDeltaMsg{SessionID: sessionID, Content: c})
		})
		ask.OnThinking(func(c string) {
			m.program.Send(clientmsg.ThinkingDeltaMsg{SessionID: sessionID, Content: c})
		})
		ask.OnToolUseDelta(func(d events.ToolUseDeltaData) {
			m.program.Send(clientmsg.ToolUseDeltaMsg{
				SessionID: sessionID, Index: d.Index, ID: d.ID, Name: d.Name, Arguments: d.Arguments,
			})
		})
		ask.OnThinkingDone(func() {
			m.program.Send(clientmsg.ThinkingDoneMsg{SessionID: sessionID})
		})
		ask.OnToolStart(func(d events.ToolExecStartData) {
			if m.fileTracker != nil {
				m.fileTracker.ToolExecStart(d.Params)
			}
			m.program.Send(clientmsg.ToolExecStartMsg{
				SessionID: sessionID, ToolName: d.ToolName, Params: d.Params,
			})
		})
		ask.OnToolEnd(func(d events.ToolExecEndData) {
			var diffText string
			var diffAdds, diffDels int
			var diffFile string
			if m.fileTracker != nil {
				m.fileTracker.ToolExecEnd()
				changes := m.fileTracker.Snapshot()
				m.sidebar.SetFileChanges(changes)
				if len(changes) > 0 {
					last := changes[len(changes)-1]
					diffText = last.Diff
					diffAdds = last.Additions
					diffDels = last.Deletions
					diffFile = last.File
				}
			}
			m.program.Send(clientmsg.ToolExecEndMsg{
				SessionID: sessionID, ToolName: d.ToolName, ToolCallID: d.ToolCallID,
				Success: d.Success, Result: d.Result, Error: d.Error, Duration: d.Duration,
				DiffText: diffText, DiffAdds: diffAdds, DiffDels: diffDels, DiffFile: diffFile,
			})
		})
		ask.OnExecutionSummary(func(d events.ExecutionSummaryData) {
			m.program.Send(clientmsg.ExecutionSummaryMsg{
				SessionID: sessionID, Duration: d.TotalDuration, TokensUsed: d.TokensUsed, ToolCalls: d.ToolCalls,
			})
		})
		ask.OnLoopEnd(func(d events.CycleInfo) {
			// TerminationReason 是判定「本轮是否产出最终答案」的权威信号
			// （completed 等价于 OpenAI finish_reason=stop），必须透传给对话流，
			// 供其精确区分过程 content 与最终答案（推理区语义）。
			m.program.Send(clientmsg.IterationMsg{
				SessionID: sessionID, Iteration: d.Iteration,
				TerminationReason: d.TerminationReason, Duration: d.Duration,
			})
		})
		var tokenUsage goharnesssession.TokenUsage
		ask.OnTokenUsageRecorded(func(d goharnesssession.TokenUsageRecord) {
			tokenUsage.PromptTokens += d.PromptTokens
			tokenUsage.CompletionTokens += d.CompletionTokens
			tokenUsage.CachedTokens += d.CachedTokens
			tokenUsage.ReasoningTokens += d.ReasoningTokens
			// 累计计费口径，与后端 chargeableTokens 保持一致
			actual := d.PromptTokens + d.CompletionTokens - d.CachedTokens
			if actual < 0 {
				actual = 0
			}
			tokenUsage.TotalTokens += actual
			tokenUsage.Timestamp = d.Timestamp
			m.program.Send(clientmsg.ExecutionSummaryMsg{
				SessionID:  sessionID,
				TokensUsed: tokenUsage,
			})
		})
		// NOTE: Old WithGrantCache / localGrantCache non-blocking permission
		// flow has been removed. Permission resumption now flows through
		// the PermissionAllow / PermissionDeny magic words (see
		// agents.resolvePermissionMagicWord). The runtime intercepts the
		// magic word before it reaches the LLM, drains
		// session.PendingPermission, and runs the tool (Allow) or appends
		// a "Permission Denied" result (Deny).

		ask.OnAskUserPending(func(d events.AskUserPendingData) {
			m.pendingAskUserData = &d
			m.program.Send(clientmsg.AskUserEventMsg{})
		})
		ask.OnPermissionPending(func(d events.PermissionPendingData) {
			m.program.Send(clientmsg.PermissionRequestMsg{
				ToolName: d.ToolName, Reason: d.Reason, SecurityLevel: int(d.SecurityLevel),
			})
		})
		ask.OnError(func(errStr string) {
			m.program.Send(clientmsg.AgentErrorMsg{SessionID: sessionID, Error: errors.New(errStr)})
		})
		ask.OnLLMTimeout(func(d events.LLMTimeoutData) {
			m.program.Send(clientmsg.LLMTimeoutMsg{
				SessionID: sessionID, Timeout: d.Timeout, Elapsed: d.Elapsed, Error: d.Error,
			})
		})
		ask.OnLLMCancelled(func(d events.LLMCancelledData) {
			m.program.Send(clientmsg.LLMCancelledMsg{
				SessionID: sessionID, Elapsed: d.Elapsed,
			})
		})
		ask.OnLLMRetry(func(d events.LLMRetryData) {
			m.program.Send(clientmsg.LLMRetryMsg{
				SessionID: sessionID, Provider: d.Provider, Model: d.Model,
				StatusCode: d.StatusCode, Attempt: d.Attempt, MaxAttempts: d.MaxAttempts,
				RetryAfter: d.RetryAfter, Error: d.Error, Phase: d.Phase,
			})
		})
		ask.OnMaxTurnsReached(func(d events.MaxTurnsReachedData) {
			m.program.Send(clientmsg.MaxTurnsReachedMsg{
				SessionID: sessionID, TurnsCompleted: d.TurnsCompleted, MaxTurns: d.MaxTurns, Suggestion: d.Suggestion,
			})
		})
		ask.OnAnswer(func(answer string) {
			m.program.Send(clientmsg.FinalAnswerMsg{SessionID: sessionID, Content: answer})
		})

		_, err = ask.Run()
		if err != nil {
			m.program.Send(clientmsg.AgentErrorMsg{SessionID: sessionID, Error: err})
		}
		m.program.Send(clientmsg.SessionDoneMsg{SessionID: sessionID})
	}()

	return m, nil
}

// resolveSessionForAgent 落实"Agent 切换即 Session 切换"的强规则：
// 从服务端读取当前 ProjectDir 下的全部会话，过滤出新 Agent 所属的会话并取
// 最新一条；不存在则在该 Agent + ProjectDir 下创建新会话。
// teamName 非空时（团队切换）只复用绑定该团队的会话，新建会话也绑定该团队；
// 空串（个人切换）只复用未绑定团队的会话——团队会话与个人会话互不复用。
func (m *rootModel) resolveSessionForAgent(agentName string, teamName ...string) (*goharnesssession.SessionInfo, error) {
	team := ""
	if len(teamName) > 0 {
		team = teamName[0]
	}
	projectDir := ""
	if meta := m.app.CurrentSessionMeta(); meta != nil && meta.ProjectDir != "" {
		projectDir = meta.ProjectDir
	} else if wd, err := os.Getwd(); err == nil {
		projectDir = wd
	}

	ctx := context.Background()
	sessions, err := goharnesssession.ListSessions(ctx, m.app.SessDB())
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}

	var latest *goharnesssession.SessionInfo
	for i := range sessions {
		s := &sessions[i]
		if s.AgentName != agentName || s.ProjectDir != projectDir || s.TeamName != team {
			continue
		}
		if latest == nil || s.LastActivityAt.After(latest.LastActivityAt) {
			latest = s
		}
	}
	if latest != nil {
		return m.app.SwitchSession(latest.SessionID)
	}
	return m.app.CreateSession(agentName, projectDir, team)
}

func (m *rootModel) handleAgentSwitch(e clientmsg.AgentSwitchMsg) (tea.Model, tea.Cmd) {
	if m.executing {
		m.executing = false
	}

	// Update the app config with the new agent name
	cfg := m.app.Config()
	if cfg != nil {
		cfg.LastAgent = e.AgentName
		_ = cfg.Save()
	}

	// 强规则：Agent 变更必须联动 Session 切换（复用最新或创建新的），
	// 失败不阻断切换本身——保留旧会话上下文并提示用户。
	// 团队条目（e.TeamName 非空）：会话绑定该团队；个人条目：不绑定。
	newMeta, sessErr := m.resolveSessionForAgent(e.AgentName, e.TeamName)
	var sessNotifCmd tea.Cmd
	if sessErr != nil {
		sessNotifCmd = m.notifBar.Add(data.Notification{
			Message: fmt.Sprintf(i18n.T("client.notify.session.resolve.failed"), e.AgentName, sessErr),
			Level:   data.NotifWarning,
		})
	}

	m.statusBar.AgentName = e.AgentName

	// Session 相关数据全部刷新：对话流按新会话历史重建，
	// 输入框会话列表、侧栏欢迎信息、任务面板随新会话归零。
	m.streamList.Clear()
	m.loadSessionHistory()
	if newSessions, err := loadRecentSessions(m.app); err == nil {
		m.input.Sessions = newSessions
	}
	m.taskTracker.reset()
	m.sidebar.SetTasks(nil)
	if newMeta != nil {
		m.currentSessionID = newMeta.SessionID
		m.statusBar.Update(clientmsg.SessionLoadedMsg{
			AgentName: newMeta.AgentName,
			SessionID: newMeta.SessionID,
		})
		m.welcome.Data.SessionID = newMeta.SessionID
	}
	m.sidebar.SetWelcomeData(m.welcome.Data)
	m.scrollToBottom = true

	switchedCmd := m.notifBar.Add(data.Notification{
		Message: fmt.Sprintf(i18n.T("client.notify.agent.switched"), e.AgentName),
		Level:   data.NotifInfo,
	})
	return m, tea.Batch(sessNotifCmd, switchedCmd)
}

func (m *rootModel) handleSlashCommand(e clientmsg.SlashCommandMsg) (tea.Model, tea.Cmd) {
	// 列表类命令先拦截：它们是“挑一个”的动作，直接开内联列表，
	// 不把清单打进对话区。
	if m.app != nil {
		switch {
		case (e.Name == "agent" || e.Name == "agents") && len(e.Args) == 0:
			return m.openAgentPicker()
		case (e.Name == "model" || e.Name == "models") && len(e.Args) == 0:
			return m.openModelPicker()
		case e.Name == "skills" && len(e.Args) == 0:
			return m.openSkillPicker()
		}
	}

	cmd := m.registry.Get(e.Name)
	if cmd == nil {
		return m, m.notifBar.Add(data.Notification{Message: fmt.Sprintf(i18n.T("client.notify.command.unknown"), e.Name), Level: data.NotifWarning})
	}

	result := cmd.Run(e.Args)

	switch e.Name {
	case "chat":
		clearCmd := m.refreshAfterChatOp(result)
		if result.Message != "" {
			level := data.NotifInfo
			if result.Success {
				level = data.NotifSuccess
			}
			return m, tea.Batch(
				m.notifBar.Add(data.Notification{Message: result.Message, Level: level}),
				clearCmd,
			)
		}
		return m, clearCmd
	case "model":
		// 无参数：升级为居中浮层选择器（替代原先塞进通知栏的多行文本列表）。
		if len(e.Args) == 0 {
			return m.openModelSelectDialog()
		}
		if result.Success {
			modelName := e.Args[0]
			if modelCfg := m.app.Models().Get(modelName); modelCfg != nil {
				m.welcome.Data.ModelName = displayName(modelCfg.Title, modelCfg.Name)
				m.updateModelDisplay(modelCfg)
				if cfg := m.app.Config(); cfg != nil {
					cfg.LastModel = modelKeyOf(modelCfg.Provider, modelName)
					_ = cfg.Save()
				}
			}
			result.Message = fmt.Sprintf(i18n.T("client.notify.model.switched"), modelName)
		}
		m.input.Models, _ = reloadModels(m.app)
	case "agent":
		// 无参数：打开 Agent 浮层选择器（Role (name) - Description 格式）。
		if len(e.Args) == 0 {
			return m.openAgentSelectDialog()
		}
	case "doctor":
		m.handlePostExit()
		return m, tea.Quit
	}

	if result.Message != "" {
		level := data.NotifInfo
		if result.Success {
			level = data.NotifSuccess
		}
		return m, m.notifBar.Add(data.Notification{Message: result.Message, Level: level})
	}
	return m, nil
}

func (m *rootModel) refreshAfterChatOp(result CommandResult) tea.Cmd {
	if !result.Success {
		return nil
	}

	sessionMeta := m.app.CurrentSessionMeta()
	if sessionMeta != nil {
		m.statusBar.Update(clientmsg.SessionLoadedMsg{
			AgentName: sessionMeta.AgentName,
			SessionID: sessionMeta.SessionID,
		})
		m.statusBar.AgentName = sessionMeta.AgentName
		m.welcome.Data.SessionID = sessionMeta.SessionID
	}

	// Update model display from config
	if cfg := m.app.Config(); cfg != nil && cfg.LastModel != "" {
		if modelCfg := m.app.Models().Get(cfg.LastModel); modelCfg != nil {
			m.updateModelDisplay(modelCfg)
		}
	}

	m.streamList.Clear()
	m.loadSessionHistory()
	newSessions, _ := loadRecentSessions(m.app)
	m.input.Sessions = newSessions

	// 会话切换后任务快照随之失效：清空追踪并同步侧栏。
	// 历史会话的任务状态在 KVStore 中持久存在，但 TUI 不回放（与对话流同策略）。
	m.taskTracker.reset()
	m.sidebar.SetTasks(nil)

	return func() tea.Msg {
		return clientmsg.ClearScreenMsg{}
	}
}

// isPickerKey 判断按键是否属于内联列表的操作键（这类键必须被面板吞掉）。
func isPickerKey(msg tea.KeyPressMsg) bool {
	switch tea.Key(msg).Code {
	case tea.KeyUp, tea.KeyDown, tea.KeyPgUp, tea.KeyPgDown,
		tea.KeyHome, tea.KeyEnd, tea.KeyEnter, tea.KeyEsc, tea.KeyTab:
		return true
	}
	return false
}

// showPicker 装载内联列表并把它贴在输入框上方。
func (m *rootModel) showPicker(kind, title, hint string, items []picker.Item) (tea.Model, tea.Cmd) {
	if len(items) == 0 {
		return m, m.notifBar.Add(data.Notification{Message: "没有可选项", Level: data.NotifWarning})
	}
	m.pickerKind = kind
	m.picker.Width = m.termWidth
	m.picker.MaxRows = 8
	m.picker.Set(title, hint, items)
	return m, nil
}

// openAgentPicker 列出 Agent：当前项打 ▶，未雇佣项仍列出但不可选。
func (m *rootModel) openAgentPicker() (tea.Model, tea.Cmd) {
	if m.app == nil || m.app.Agents() == nil {
		return m, m.notifBar.Add(data.Notification{Message: i18n.T("client.notify.system.uninitialized"), Level: data.NotifWarning})
	}
	agents := m.app.Agents().List()
	cur := m.app.CurrentAgentName()
	items := make([]picker.Item, 0, len(agents))
	for _, a := range agents {
		title := a.Meta.NickName
		if title == "" {
			title = a.Meta.Name
		}
		items = append(items, picker.Item{
			Key:      a.Meta.Name,
			Title:    title + " @" + a.Meta.Name,
			Desc:     oneLine(a.Meta.Description, 26),
			Current:  a.Meta.Name == cur,
			Disabled: !a.Meta.Hired && a.Meta.Name != cur,
		})
	}
	return m.showPicker("agents", "切换 Agent", "", items)
}

// openModelPicker 列出模型：当前项打 ▶，回车即切换。
func (m *rootModel) openModelPicker() (tea.Model, tea.Cmd) {
	if m.app == nil || m.app.Models() == nil {
		return m, m.notifBar.Add(data.Notification{Message: i18n.T("client.notify.system.uninitialized"), Level: data.NotifWarning})
	}
	models := m.app.Models().List()
	if len(models) == 0 {
		return m, m.notifBar.Add(data.Notification{Message: i18n.T("client.notify.no.provider"), Level: data.NotifWarning})
	}
	var cur string
	if cfg := m.app.Config(); cfg != nil {
		cur = cfg.LastModel
	}
	items := make([]picker.Item, 0, len(models))
	for _, ml := range models {
		title := ml.Title
		if title == "" {
			title = ml.Name
		}
		items = append(items, picker.Item{
			Key:     ml.Name,
			Title:   title,
			Desc:    ml.Provider,
			Current: ml.Name == cur || modelKeyOf(ml.Provider, ml.Name) == cur,
		})
	}
	return m.showPicker("models", "切换模型", "", items)
}

// openSkillPicker 列出当前 Agent 的可用技能（只读浏览，不进对话区）。
func (m *rootModel) openSkillPicker() (tea.Model, tea.Cmd) {
	if m.app == nil || m.app.Skills() == nil {
		return m, m.notifBar.Add(data.Notification{Message: "❌ 技能库未初始化", Level: data.NotifWarning})
	}
	reg := m.app.Skills().RegistryFor(m.app.CurrentAgentName())
	if reg == nil {
		return m, m.notifBar.Add(data.Notification{Message: "当前 Agent 没有可用技能", Level: data.NotifWarning})
	}
	skills := reg.List()
	items := make([]picker.Item, 0, len(skills))
	for _, s := range skills {
		items = append(items, picker.Item{
			Key:   s.Name,
			Title: s.Name,
			Desc:  oneLine(s.Description, 40),
		})
	}
	return m.showPicker("skills", "可用技能", "↑↓ 滚动 · Enter 看简介 · Esc 关闭", items)
}

// confirmPicker 执行选中项：Agent 切换、模型切换、技能看简介。
func (m *rootModel) confirmPicker() (tea.Model, tea.Cmd) {
	it := m.picker.Selected()
	kind := m.pickerKind
	m.picker.Close()
	m.pickerKind = ""
	if it == nil {
		return m, nil
	}
	switch kind {
	case "agents":
		return m.Update(clientmsg.AgentSwitchMsg{AgentName: it.Key})
	case "models":
		return m.Update(clientmsg.SlashCommandMsg{Name: "model", Args: []string{it.Key}})
	case "skills":
		return m, m.notifBar.Add(data.Notification{
			Message: fmt.Sprintf("%s：%s", it.Title, it.Desc),
			Level:   data.NotifInfo,
		})
	}
	return m, nil
}

// openModelSelectDialog 激活 /model 的居中浮层选择器。// 打开时对 m.app.Models().List() 做快照存入 modelSelectModels，
// 列表项与快照同序，ListDialogResult.Index 映射回快照中的模型。
func (m *rootModel) openModelSelectDialog() (tea.Model, tea.Cmd) {
	if m.app == nil || m.app.Models() == nil {
		return m, m.notifBar.Add(data.Notification{Message: i18n.T("client.notify.system.uninitialized"), Level: data.NotifWarning})
	}
	models := m.app.Models().List()
	if len(models) == 0 {
		return m, m.notifBar.Add(data.Notification{Message: i18n.T("client.notify.no.provider"), Level: data.NotifWarning})
	}
	m.modelSelectModels = models
	names := make([]string, len(models))
	for i, ml := range models {
		names[i] = displayName(ml.Title, ml.Name)
	}
	m.modelSelectDlg = dialog.NewListDialog(i18n.T("client.ui.dialog.model.select"))
	m.modelSelectDlg.SetItems(names)
	m.modelSelectDlg.Update(m.windowSizeMsg())
	m.activeOverlay = overlayModelSelect
	return m, nil
}

// openAgentSelectDialog 激活 /agent 的居中浮层选择器。
// 条目两类：团队条目（已雇佣团队，格式 "「昵称」团队 (N 名成员) - 描述"，
// 映射名 = team.Leader）在前，个人条目（"Role (name) - Description"）在后；
// 已雇佣团队的负责人个人条目跳过（找队长 = 找团队，去重避免双入口歧义）。
// agentSelectNames/agentSelectTeams 与列表项同序，ListDialogResult.Index
// 映射回 Agent 名称与团队名后走 handleAgentSwitch 链路。
func (m *rootModel) openAgentSelectDialog() (tea.Model, tea.Cmd) {
	if m.app == nil || m.app.Agents() == nil {
		return m, m.notifBar.Add(data.Notification{Message: i18n.T("client.notify.system.uninitialized"), Level: data.NotifWarning})
	}
	// 选择器只列已雇佣 Agent：未雇佣 Agent 不允许切入会话
	agents := m.app.HiredAgents()
	teams := m.app.HiredTeams()

	// 已雇佣团队的负责人：个人条目跳过（其团队条目已代表）
	teamLeader := make(map[string]bool, len(teams))
	for _, t := range teams {
		teamLeader[t.Meta.Leader] = true
	}

	items := make([]string, 0, len(teams)+len(agents))
	m.agentSelectNames = make([]string, 0, len(teams)+len(agents))
	m.agentSelectTeams = make([]string, 0, len(teams)+len(agents))
	for _, t := range teams {
		name := t.Meta.NickName
		if name == "" {
			name = t.Meta.Name
		}
		desc := t.Meta.Description
		if desc == "" {
			desc = "—"
		}
		items = append(items, fmt.Sprintf("「%s」团队 (%d 名成员) - %s", name, len(t.Meta.Members), desc))
		m.agentSelectNames = append(m.agentSelectNames, t.Meta.Leader)
		m.agentSelectTeams = append(m.agentSelectTeams, t.Meta.Name)
	}
	for _, a := range agents {
		if teamLeader[a.Meta.Name] {
			continue
		}
		if a.Meta.Role != "" {
			items = append(items, fmt.Sprintf("%s (%s) - %s", a.Meta.Role, a.Meta.Name, a.Meta.Description))
		} else {
			items = append(items, displayName(a.Meta.Name, a.Meta.Name)+" - "+a.Meta.Description)
		}
		m.agentSelectNames = append(m.agentSelectNames, a.Meta.Name)
		m.agentSelectTeams = append(m.agentSelectTeams, "")
	}
	if len(items) == 0 {
		return m, m.notifBar.Add(data.Notification{
			Message: "暂无已雇佣的 Agent：可执行 mindx agent hire <name> 或在 AgentBrowser 中雇佣",
			Level:   data.NotifWarning,
		})
	}
	m.agentSelectDlg = dialog.NewListDialog(i18n.T("client.ui.dialog.agent.select"))
	m.agentSelectDlg.SetItems(items)
	m.agentSelectDlg.Update(m.windowSizeMsg())
	m.activeOverlay = overlayAgentSelect
	return m, nil
}

func reloadModels(app *appcore.App) ([]input.ModelItem, error) {
	if app == nil || app.Models() == nil {
		return []input.ModelItem{}, nil
	}
	models := app.Models().List()
	var items []input.ModelItem
	for _, ml := range models {
		items = append(items, input.ModelItem{
			Name:        ml.Name,
			Description: ml.Description,
		})
	}
	return items, nil
}

// fitToScreen 是视图的最后一道防线：任何组件算错行宽或行数，超出的部分
// 在这里被裁掉，绝不允许送给 alt-screen。alt-screen 内容一旦超过终端高度
// 只能整体滚动，表现就是界面被顶烂、上一帧的内容堆在顶上再也擦不掉。
func fitToScreen(view string, width, height int) string {
	if width <= 0 || height <= 0 {
		return view
	}
	lines := strings.Split(view, "\n")
	for i, l := range lines {
		if ansi.StringWidth(l) > width {
			lines[i] = ansi.Truncate(l, width, "")
		}
	}
	if len(lines) > height {
		// 超屏时保住底部（状态栏、选择面板、输入栏都是底部），
		// 牺牲对话流顶部。
		lines = lines[len(lines)-height:]
	}
	return strings.Join(lines, "\n")
}

func (m *rootModel) View() tea.View {
	notifView := m.notifBar.View()
	statusView := m.statusBar.View()
	// 对话流与状态栏之间要一条分隔线：只靠留白分层没有边界感。
	if statusView != "" && m.termWidth > 0 {
		statusView = style.Divider(strings.Repeat("─", m.termWidth)) + "\n" + statusView
	}
	inputView := m.input.View()
	permView := permission.ViewPermissionBar(m.permBar, m.termWidth)
	choicesView := m.askChoices.View()

	headerStr := notifView

	m.input.Hidden = m.permBar.Visible || m.askChoices.Visible
	bottomArea := inputView

	// 底部区域互斥：授权栏 > 内联 AskUser 选项 > 输入栏。
	switch {
	case m.permBar.Visible:
		bottomArea = permView
	case m.askChoices.Visible:
		bottomArea = choicesView
	}

	// 空块不占行：JoinVertical 会把空串当成一行空白，
	// 那就是状态栏上下各多一条空行的来源。
	lineCount := func(s string) int {
		if strings.TrimSpace(s) == "" {
			return 0
		}
		return strings.Count(s, "\n") + 1
	}
	headerLines := lineCount(headerStr)
	statusLines := lineCount(statusView)
	bottomLines := lineCount(bottomArea)
	pickerView := ""
	pickerLines := 0
	if m.picker.Visible {
		m.picker.Width = m.termWidth
		// 强制按终端宽度左对齐：不锁宽度时，内联面板会被外层布局
		// 按最长行推算宽度而出现整块缩进。
		pickerView = lipgloss.NewStyle().
			Width(m.termWidth).
			Align(lipgloss.Left).
			Render(m.picker.View())
		pickerLines = lineCount(pickerView)
	}
	vpHeight := m.termHeight - headerLines - statusLines - bottomLines - pickerLines
	if vpHeight < viewMinViewport {
		vpHeight = viewMinViewport
	}
	m.updateViewportHeights(vpHeight)

	// 尾部空行会让最后一条消息与状态栏之间凭空多出两行空白，
	// 对话流内容本身已经带消息间距，渲染前先削掉尾部空行。
	// 内容不足一屏时把空白补在顶部，让消息底边贴住状态栏，
	// 而不是在状态栏上方留一条空白。
	lines := strings.Split(m.streamList.View(), "\n")
	for len(lines) > 0 && strings.TrimSpace(ansi.Strip(lines[len(lines)-1])) == "" {
		lines = lines[:len(lines)-1]
	}
	content := strings.Join(lines, "\n")
	if n := strings.Count(content, "\n") + 1; n < vpHeight {
		content = strings.Repeat("\n", vpHeight-n) + content
	}
	m.viewport.SetContent(content)

	if m.scrollToBottom {
		m.viewport.GotoBottom()
		m.scrollToBottom = false
	}

	// 主区是独立面板：左右各留一列内边距，避免文字贴住分隔竖线与窗口边缘。
	mainArea := lipgloss.NewStyle().
		Padding(0, 1).
		MaxWidth(m.leftWidth - 2).
		Render(m.viewport.View())

	sideArea := m.sidebar.View()

	layout := lipgloss.JoinHorizontal(lipgloss.Top, mainArea, sideArea)

	// 只拼非空块：空块会在 JoinVertical 里变成一条空行。
	blocks := make([]string, 0, 5)
	for _, b := range []string{headerStr, layout, statusView, pickerView, bottomArea} {
		if strings.TrimSpace(b) != "" {
			blocks = append(blocks, b)
		}
	}
	full := lipgloss.JoinVertical(lipgloss.Left, blocks...)

	// Dialog overlay: render full-screen centered if active (connect flow).
	if m.activeOverlay != overlayNone {
		var modal string
		switch m.activeOverlay {
		case overlayConnectProvider:
			modal = m.providerDlg.View()
		case overlayConnectAPIKey:
			modal = m.apiKeyDlg.View()
		case overlayConnectModel:
			modal = m.modelDlg.View()
		case overlayModelSelect:
			modal = m.modelSelectDlg.View()
		case overlayAgentSelect:
			modal = m.agentSelectDlg.View()
		}
		if modal != "" {
			full = lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, modal)
		}
	}

	full = fitToScreen(full, m.termWidth, m.termHeight)

	v := tea.NewView(full)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// newWrapViewport 建一个软换行视口：对话里的长句、长路径必须折行显示，
// 硬截断会让文字在侧栏边缘被切断，看起来像被挡住。
func newWrapViewport() viewport.Model {
	vp := viewport.New()
	vp.SoftWrap = true
	return vp
}
