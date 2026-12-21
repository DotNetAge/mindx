# MindX | A Pure-Go, Open-Source Agent Harness

English | [简体中文](README.md)

[![Release](https://img.shields.io/github/v/release/DotNetAge/mindx)](https://github.com/DotNetAge/mindx/releases)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26%2B-blue)](https://go.dev/)
[![Homebrew](https://img.shields.io/homebrew/v/dotnetage/mindx)](https://github.com/DotNetAge/homebrew-mindx)
[![Docker Pulls](https://img.shields.io/docker/pulls/dotnetage/mindx)](https://hub.docker.com/r/dotnetage/mindx)

**A team of agents with roles, memory, and the ability to evolve — on your machine, on duty for the long haul.**

MindX is a pure-Go Agent Harness that works out of the box. For long-running, complex, cross-domain tasks, it assembles agent teams on its own: a coordinating agent decomposes the task, brings in specialist agents, keeps the work moving, and reports when it is done; after every run, experience is distilled into skills the next run can reuse directly. It ships with a CLI, a TUI, and JSON-RPC — the desktop workbench, mobile clients, and third-party systems all connect to the same kernel over the same protocol.

> You can also think of it as an "agent operating system": the daemon is the kernel, agents are processes, skills are apps, the agent calendar is the scheduler, and the CLI / desktop app are the shell.

![MindX desktop workbench](assets/images/screenshot-home.png)

## Quick Start in 5 Minutes

```bash
# macOS / Linux (Homebrew)
brew install DotNetAge/homebrew-mindx/mindx && mindx

# Or Docker
docker run -d --name mindx -p 1314:1314 \
  -v ./workspaces:/home/mindx/workspaces dotnetage/mindx:latest

# Or download a prebuilt binary from Releases — unpack and run
```

The first run walks you through model and runtime setup. Full installation options are in section 6.

[Website](https://mindx.chat) · [Desktop Workbench](https://github.com/DotNetAge/mindx-work) · [Why We Built Our Own Harness (zh)](https://blog.csdn.net/MSCSharp/article/details/172612516) · [Releases](https://github.com/DotNetAge/mindx/releases)

---

## 1. What MindX Is Good At

Long-running, complex, cross-domain work — the kind a single call can't finish. MindX builds a team for it, so cooperating specialists carry the work forward:

- **Engineering**: project development, parallel maintenance of multiple projects and language stacks, large-codebase refactoring — modules split automatically, sub-agents run in parallel, key milestones reported;
- **Business operations**: market research, competitive analysis, campaign plans and copy, stock analysis, financial summaries — deliverables ready for review;
- **Content creation**: PPT / Word / PDF production, video editing, with working habits captured through repeated collaboration;
- **Standing duty**: daily data reports, periodic reviews, milestone reminders — scheduled, recurring, and reserved tasks run on time and report automatically.

---

## 2. What Sets MindX Apart

- **Goal persistence**: a goal keeps being driven until it is completed and reported;
- **Automatic teaming**: for long-running, complex, cross-domain tasks, a coordinating agent directs specialist agents (marketing, operations, engineering, finance) through decomposition, division of labor, scheduling, handoffs, checks, and reporting;
- **Automatic evolution**: every task ends with a retrospective; validated experience is promoted into skills and reused on the next similar task; decision quality is measured quantitatively;
- **Tiered memory**: conversations, tasks, and global memory stored in layers; context survives across sessions, along with the key task paths and working habits learned from users;
- **Agent calendar**: scheduled, recurring, and reserved tasks wake automatically — true unattended operation;
- **Capability ecosystem**: Agents / Skills / Teams / Plugins install, swap, and share independently; enterprises run their own channels; workflows never need to be defined upfront — they grow from real collaboration;
- **Single-binary deployment**: the whole kernel compiles to one executable with no runtime dependencies — one command to install;
- **One protocol, many clients**: CLI, TUI, and JSON-RPC share a protocol; the desktop workbench, mobile clients, and third-party systems connect to the same kernel;
- **Multi-model gateway**: unified adapters for major LLM providers, with usage and cost accounting; switch models at any time;
- **Fully in-house, private-ready**: the scheduling framework, model layer, and communication gateway are all built in-house; one binary deploys on intranets and air-gapped networks;
- **Open source, embeddable**: MIT; the three core layers (gochat / goagent / goharness) can be imported into your own project.

---

## 3. Three Core Layers You Can Embed

The MindX kernel is built on three in-house layers. Each is also a standalone MIT-licensed Go library — use it without adopting all of MindX:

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

1. **Goal setting**: define what needs to be produced and what counts as done.
2. **Team assembly**: the coordinating agent maps the dimensions of the task and convenes specialist agents from the relevant roles.
3. **Plan confirmation**: conclusions, key trade-offs, and risks go to human review; details are handled automatically.
4. **Authorized execution**: a project-manager agent takes over, decomposes subtasks, matches specialists, and defines boundaries.
5. **Calendar-driven progress**: the agent calendar schedules the work, wakes agents on time, and runs sub-agents in parallel.
6. **Summary reports**: progress, risks, and results are compiled periodically into a readable brief.
7. **Retrospective and distillation**: experience is written to memory, methods are promoted to skills, and the next similar task reuses them directly.

From goal to skill, the loop runs end to end: it ships verifiable results and leaves reusable methods behind.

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

## 9. Contribute

Forks and pull requests are welcome: file issues for bugs, contribute desktop plugins in [mindx-work](https://github.com/DotNetAge/mindx-work), and share your own Agents / Skills / Teams with the MindX community.

---

## License

MindX is open source under the MIT license, supporting free commercial use, secondary development, and private enterprise deployment. Community contributions and enterprise partnerships are welcome.

---

**MindX | Toward human-agent symbiosis: AI runs the work; people make the calls.**
