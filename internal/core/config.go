package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/DotNetAge/mindx/internal/i18n"
	"github.com/DotNetAge/mindx/pkg/rules"
)

type DaemonConfig struct {
	Enabled       bool   `json:"enabled"`
	Port          int    `json:"port,omitempty"`
	Path          string `json:"path,omitempty"`
	AutoStart     bool   `json:"autostart,omitempty"`
	Installed     bool   `json:"installed,omitempty"`
	InstallMethod string `json:"install_method,omitempty"` // "launchd" | "systemd" | "snapctl" | "dbus"
}

type PythonConfig struct {
	Detected bool   `json:"detected"`
	Version  string `json:"version,omitempty"`
	VenvPath string `json:"venv_path,omitempty"`
}

type MindxConfig struct {
	mu              sync.Mutex
	Version         int          `json:"version"`
	AppVersion      string       `json:"-"` // runtime app version, not persisted
	Initialized     bool         `json:"initialized"`
	LastAgent       string       `json:"last_agent,omitempty"`
	LastSessionID   string       `json:"last_session_id,omitempty"`
	LastModel       string       `json:"last_model,omitempty"`
	DefaultModel    string       `json:"default_model,omitempty"`
	DefaultProvider string       `json:"default_provider,omitempty"`
	Daemon          DaemonConfig `json:"daemon"`
	Python          PythonConfig `json:"python"`

	// PermissionRules stores user-defined allow/deny/ask rules.
	PermissionRules *rules.PermissionRules `json:"permission_rules,omitempty"`

	// Language is the UI language (e.g. "zh", "en"). Defaults to system locale.
	Language string `json:"language,omitempty"`

	// InstalledVersion records the version that was last installed/updated.
	// Used by the auto-updater to track which version is on disk.
	InstalledVersion string `json:"installed_version,omitempty"`

	// RuntimeSyncedVersion records the version at which runtime assets
	// (schemas, web, agents, skills) were last synchronized to disk.
	RuntimeSyncedVersion string `json:"runtime_synced_version,omitempty"`

	// AutoIndexing records whether the filewatch auto-indexing was enabled
	// by the user. Persisted so that daemon restart restores the running state.
	AutoIndexing bool `json:"auto_indexing,omitempty"`

	// KBAddr 是知识库（mrag/mindstore）服务地址，如 http://localhost:1318。
	// 为空表示未配置知识库，daemon 不装配知识库相关工具（LSPro/ReadPro/QuickSearch）。
	KBAddr string `json:"kb_addr,omitempty"`

	// ChannelURL 是 AgentHub 中继服务的 WebSocket 地址（如 ws://127.0.0.1:8080/ws）。
	// 为空表示未启用手机连接，daemon 不与中继建立连接。
	ChannelURL string `json:"channel_url,omitempty"`

	// RelayHubURL 是账号中继（云端 AgentHub）上行注册地址（wss://<market-host>/hub/ws）。
	// 为空时由 market base 推导；未登录不上行注册。
	RelayHubURL string `json:"relay_hub_url,omitempty"`

	// EnableMDNS 控制是否在局域网注册 mDNS 服务广播（_mindx._tcp），供同网段
	// 设备零配置发现本机 daemon。默认关闭：跨网段/异地连接走云端 Hub 中继，
	// 不依赖组播；仅当需要同网段直连发现（含非默认端口）时显式开启。
	EnableMDNS bool `json:"enable_mdns,omitempty"`

	// MarketAPIBase 是源目录引导基址：可用源清单恒从此处拉取（/api/v1/sources），
	// 换源不改变此字段；空 = 官方 DefaultMarketBase。由部署/配置文件给定，不作为
	// 用户手填项。
	MarketAPIBase string `json:"market_api_base,omitempty"`

	// MarketActiveBase 是当前生效源的服务根地址（源语义：一个源 = 一个独立部署的
	// 服务根，换源即换此地址；空 = 跟随 MarketAPIBase 引导基址）。由换源动作
	// （SetMarketSource 解析源 id）写入维护。
	MarketActiveBase string `json:"market_active_base,omitempty"`

	// MarketSourceID 是选中的市场源 id（"default" 或空 = 目录声明的默认源；商户源为
	// 源目录 /api/v1/sources 下发的数字 id 字符串）。
	MarketSourceID string `json:"market_source_id,omitempty"`

	// AgentSkillChecksums stores SHA256 checksums of deployed agent and skill
	// files, keyed by relative path from workspaceDir. Used by SyncRuntimeAssets
	// to detect user modifications — if a file's on-disk hash differs from the
	// stored checksum, the file is considered user-modified and will not be
	// overwritten on update.
	AgentSkillChecksums map[string]string `json:"agent_skill_checksums,omitempty"`

	filePath string `json:"-"`
}

func DefaultMindxConfig(workspaceDir string) *MindxConfig {
	return &MindxConfig{
		Version:  1,
		filePath: filepath.Join(workspaceDir, "mindx.json"),
	}
}

func LoadMindxConfig(workspaceDir string) (*MindxConfig, error) {
	filePath := filepath.Join(workspaceDir, "mindx.json")

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultMindxConfig(workspaceDir), nil
		}
		return nil, fmt.Errorf(i18n.T("config.error.read.failed"), err)
	}

	cfg := &MindxConfig{filePath: filePath}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf(i18n.T("config.error.parse.failed"), err)
	}

	return cfg, nil
}

// Path 返回配置文件的落点（只读，供诊断与测试定位）。
func (c *MindxConfig) Path() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.filePath
}

func (c *MindxConfig) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.filePath == "" {
		return errors.New(i18n.T("config.error.path.unset"))
	}

	dir := filepath.Dir(c.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf(i18n.T("config.error.mkdir.failed"), err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf(i18n.T("config.error.serialize.failed"), err)
	}

	// 原子写入：先写临时文件再 rename，避免进程崩溃导致配置文件损坏
	tmpPath := c.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("write temp config: %w", err)
	}
	return os.Rename(tmpPath, c.filePath)
}

func (c *MindxConfig) MarkInitialized() error {
	c.Initialized = true
	return c.Save()
}
