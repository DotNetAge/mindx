# MindX | A Pure-Go, Open-Source Agent Harness

English | [简体中文](README.md)

[![Release](https://img.shields.io/github/v/release/DotNetAge/mindx)](https://github.com/DotNetAge/mindx/releases)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26%2B-blue)](https://go.dev/)
[![Homebrew](https://img.shields.io/homebrew/v/dotnetage/mindx)](https://github.com/DotNetAge/homebrew-mindx)
[![Docker Pulls](https://img.shields.io/docker/pulls/dotnetage/mindx)](https://hub.docker.com/r/dotnetage/mindx)

**A team of agents with roles, memory, and the ability to evolve — on your machine, on duty for the long haul.**

MindX is not a chat tool, nor an agent framework that handles a single call. It turns scheduling, memory, skills, tools, collaboration, and unattended operation into an always-on Harness: you give the goal and acceptance criteria; it forms the team, decomposes the work, executes, reports, and distills the experience into a skill the next run can reuse. The kernel ships as a single Go executable with a CLI, TUI, and JSON-RPC; the desktop workbench, mobile client, and third-party systems connect through the same protocol.

> You can also think of it as an "agent operating system": the daemon is the kernel, agents are processes, skills are apps, the agent calendar is the scheduler, and the CLI / desktop app are the shell.

![MindX desktop workbench](assets/images/screenshot-home.png)

## Quick Start in 5 Minutes

```bash
docker pull dotnetage/mindx:latest
docker run -d --name mindx -p 1314:1314 -v ./workspaces:/home/mindx/workspaces dotnetage/mindx:latest
# The first run walks you through model and runtime setup. See sections 6 and 7.
```

[Website](https://mindx.chat) · [Desktop Workbench](https://github.com/DotNetAge/mindx-work) · [Why We Built Our Own Harness (zh)](https://blog.csdn.net/MSCSharp/article/details/172612516) · [Releases](https://github.com/DotNetAge/mindx/releases)

---

## 1. What MindX Is For

Most agent tools work in an ask-answer-forget loop. MindX is built for a different kind of work:

- The goal is not a single sentence, but something that lasts for days, weeks, or longer;
- The work is not done by one generalist, but by agents in marketing, operations, engineering, finance, and other roles;
- Progress does not need someone watching; it advances on schedule and reports when done;
- Experience does not vanish with the session; it becomes a skill that can be reused next time.

To support that, the kernel has to answer four questions: **who breaks it down, who does the work, how far along it is, and how to do better next time.**

---

## 2. How It Differs from a Typical Agent Framework

| Common approach | MindX |
| --- | --- |
| One-off Q&A, ends when the answer is given | The goal persists; work is done only when it is completed and reported |
| Memory is lost when the session ends | Tiered memory preserves context and experience across sessions and tasks |
| One agent does everything | Agents define responsibilities, Skills define methods, Teams define collaboration |
| A human directs every step | Self-orchestration, sub-agent collaboration, scheduled operation |
| Workflows are hard-coded and changes require developers | Retrospectives produce new skills; workflows grow naturally at runtime |

MindX does not ask you to learn a new orchestration language. You only need to state the goal clearly and define the acceptance criteria.

---

## 3. Core Capabilities

### Office and Creation

Write marketing copy, run market research, organize stock analysis, generate PPT / Word / PDF, and edit videos while learning your editing habits through repeated collaboration. Capabilities come from skills and plugins; the kernel organizes them into an executable workflow.

### Programming and Parallel Projects

It can build a single project or manage an entire software ecosystem across multiple projects and language stacks. For long-running, complex engineering work, it splits modules, runs sub-agents in parallel, and reports at key milestones instead of waiting for step-by-step instructions.

### Continuous Learning and Evolution

After each task, MindX reviews what worked, where it went wrong, and how to improve. Experience enters memory first; once repeatedly validated, it becomes a skill. The next similar task reuses that skill and refines it further. It behaves more like a team that grows than a fixed tool.

### Plug-and-Play Capability

Agents, Skills, Teams, and plugins can be installed, replaced, and shared independently:

- **Agent** decides *who* does the work and owns a class of responsibilities;
- **Skill** decides *how* the work is done and is a reusable method;
- **Team** decides *how to collaborate* and describes relationships between roles;
- **Plugin** adds new entry points and interaction forms to the workbench.

### Agent Self-Orchestration

One agent can direct a group of agents with different functions and specialties. You only set the goal and completion criteria; meetings, division of labor, scheduling, handoffs, reviews, and reporting are handled by the agent team.

### Organizational Collaboration

When many people use MindX, humans focus on ideas, creativity, and judgment while MindX handles execution. Agents across the organization can exchange data, assign tasks, and collect results so the whole organization stays aligned. Workflows are not hard-coded by experts; they emerge from real collaboration.

### Enterprise Sharing and Decisions

Enterprises can run their own distribution channel to share internal skills, plugins, and resources, turning individual experience into organizational capability. MindX evolution is not guesswork: it uses quantitative standards to evaluate the quality of each decision, which in turn helps people improve their own judgment.

### Long-Running Operation

Scheduled, recurring, and reserved tasks are driven by the agent calendar. It wakes up on time, continues the work, and reports when done. When needed, it can stay resident for the long term without anyone watching the computer.

### Using MindX as Go Libraries

The three core layers are independent Go libraries (MIT). You can adopt any of them without pulling in all of MindX:

| Library | What it does | Import |
| --- | --- | --- |
| `gochat` | LLM communication layer with unified message requests | `github.com/DotNetAge/gochat` |
| `goagent` | Minimal Harness library: multi-turn reasoning loop + tool execution | `github.com/DotNetAge/goagent` |
| `goharness` | Full Harness base: context management, multi-agent, progressive disclosure, usage stats, security | `github.com/DotNetAge/goharness` |

---

## 4. Kernel Architecture

![MindX kernel architecture](assets/images/arch-core-zh.png)

- **Access gateway**: provides a unified WebSocket JSON-RPC interface. Local connections use a one-time handshake token; external devices use individually revocable device tokens.
- **Agent Harness scheduling kernel**: handles task decomposition, reflective reasoning, sub-agent delegation, team orchestration, and persistent task management. It is the core of MindX's always-on operation.
- **Agent / Skill / Team**: describe responsibilities, methods, and collaboration processes respectively; at runtime the scheduling kernel assembles them around the goal.
- **GoChat model gateway**: provides a unified adapter for multiple model providers, usage statistics, and cost accounting. Models can be switched at any time.
- **Tiered memory and storage**: conversations, tasks, and global memory are stored in layers, with built-in KV and file storage to avoid context explosion and information decay.
- **Agent calendar**: handles scheduled, recurring, and reserved tasks; it is the entry point for unattended operation.
- **Fully in-house foundation**: the scheduling framework GoHarness, model layer GoChat, and real-time communication gateway GoRT are all built in-house, with no dependency on external agent orchestration frameworks.

> After compilation, the kernel is a single Go executable. Python or Node.js runtimes required by skills are checked and prepared on demand by `mindx doctor`.

---

## 5. From Goal to Evolution: A Complete Loop

![Agent self-orchestration loop](assets/images/agent-orchestration-zh.svg)

1. **Goal setting**: you state what needs to be produced and what counts as done.
2. **Team discussion**: the coordinating agent identifies the dimensions of the task and brings in specialist agents from relevant roles.
3. **Plan confirmation**: only conclusions, key trade-offs, and risks are brought to you; details do not interrupt you.
4. **Authorized execution**: a project manager agent takes over, decomposes subtasks, matches specialists, and defines boundaries.
5. **Calendar-driven progress**: the agent calendar schedules the work, wakes agents on time, and runs sub-agents in parallel.
6. **Summary and reporting**: progress, risks, and results are summarized periodically into a brief you can read directly.
7. **Retrospective and distillation**: experience is written to memory, methods are promoted to skills, and the next similar task reuses them directly.

People set goals and accept results; agents decompose, execute, and review. That is the fundamental difference between MindX and a tool that merely writes files.

---

## 6. Installation

MindX is distributed through several channels on major operating systems. Pick the one that fits you.

### Docker

```bash
# Pull the image
docker pull dotnetage/mindx:latest

# Start the service
docker run -d --name mindx \
  -p 1314:1314 \
  -v ./workspaces:/home/mindx/workspaces \
  dotnetage/mindx:latest

# 1314 is the WebSocket real-time communication port; ./workspaces persists workspace data

# View logs
docker logs -f mindx

# Use the CLI inside the container
docker exec -it mindx mindx skill list
docker exec -it mindx mindx agent list
```

The image is based on debian:bookworm-slim and supports linux/amd64 and linux/arm64.

### macOS

```bash
# Install via Homebrew
brew install DotNetAge/homebrew-mindx/mindx

# Start the background service
mindx start

# Or enter the TUI directly
mindx
```

Homebrew registers a launchd service. After that, use `mindx start/stop/restart` to manage the system service.

### Linux

**Snap (recommended for Ubuntu / Debian)**

```bash
sudo snap install mindx
sudo snap start mindx
mindx
```

**Flatpak (recommended for desktop environments)**

```bash
flatpak install flathub com.dotnetage.mindx
flatpak run com.dotnetage.mindx
```

**APT (Debian / Ubuntu)**

```bash
echo "deb [trusted=yes] https://dotnetage.github.io/mindx/apt stable main" | sudo tee /etc/apt/sources.list.d/mindx.list
sudo apt update
sudo apt install mindx

# Start the service
sudo systemctl start mindx-daemon
```

**YUM / DNF (Fedora / RHEL)**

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

**Manual .deb / .rpm installation**

```bash
# Debian / Ubuntu
sudo dpkg -i mindx_*.deb

# Fedora / RHEL
sudo rpm -ivh mindx_*.rpm

sudo systemctl start mindx-daemon
```

**AppImage (portable)**

```bash
chmod +x Mindx-*.AppImage
./Mindx-*.AppImage
```

### Prebuilt Binaries

Download the archive for your platform and architecture from [GitHub Releases](https://github.com/DotNetAge/mindx/releases):

| Platform | Architecture | File |
| --- | --- | --- |
| Linux | amd64 / arm64 | `mindx-{version}-linux-{arch}.tar.gz` |
| macOS (Intel) | amd64 | `mindx-{version}-darwin-amd64.tar.gz` |
| macOS (Apple Silicon) | arm64 | `mindx-{version}-darwin-arm64.tar.gz` |

```bash
# Example: macOS Apple Silicon
tar xzf mindx-*-darwin-arm64.tar.gz
sudo mv mindx /usr/local/bin/
mindx start
```

### Build from Source

```bash
git clone https://github.com/DotNetAge/mindx.git
cd mindx

# Build to bin/mindx
make build

# Install to ~/.mindx/bin and register the background service
make install
```

### Windows

The MindX kernel does not provide a native Windows build. Windows users should use the MindX desktop app, which runs the same Linux kernel through WSL, with the same capabilities and upgrade path.

---

## 7. First Run

```bash
# Enter the TUI. The first run guides you through model and runtime setup.
mindx

# Check the version, background service, models, and runtime status.
mindx status

# Prepare or repair the runtime.
mindx doctor
mindx doctor --fix
```

If you prefer a graphical interface, connect the MindX desktop workbench to the same agent host. Desktop and CLI share the same agents, skills, memory, and tasks.

---

## 8. Common Commands

| What you want to do | Command |
| --- | --- |
| Enter the chat interface | `mindx` |
| Check system status | `mindx status` |
| Start / stop / restart the background service | `mindx start` / `mindx stop` / `mindx restart` |
| Check and repair the runtime | `mindx doctor` / `mindx doctor --fix` |
| List installed skills | `mindx skill list` |
| Install a local skill | `mindx skill add <directory-or-package>` |
| Validate a skill | `mindx skill validate <skill-name>` |
| Hot-reload skills | `mindx reload skills` |
| List agents | `mindx agent list` |
| Show details for an agent | `mindx agent get <name>` |
| List models | `mindx model list` |
| Add a model | `mindx model add` |
| Switch the model for the current session | `mindx model switch --name <model>` |
| Search community resources | `mindx market search <keyword>` |
| Install from the community | `mindx market install skill <name>` |

The community provides skills, agents, teams, and plugins. Enterprises can also use their own distribution channel to share these resources.

---

## 9. Use Cases

- **Enterprise digital workforce**: long-running automation, business retrospectives, and knowledge capture.
- **Private or offline platforms**: stable deployment in intranets, classified environments, or air-gapped networks.
- **Multi-agent collaboration**: coordinated work across R&D, operations, office, and business processes.
- **Long-running projects**: work that spans weeks or longer and does not need constant supervision.

---

## License

MindX is open source under the MIT license, supporting free commercial use, secondary development, and private enterprise deployment. Community contributions and enterprise partnerships are welcome.

---

**MindX | Let AI handle execution; let people focus on judgment.**
