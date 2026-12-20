# MindX｜纯 Go 的开源 Agent Harness

[English](README.en.md) | 简体中文

[![Release](https://img.shields.io/github/v/release/DotNetAge/mindx)](https://github.com/DotNetAge/mindx/releases)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26%2B-blue)](https://go.dev/)
[![Homebrew](https://img.shields.io/homebrew/v/dotnetage/mindx)](https://github.com/DotNetAge/homebrew-mindx)
[![Docker Pulls](https://img.shields.io/docker/pulls/dotnetage/mindx)](https://hub.docker.com/r/dotnetage/mindx)

**让一支有职能、有记忆、会进化的智能体团队，在你的机器上长期在岗。**

MindX 不是聊天工具，也不是只跑一次调用的 Agent 框架。它把调度、记忆、技能、工具、协作和值守做成一个常驻的 Harness：你给目标和验收标准，它组队、拆解、执行、汇报，并把这一轮的经验沉淀成下一次能直接用的技能。内核是单个 Go 可执行文件，自带 CLI、TUI 与 JSON-RPC；桌面工作台、移动端和第三方系统接同一套协议。

> 也可以把它理解成一个「智能体操作系统」：Daemon 是内核，Agent 是进程，Skill 是应用，智能体日历是调度器，CLI / 桌面端是外壳。

![MindX 桌面工作台](assets/images/screenshot-home.png)

## 5 分钟跑起来

```bash
docker pull dotnetage/mindx:latest
docker run -d --name mindx -p 1314:1314 -v ./workspaces:/home/mindx/workspaces dotnetage/mindx:latest
# 首次运行会引导配置模型与运行环境，详见「六、安装」与「七、第一次运行」
```

[官网](https://mindx.chat) · [桌面工作台](https://github.com/DotNetAge/mindx-work) · [自研之路](https://blog.csdn.net/MSCSharp/article/details/172612516) · [Releases](https://github.com/DotNetAge/mindx/releases)

---

## 一、MindX 在做什么

大多数 Agent 工具的用法是「问一句、答一句、关掉即忘」。MindX 面向的是另一类工作：

- 目标不是一句话，而是一件需要持续数天、数周甚至长期推进的事；
- 执行不是一个人，而是市场、运营、工程、财务等不同岗位的智能体协同；
- 过程不需要人盯着，到点自动推进，完成后主动汇报；
- 经验不能随会话消失，而要变成下一次可直接复用的技能。

因此 MindX 的内核需要同时回答：**谁来拆、谁来干、干到哪、下次怎么更好**。

---

## 二、它和普通 Agent 框架的区别

| 常见做法               | MindX                                       |
| ---------------------- | ------------------------------------------- |
| 单次问答，答完即止     | 目标驻留，完成并汇报后才收工                |
| 会话结束即遗忘         | 分级记忆，跨会话、跨任务保留上下文与经验    |
| 一个 Agent 包办所有事  | Agent 定职责，Skill 定方法，Team 定协作流程 |
| 人盯着一步步指挥       | 自编排、子代理协作、定时值守                |
| 流程写死，改动依赖开发 | 复盘产生新技能，工作流在运行中自然生长      |

MindX 不要求你学习一套新的编排语言。你只需要把目标说清楚，把验收标准定下来。

---

## 三、核心能力

### 办公与创作

写营销文案、做市场调查、整理股票分析、生成 PPT / Word / PDF，也可以剪辑视频，并在反复协作中学习你的剪辑习惯。能力由技能与插件提供，内核负责把这些能力组织成一条可执行的工作流。

### 编程与多项目并行

既能开发单个项目，也能同时管理多个项目、多个语言栈的软件生态。面对周期长、功能复杂的工程，它可以自主拆分模块、安排子代理并行推进，并在关键节点主动汇报，而不是等你逐步下指令。

### 持续学习与进化

每次任务结束后，MindX 会复盘：哪些做法有效、哪里踩了坑、下次如何改进。经验先进入记忆，被反复验证后再沉淀为技能；下一次遇到同类任务，直接复用并在复用中继续升华。这让它更像一支会成长的团队，而不是一套固定的工具。

### 即插即用的能力扩展

Agent、Skill、Team 与插件都可以独立安装、替换和共享：

- **Agent** 决定「谁来做」，承接一类职责；
- **Skill** 决定「怎么做」，是可复用的做事方法；
- **Team** 决定「如何协作」，描述岗位之间的关系；
- **Plugin** 为工作台补充新的功能入口与交互形态。

### 智能体自编排

一个智能体可以指挥一群不同职能、不同专业的其他智能体协同工作。你只需下达目标并约定完成标准，之后的会议、分工、排期、交接、检查与汇报由智能体团队自主完成。

### 组织化协作

在多人使用 MindX 的环境中，人负责构思、创意与判断，MindX 承担具体执行。各成员的智能体之间可以交换数据、分派任务、收集结果，让整个组织的工作保持一致。工作流不是由专家预先写死的，而是在真实协作中长出来的。

### 企业级共享与决策

企业可以建立自己的发布渠道，把内部专用的技能、插件与资源分享给成员，让个人经验快速复制为组织能力。MindX 的进化也不是凭感觉：它依据量化标准衡量每次决策的正确性，反过来帮助人提升判断质量。

### 长期值守

定时任务、周期任务与预约任务由智能体日历驱动。到点自动唤醒、继续推进、完成后汇报；需要时可以长期驻留，不依赖人守在电脑前。

### 作为 Go 库使用

MindX 的三层核心都是可独立引入的 Go 库（MIT），不引入整个 MindX 也能用：

| 库 | 作用 | 引入 |
| --- | --- | --- |
| `gochat` | 与各家大模型的通信层，统一消息请求 | `github.com/DotNetAge/gochat` |
| `goagent` | 最小可用的 Harness 库：多轮思考循环 + 工具执行 | `github.com/DotNetAge/goagent` |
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

1. **目标下达**：你说清要做成什么，以及怎样算完成。
2. **组队研讨**：统筹 Agent 识别任务维度，召集相关岗位的专家 Agent 协同研讨。
3. **方案确认**：只把结论、关键取舍与风险交给你确认，细节不打扰你。
4. **授权执行**：项目经理 Agent 接手，拆解子任务、匹配专家、划分边界。
5. **日历推进**：通过智能体日历排期，到点唤醒，子代理并行协作。
6. **汇总汇报**：定期汇总进度、风险与结果，整理成可直接阅读的简报。
7. **复盘沉淀**：经验写入记忆，方法升成技能，下一轮同类任务直接复用。

人负责定目标与验收，Agent 负责拆解、执行与复盘。这是 MindX 与「会写文件的工具」最本质的区别。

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

## 九、适用场景

- **企业数字员工**：长期自动化值守、业务复盘与经验沉淀。
- **私有化离线平台**：内网、涉密或无外网环境中的稳定部署。
- **多智能体协作**：研发、运维、办公与业务全链路的智能协同。
- **长期项目推进**：需要持续数周甚至更久、且不需要人盯着的任务。

---

## 开源协议

MindX 基于 MIT 协议开源，支持免费商用、二次开发与企业私有化部署。欢迎社区共建与企业合作。

---

**MindX｜让 AI 负责事务执行，让人专注价值判断。**
