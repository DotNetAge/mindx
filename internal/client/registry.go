package client

import (
	"fmt"
	"os"
	"strings"

	appcore "github.com/DotNetAge/mindx/internal/core"
	"github.com/DotNetAge/mindx/internal/i18n"
)

// oneLine 把多行/超长描述压成一行并按 rune 截断，供列表类命令输出。
func oneLine(s string, limit int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return s
}

type CommandResult struct {
	Message string
	Success bool
}

type CommandDef struct {
	Name          string
	Description   string
	Run           func(args []string) CommandResult
	HasSuggestion bool
}

type SlashCommandRegistry struct {
	commands map[string]*CommandDef
}

func NewSlashCommandRegistry() *SlashCommandRegistry {
	return &SlashCommandRegistry{
		commands: make(map[string]*CommandDef),
	}
}

func (r *SlashCommandRegistry) Register(cmd CommandDef) {
	r.commands[cmd.Name] = &cmd
}

func (r *SlashCommandRegistry) Get(name string) *CommandDef {
	return r.commands[name]
}

func (r *SlashCommandRegistry) List() []CommandDef {
	list := make([]CommandDef, 0, len(r.commands))
	for _, cmd := range r.commands {
		list = append(list, *cmd)
	}
	return list
}

type CommandDeps struct {
	App       *appcore.App
	OnClear   func()
	OnExit    func()
	OnDoctor  func()
	OnConnect func()
	// OnAgentSwitch 由 client 层注入：切换当前会话 Agent 并刷新状态栏。
	OnAgentSwitch func(name string)
}

func BuiltinCommands(deps CommandDeps) *SlashCommandRegistry {
	r := NewSlashCommandRegistry()

	r.Register(CommandDef{
		Name:        "help",
		Description: "显示帮助信息",
		Run: func(args []string) CommandResult {
			var msg string
			for _, cmd := range r.List() {
				msg += fmt.Sprintf("/%-12s %s\n", cmd.Name, cmd.Description)
			}
			return CommandResult{Message: msg, Success: true}
		},
	})

	r.Register(CommandDef{
		Name:        "clear",
		Description: "清屏",
		Run: func(args []string) CommandResult {
			if deps.OnClear != nil {
				deps.OnClear()
			}
			return CommandResult{Message: "", Success: true}
		},
	})

	r.Register(CommandDef{
		Name:        "exit",
		Description: "退出程序",
		Run: func(args []string) CommandResult {
			if deps.OnExit != nil {
				deps.OnExit()
			}
			return CommandResult{Message: "退出中...", Success: true}
		},
	})

	r.Register(CommandDef{
		Name:        "doctor",
		Description: "系统诊断与安装向导",
		Run: func(args []string) CommandResult {
			if deps.OnDoctor != nil {
				deps.OnDoctor()
			}
			return CommandResult{Message: "正在启动安装向导...", Success: true}
		},
	})

	r.Register(CommandDef{
		Name:          "model",
		Description:   "切换 Agent 模型",
		HasSuggestion: true,
		Run: func(args []string) CommandResult {
			if deps.App == nil {
				return CommandResult{Message: "❌ 系统未初始化", Success: false}
			}
			if len(args) == 0 {
				var listMsg string
				models := deps.App.Models().List()
				for _, m := range models {
					listMsg += fmt.Sprintf("  %s\n", m.Name)
				}
				return CommandResult{
					Message: fmt.Sprintf("用法: /model <model_name>\n\n可用模型:\n%s", listMsg),
					Success: false,
				}
			}
			modelName := args[0]
			model := deps.App.Models().Get(modelName)
			if model == nil || !model.Enabled {
				return CommandResult{Message: fmt.Sprintf("❌ 模型 %q 不可用", modelName), Success: false}
			}
			return CommandResult{
				Message: fmt.Sprintf("✅ 已切换模型为: %s", modelName),
				Success: true,
			}
		},
	})

	r.Register(CommandDef{
		Name:          "chat",
		Description:   "管理会话 (new/clear/<session_id>)",
		HasSuggestion: true,
		Run: func(args []string) CommandResult {
			if deps.App == nil {
				return CommandResult{Message: "❌ 系统未初始化", Success: false}
			}
			if len(args) == 0 {
				return CommandResult{
					Message: "用法: /chat <session_id | new | clear>",
					Success: false,
				}
			}
			arg := args[0]
			switch arg {
			case "new":
				agentName := deps.App.CurrentAgentName()
				cwd, err := os.Getwd()
				if err != nil {
					return CommandResult{Message: fmt.Sprintf("❌ 无法获取当前工作目录: %v", err), Success: false}
				}
				newSession, err := deps.App.CreateSession(agentName, cwd)
				if err != nil {
					return CommandResult{Message: fmt.Sprintf("❌ 创建会话失败: %v", err), Success: false}
				}
				cfg := deps.App.Config()
				if cfg != nil {
					cfg.LastSessionID = newSession.SessionID
					cfg.LastAgent = agentName
					_ = cfg.Save()
				}
				return CommandResult{
					Message: fmt.Sprintf("✅ 已创建新会话: %s", newSession.SessionID),
					Success: true,
				}
			case "clear":
				newSession, err := deps.App.ClearCurrentSession()
				if err != nil {
					return CommandResult{Message: fmt.Sprintf("❌ 清除会话失败: %v", err), Success: false}
				}
				cfg := deps.App.Config()
				if cfg != nil {
					cfg.LastSessionID = newSession.SessionID
					_ = cfg.Save()
				}
				return CommandResult{
					Message: fmt.Sprintf("✅ 已清除旧会话，新会话: %s", newSession.SessionID),
					Success: true,
				}
			default:
				sessionMeta, err := deps.App.SwitchSession(arg)
				if err != nil {
					return CommandResult{Message: fmt.Sprintf("❌ 切换会话失败: %v", err), Success: false}
				}
				return CommandResult{
					Message: fmt.Sprintf("✅ 已切换到会话: %s", sessionMeta.SessionID),
					Success: true,
				}
			}
		},
	})

	// 列表类命令只负责在命令表里占位并给出说明：真正的列表由客户端
	// 以贴在输入框上方的内联列表呈现，不把清单打进对话区。
	r.Register(CommandDef{
		Name:        "agents",
		Description: "选择 Agent",
		Run: func(args []string) CommandResult {
			return CommandResult{Success: true}
		},
	})

	r.Register(CommandDef{
		Name:        "models",
		Description: "选择模型",
		Run: func(args []string) CommandResult {
			return CommandResult{Success: true}
		},
	})

	r.Register(CommandDef{
		Name:        "skills",
		Description: "浏览当前 Agent 的技能",
		Run: func(args []string) CommandResult {
			return CommandResult{Success: true}
		},
	})

	r.Register(CommandDef{
		Name:        "about",
		Description: "显示版本与运行环境",
		Run: func(args []string) CommandResult {
			var b strings.Builder
			fmt.Fprintf(&b, "MindX CLI %s\n", appcore.Version)
			if deps.App != nil {
				if cfg := deps.App.Config(); cfg != nil {
					fmt.Fprintf(&b, "提供商: %s\n模型: %s\nAgent: %s\n会话: %s\n",
						cfg.DefaultProvider, cfg.LastModel, cfg.LastAgent, cfg.LastSessionID)
				}
			}
			if cwd, err := os.Getwd(); err == nil {
				fmt.Fprintf(&b, "工作目录: %s", cwd)
			}
			return CommandResult{Message: b.String(), Success: true}
		},
	})

	r.Register(CommandDef{
		Name:        "agent",
		Description: "切换 Agent",
		Run: func(args []string) CommandResult {
			if deps.App == nil {
				return CommandResult{Message: "❌ 系统未初始化", Success: false}
			}
			if len(args) == 0 {
				// 无参数：由 handleSlashCommand 的 agent 分支打开浮层选择器。
				return CommandResult{Success: true}
			}
			name := args[0]
			cfg := deps.App.Agents().Get(name)
			if cfg == nil {
				return CommandResult{Message: fmt.Sprintf("❌ Agent %q 不存在", name), Success: false}
			}
			// 雇佣校验：未雇佣 Agent 不允许切入会话
			if !appcore.AgentIsHired(cfg) {
				return CommandResult{
					Message: fmt.Sprintf("❌ Agent %q 尚未雇佣，可执行 `mindx agent hire %s` 启用", name, name),
					Success: false,
				}
			}
			if deps.OnAgentSwitch != nil {
				deps.OnAgentSwitch(name)
			}
			return CommandResult{
				Message: fmt.Sprintf(i18n.T("client.notify.agent.switched"), name),
				Success: true,
			}
		},
	})

	r.Register(CommandDef{
		Name:        "connect",
		Description: "连接提供商（选择提供商 → 输入 API Key → 选择模型）",
		Run: func(args []string) CommandResult {
			if deps.OnConnect != nil {
				deps.OnConnect()
			}
			return CommandResult{Message: "", Success: true}
		},
	})

	return r
}
