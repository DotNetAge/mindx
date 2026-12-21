# MindX｜纯 Go 的开源 Agent Harness

[English](README.en.md) | 简体中文

[![Release](https://img.shields.io/github/v/release/DotNetAge/mindx)](https://github.com/DotNetAge/mindx/releases)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26%2B-blue)](https://go.dev/)
[![Homebrew](https://img.shields.io/homebrew/v/dotnetage/mindx)](https://github.com/DotNetAge/homebrew-mindx)
[![Docker Pulls](https://img.shields.io/docker/pulls/dotnetage/mindx)](https://hub.docker.com/r/dotnetage/mindx)

**让一支有职能、有记忆、会进化的智能体团队，在你的机器上长期在岗。**

MindX 是一个纯 Go 编写的 Agent Harness，开箱即用。面向长时、复杂、跨领域的任务，它会自动组队承接：统筹 Agent 拆解任务、召集专家 Agent、持续推动、完成汇报；每轮任务结束后，经验沉淀为下一轮可直接复用的技能。自带 CLI、TUI 与 JSON-RPC，桌面工作台、移动端和第三方系统连的是同一套协议、同一个内核。

> 也可以把它理解成一个「智能体操作系统」：Daemon 是内核，Agent 是进程，Skill 是应用，智能体日历是调度器，CLI / 桌面端是外壳。

![MindX 桌面工作台](assets/images/screenshot-home.png)

## 5 分钟跑起来

```bash
# macOS / Linux（Homebrew）
brew install DotNetAge/homebrew-mindx/mindx && mindx

# 或 Docker
docker run -d --name mindx -p 1314:1314 \
  -v ./workspaces:/home/mindx/workspaces dotnetage/mindx:latest

# 或从 Releases 下载预编译二进制，解压即用
```

首次运行会引导配置模型与运行环境，完整安装方式见「六、安装」。

[官网](https://mindx.chat) · [桌面工作台](https://github.com/DotNetAge/mindx-work) · [自研之路](https://blog.csdn.net/MSCSharp/article/details/172612516) · [Releases](https://github.com/DotNetAge/mindx/releases)

---

## 一、MindX 擅长做什么

长时、复杂、跨领域的任务——这类任务单次调用做不完，一个 Agent 也做不好，MindX 会为它们自动组队：

- **工程开发**：项目开发、多项目多语言栈并行维护、大型代码库改造——自主拆分模块、子代理并行推进、关键节点主动汇报；
- **业务运营**：市场调查、竞品分析、营销方案与文案、股票分析、财务整理，交付可直接评审的成果；
- **内容创作**：PPT / Word / PDF 制作、视频剪辑，并在反复协作中沉淀使用习惯；
- **日常值守**：数据日报、周期复盘、节点提醒，定时、周期与预约任务到点自动执行、完成自动汇报。

---

## 二、MindX 的特色

- **目标驻留**：接到目标持续推进，完成并汇报后才收工；
- **自动组队**：长时、复杂、跨领域的任务由统筹 Agent 指挥市场、运营、工程、财务等专家 Agent，自主完成拆解、分工、排期、交接、检查与汇报；
- **自动进化**：每次任务结束自动复盘，经验经反复验证升级为技能，下次同类任务直接复用；决策正确性用量化标准衡量；
- **分级记忆**：会话、任务、全局记忆分层保存，跨会话保留上下文，也保留从用户学到的关键任务路径与执行习惯；
- **智能体日历**：定时、周期、预约任务到点自动唤醒，可长期无人值守；
- **能力生态**：Agent / Skill / Team / Plugin 独立安装、替换、共享，企业可建自己的发布渠道；无需学习任何编排语言，不写一行工作流配置；
- **单二进制部署**：整个内核编译为一个可执行文件，无运行时依赖，一条命令装上就跑；
- **多端同协议**：CLI、TUI、JSON-RPC 共用一套协议，桌面工作台、移动端、第三方系统接同一个内核；
- **多模型网关**：统一适配各家大模型，用量统计与成本核算，随时切换；
- **全自研、可私有化**：调度框架、模型层、通信网关均为自研，不依赖外部编排框架；单个二进制即可在内网、无外网环境稳定部署；
- **开源可嵌入**：MIT 协议，三层核心（gochat / goagent / goharness）可独立引入自己的项目。

---

## 三、三层核心：可直接嵌入你自己的项目

MindX 内核由三层自研底座组成。每一层都是独立的 MIT 协议 Go 库，不引入整个 MindX 也能直接使用：

| 库          | 作用                                                               | 引入                             |
| ----------- | ------------------------------------------------------------------ | -------------------------------- |
| `gochat`    | 与各家大模型的通信层，统一消息请求                                 | `github.com/DotNetAge/gochat`    |
| `goagent`   | 最小可用的 Harness 库：多轮思考循环 + 工具执行                     | `github.com/DotNetAge/goagent`   |
| `goharness` | Harness 完整底座：上下文管理、多 Agent、渐进式披露、用量统计、安全 | `github.com/DotNetAge/goharness` |

---

## 四、内核架构

![MindX 内核架构](assets/images/arch-core-zh.png)

- **接入网关**：以 WebSocket JSON-RPC 对外提供统一接口。本机连接使用一次性握手令牌，外接设备使用可单独撤销的设备令牌。
- **Agent Harness 调度内核**：负责任务拆解、自省推理、子代理委派、团队编排与持久化任务管理，是 MindX 常驻运行的核心。
- **Agent / Skill / Team**：分别描述职责、方法与协作流程，运行时由调度内核按目标装配。
- **GoChat 模型网关**：统一适配多家模型供应商，提供用量统计与成本核算，模型可以随时切换。
- **分级记忆与存储**：会话、任务与全局记忆分层保存，配合内置 KV 与文件存储，避免上下文爆炸与信息衰减。
- **智能体日历**：负责定时、周期与预约任务，是无人值守能力的入口。
- **全自研底座**：调度框架 GoHarness、模型调用层 GoChat、实时通信网关 GoRT 均为自研，不依赖外部 Agent 编排框架。

> 内核编译后是一个 Go 可执行文件。技能执行需要的 Python 或 Node.js 运行时，由 `mindx doctor` 按需检查与准备。

---

## 五、从目标到进化：一次完整闭环

![智能体自编排闭环](assets/images/agent-orchestration-zh.svg)

1. **目标下达**：明确要做成什么，以及怎样算完成。
2. **组队研讨**：统筹 Agent 识别任务维度，召集相关岗位的专家 Agent 协同研讨。
3. **方案确认**：结论、关键取舍与风险提交人工确认，细节自动处理。
4. **授权执行**：项目经理 Agent 接手，拆解子任务、匹配专家、划分边界。
5. **日历推进**：通过智能体日历排期，到点唤醒，子代理并行协作。
6. **汇总汇报**：定期汇总进度、风险与结果，整理成可直接阅读的简报。
7. **复盘沉淀**：经验写入记忆，方法升成技能，下一轮同类任务直接复用。

从目标到技能，全流程自动闭环：交付的是可验收的结果，留下的是可复用的方法。

---

## 六、安装

MindX 提供多种分发渠道，覆盖主流操作系统。选择一种适合你的方式即可。

### Docker

```bash
# 拉取镜像
docker pull dotnetage/mindx:latest

# 启动服务
docker run -d --name mindx \
  -p 1314:1314 \
  -v ./workspaces:/home/mindx/workspaces \
  dotnetage/mindx:latest

# 1314 是 WebSocket 实时通信端口，./workspaces 用于持久化工作区

# 查看日志
docker logs -f mindx

# 在容器内使用 CLI
docker exec -it mindx mindx skill list
docker exec -it mindx mindx agent list
```

镜像基于 debian:bookworm-slim，支持 linux/amd64 与 linux/arm64。

### macOS

```bash
# 通过 Homebrew 安装
brew install DotNetAge/homebrew-mindx/mindx

# 启动后台服务
mindx start

# 或直接进入 TUI
mindx
```

Homebrew 会注册 launchd 服务，之后可用 `mindx start/stop/restart` 管理系统服务。

### Linux

**Snap（Ubuntu / Debian 推荐）**

```bash
sudo snap install mindx
sudo snap start mindx
mindx
```

**Flatpak（桌面环境推荐）**

```bash
flatpak install flathub com.dotnetage.mindx
flatpak run com.dotnetage.mindx
```

**APT（Debian / Ubuntu）**

```bash
echo "deb [trusted=yes] https://dotnetage.github.io/mindx/apt stable main" | sudo tee /etc/apt/sources.list.d/mindx.list
sudo apt update
sudo apt install mindx

# 启动服务
sudo systemctl start mindx-daemon
```

**YUM / DNF（Fedora / RHEL）**

```bash
sudo tee /etc/yum.repos.d/mindx.repo <<'EOF'
[mindx]
name=MindX
baseurl=https://dotnetage.github.io/mindx/rpm/$basearch
enabled=1
gpgcheck=0
EOF
sudo dnf install mindx
```

**手动安装 .deb / .rpm**

```bash
# Debian / Ubuntu
sudo dpkg -i mindx_*.deb

# Fedora / RHEL
sudo rpm -ivh mindx_*.rpm

sudo systemctl start mindx-daemon
```

**AppImage（便携式）**

```bash
chmod +x Mindx-*.AppImage
./Mindx-*.AppImage
```

### 预编译二进制

从 [GitHub Releases](https://github.com/DotNetAge/mindx/releases) 下载对应平台与架构的压缩包：

| 平台                  | 架构          | 文件                                  |
| --------------------- | ------------- | ------------------------------------- |
| Linux                 | amd64 / arm64 | `mindx-{version}-linux-{arch}.tar.gz` |
| macOS (Intel)         | amd64         | `mindx-{version}-darwin-amd64.tar.gz` |
| macOS (Apple Silicon) | arm64         | `mindx-{version}-darwin-arm64.tar.gz` |

```bash
# 以 macOS Apple Silicon 为例
tar xzf mindx-*-darwin-arm64.tar.gz
sudo mv mindx /usr/local/bin/
mindx start
```

### 源码编译

```bash
git clone https://github.com/DotNetAge/mindx.git
cd mindx

# 编译到 bin/mindx
make build

# 安装到 ~/.mindx/bin 并注册后台服务
make install
```

### Windows

MindX 内核不提供 Windows 原生版本。Windows 用户请使用 MindX 桌面端，由桌面端通过 WSL 运行同一套 Linux 内核，功能与升级链路一致。

---

## 七、第一次运行

```bash
# 进入 TUI。首次运行会引导你配置模型与运行环境
mindx

# 查看版本、后台服务、模型与运行环境状态
mindx status

# 准备或修复运行环境
mindx doctor
mindx doctor --fix
```

如果你更习惯图形界面，可以使用 MindX 桌面端连接同一台智能主机，桌面端与 CLI 共享同一份智能体、技能、记忆与任务。

---

## 八、常用命令

| 想做什么                   | 命令                                           |
| -------------------------- | ---------------------------------------------- |
| 进入对话界面               | `mindx`                                        |
| 查看系统状态               | `mindx status`                                 |
| 启动 / 停止 / 重启后台服务 | `mindx start` / `mindx stop` / `mindx restart` |
| 检查并修复运行环境         | `mindx doctor` / `mindx doctor --fix`          |
| 查看已安装技能             | `mindx skill list`                             |
| 安装本地技能               | `mindx skill add <目录或包路径>`               |
| 校验技能                   | `mindx skill validate <技能名>`                |
| 热加载技能                 | `mindx reload skills`                          |
| 查看 Agent                 | `mindx agent list`                             |
| 查看某个 Agent 详情        | `mindx agent get <名称>`                       |
| 查看模型                   | `mindx model list`                             |
| 添加模型                   | `mindx model add`                              |
| 切换当前会话模型           | `mindx model switch --name <模型>`             |
| 搜索社区资源               | `mindx market search <关键词>`                 |
| 从社区安装                 | `mindx market install skill <名称>`            |

社区里可以获取技能、Agent、Team 与插件；企业内部也可以使用自己的发布渠道共享这些资源。

---

## 九、参与共建

代码在仓库内，欢迎 Fork 与 PR：Issues 反馈问题，[mindx-work](https://github.com/DotNetAge/mindx-work) 贡献桌面端插件，技能 / Agent / Team 通过 MindX 社区共享。

---

## 开源协议

MindX 基于 MIT 协议开源，支持免费商用、二次开发与企业私有化部署。欢迎社区共建与企业合作。

---

**MindX｜探索人机共生的新时代：让 AI 负责事务执行，让人专注价值判断。**
