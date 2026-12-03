---
name: mx-plugin-dev
description: 插件开发技能，覆盖规格收集到施工验证的全流程。当需要编写经常使用的界面，并带有交互元素，又能插入当前操作环境时使用。
metadata:
  author: Ray
  name_zh: 插件开发
  version: "0.3.0"
  requires:
    bins:
      - python3
      - mw
      - pnpm
    runtime:
      node: ">=18"
      python: ">=3.10"
---

## 何时使用

- 写新插件（`plugins/` 下新增插件模块）。
- 写**外部（market）插件**（独立项目目录，产出 .mindpkg 走市场分发；见「外部插件闭环」节）。
- 在现有插件里加页面、侧栏节、设置页、浮层、详情轨道、工具栏席位。
- 规格未定的新插件（缺席位清单 / 交互编排 / order 布局 / 配置项任一）→ 先走下方「规格收集」阶段收规格，再施工。

## 规格收集（阶段 0：零代码产出，规格已完整则跳过直接施工）

进入阶段前先 `TaskCreate` 建立任务清单（规格收集 → 脚手架 → 实现 → 验证各一项，含每步产出），推进中用 `TaskUpdate` 标记完成状态，中断恢复时用 `TaskList`/`TaskGet` 读取进度，不凭回忆对齐工作点。

军规：

1. **问卷驱动，禁止猜测**：四轮问卷未收齐不开工；每题用多选式问答（AskUser，单次至多 4 题、带"其他"兜底），禁止用开放问题让用户替 Agent 设计。
2. **选项必须来自真实席位**：候选选项一律对照 references/seats.md 席位映射表（八区契约），禁止发明不存在的席位或 API。
3. **按轮裁剪**：轮 1 必问；轮 2/3 按前轮答案裁剪（用户选了"无配置"就不问配置项）；轮 4 必做。
4. **产物 = 插件规格表**：按 references/spec.md 模板汇总，经用户确认后进入施工；确认前不写一行代码。
5. **规格直通脚手架**：规格表必须给出 `scaffold_plugin.py` 场景参数（映射规则见 spec.md），确认即施工起点。

四轮问卷结构：

| 轮  | 目标                                               | 题库                              |
| --- | -------------------------------------------------- | --------------------------------- |
| 一  | 核心价值：解决什么问题、什么场景用、主交互形态     | seats.md 轮 1 题库（必问）        |
| 二  | 席位选择：需要哪些界面席位                         | seats.md 席位映射表转多选题       |
| 三  | 交互编排：跨区联动、通知与确认、配置项、order 布局 | seats.md 轮 3 题库（按轮 2 裁剪） |
| 四  | 规格确认：规格表汇总请用户拍板                     | spec.md 模板                      |

压缩通道：用户明确要求直接开工（一句话大需求）时，四轮可压为一轮——按 seats.md 席位映射表直接拟规格表请用户确认后施工；席位仍禁止发明，验收判据仍须逐席位列。

### 入口-主界面选型（轮 1 收到主交互形态后先套模式，再进轮 2 席位题）

每个插件必有入口与主界面承载，按使用形态四选一；用户未表达时给四选项拍板：

| 模式 | 适用 | 入口 | 主界面 | 纪律 |
| --- | --- | --- | --- | --- |
| 一 轻量集成 | 集成已有网站 / 外部网页应用 | Sidebar Footer/Header 组件席位自绘行 | 全屏 Sheet 内嵌网页（iframe） | 极薄插件（入口行 + Sheet 条目 + iframe 组件）；滚动区行数据模型不可用（行点击壳固定激活 Content）；目标站拒 iframe 嵌入时留系统浏览器 / 授权子窗口兜底 |
| 二 深度应用 | 不参与聊天的完整应用（信箱 / 知识库类） | Sidebar 行数据模型或 Footer 行 | Content 满高页 | 占掉默认聊天主界面即本模式语义；Details 可选（owner 归属本页） |
| 三 边聊天边看详情 | 辅助查看 / 编辑，聊天不中断 | Toolbar（全局层或 owner 层） | Detail 轨道 | 不占 Content；范式 web-viewer（Toolbar trailing + Detail openMax） |
| 四 独立窗口 | 不干扰主界面的独立小应用（小游戏等） | 用户定（Toolbar / Footer 均可） | Floater 可拖动浮窗 | 多开不互斥、无阻塞；浮窗位置 / 尺寸刷新重置，min 240×240 |

本技能是**军规 + 快速索引**；实现细节按下表取用，不在本文件重复：

| 需求                                                                                            | 去处                                                                        |
| ----------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| 插件规格收集（席位映射表 + 四轮问卷题库）                                                       | references/seats.md                                                         |
| 插件规格表模板 + 脚手架场景映射规则                                                             | references/spec.md                                                          |
| 按场景生成插件骨架（basic / detail / settings / overlay / services）                            | `scripts/scaffold_plugin.py`，场景用法与机制依据读 `references/examples.md` |
| 八区契约全 API 签名、版本通知机制、启动期校验、编排语义、视图区几何                             | `references/contract.md`                                                    |
| daemon RPC / 宿主桥数据通道（fs 形状坑、base64、dialog、pty 哨兵、mx-file 流）                  | `references/daemon.md`                                                      |
| 大插件架构经验（engine 分层、单一渲染源、长任务三件套、状态上移、查看器装配套路、坐席选型决策） | `references/patterns.md`                                                    |
| 跨插件响应/联动（另一插件对某动作或状态变化做出反应）                                           | `references/contract.md` §10（双形态选型 + 职责规则 + Detail 范式）         |
| 在线插件（market）：包格式 / manifest 字段 / 版本代际 / mx-plugin:// 协议 / 市场安装            | `references/contract.md` §18（权威源：mindx-work/docs/插件生命周期规范.md） |
| 样式与控件（token、原语、伪类、色彩/字体/布局三大规范）                                         | references/uikit.md（mx-UIKit 全量融入版，自包含）                          |
| 工程装配（五包依赖、主题、mount；仓库内路径）                                                   | `docs/界面层选型.md`                                                        |

## 军规（违反任何一条都是错误实现）

1. **样式与界面开发必须严格使用 UIKit 规范**：token、控件原语、色彩/字体/布局规范一律从 `references/uikit.md` 取（mx-UIKit 全量融入版）；禁止自造样式、字面色值、页内 style。
2. **MVVM，禁事件总线**：界面状态与联动一律 MVVM，EventEmitter / mitt / 自造 pub-sub 不得出现。两条链路：壳机制联动 = 命令 API + ChangeHub 版本通知（拉模式，无载荷无主题，壳不提供任何事件出口）；插件内部状态 = Pinia store + SFC 声明式绑定。机制细节读 `references/contract.md`。
3. **读壳状态必须经 `useShellData` 包裹**：直接读 `shell.xxx` 是裸值，界面不随壳变更更新。
4. **联动只走既有通路**：导航归壳（行点击切页零连线）、跨区编排走命令 API（`Detail.show` / `Overlay.add` 等）、跨插件共享走 services（流动的是 Pinia store 响应式本体）、业务数据放自己的 store；插件间禁止 import。
5. **条目 id 区内唯一且带插件前缀**（防跨插件撞 id，重复注册装配期抛错）；Sidebar 行 id 必须对应 Content 条目 id。**order 保留范围**：1–1000 为壳内置与预置插件保留值，market 在线（扩展）插件必须从 1001 起。
6. **壳机制状态壳唯一写**（`activeId` / `shown` / `isOpen` / `sidebarCollapsed`）：插件只读（经 `useShellData`）或经命令 API 请求变更。
7. **Overlay 条目组件是纯内容组件**：壳不传 props，banner 关闭钮与 modal/banner 卡片壳样式由壳容器提供。
8. **注册的资源返回清理函数**；代码注释一律中文。
9. **禁止猜测 API**：界面写法先查 `references/contract.md`（契约）与 `references/examples.md`（场景），取数写法先查 `references/daemon.md`（数据通道），有代码依据才落笔。

## 插件目录组织

插件是 `plugins/src/<name>/` 模块（demo 为范式，骨架由脚手架生成）：

```text
plugins/src/<name>/
├── index.ts          # 插件入口：全部注册在此（包 exports 与 re-export 唯一指向）
├── store.ts          # Pinia store：插件业务状态与配置项（Model）
├── ids.ts            # 跨文件共享的 id / 常量（条目 id、浮层 id；单文件用时可内联）
├── pages/            # Content 页面组件（与 Content.add 一一对应）
├── sidebar/          # Sidebar Header / Footer 席位组件
├── prefs/            # 设置行 / 设置页组件（Settings.page / Settings.row）
├── overlays/         # 浮层内容组件（modal / banner，纯内容组件）
├── assets/           # 插件静态资源（logo 等仓库级资源不放这）
└── <Name>.vue        # Detail tab / 行 badge 等单一注册位组件（量少时平铺模块根）
```

放置规则：**按注册席位归属**——每个目录对应一类 `ctx` 注册调用；Detail tab、badge 这类单一组件平铺模块根（demo 实证：`SessionDetail.vue`、`UnreadBadge.vue`）；同一 id 多处使用（页面 + Overlay）必须进 `ids.ts`。

资产与路径军规：`import.meta.glob` 匹配路径**相对当前模块文件**解析，不匹配时静默返回空 map（调用方有兜底则双重隐身）——glob 路径以引用方文件为原点核对，验收断言资源渲染本体；dev 下小体积 SVG 经 `?url` 导入被 Vite 内联为 `data:` URI，按 src 路径关键字写的选择器在 dev 失配。

项目级目录归属速记：壳与视图区层改 `ui-shell/src`（Vue 适配层 `ui-shell-vue/src`）；内置插件一律 `plugins/src/<name>/`；装配在 `app/src/main.ts`（createApp 清单 + services provide）。**外部插件源码（market 形态）一律放项目 `.agents/plugins/<id>/`**——官方可选件与 LLM 开发插件的统一权威源目录（见「外部插件闭环」节）。详图读仓库 `docs/界面层选型.md`。

## 外部插件闭环（market 形态，独立项目 + .mindpkg 分发）

外部插件与内置插件**运行契约完全一致**（八区注册 / 清理函数 / id 前缀 / order ≥ 1001），差异只在交付形态：独立项目目录（不进 `plugins/src/`、不注册进壳）、入口为纯 ESM `entry.mjs`（default export，无 npm import 通道，渲染工具由第二参 `mx` 注入）、以 .mindpkg 分发。权威规范：`mindx-work/docs/插件生命周期规范.md`（身份/版本/manifest 契约/校验分层/信任边界/市场分发的唯一事实源）；机制摘要读 `references/contract.md` §18。

**权威源目录军规**：用户未指定开发目录时，LLM 开发的外部插件源码一律放项目 `.agents/plugins/<id>/`——与官方插件（gitgraph / svgboard / video-editor / mailbox）同一权威源目录；`scripts/optional-plugins/build.mjs` 构建期自动扫描该目录逐个产出 .mindpkg（插件增多零脚本改动），按 plugin.json 的 `distribution` 字段分流：缺省 = 搭载进发行版（官方可选件）；`"market"` = 落 mindx-market/contents/plugins 上架资源社区（gitgraph / svgboard / video-editor / mailbox 均为市场分发，按需安装）。仅当用户明确指定了目录才用 `--target` 覆盖。

```bash
# 1. 脚手架生成独立项目（反向域 id + 作者署名；缺省落在项目 .agents/plugins/<id>/，不注册进壳）
python3 .agents/skills/mx-plugin-dev/scripts/scaffold_plugin.py com.acme.widget --market "Acme"
# 2. 开发 entry.mjs（函数式组件 + 注入的 mx.h / mx.MxIcon；清理函数显式 app.<区>.remove(id)）
# 3. 打包（manifest 结构校验 + fingerprint 重算写入 → 源目录同级 <id>-<version>.mindpkg；路径必须与脚手架缺省输出一致）
mw plugin pack .agents/plugins/com.acme.widget
# 4. 本地直装验收（运行中的 MindX Work 即时感知激活；真机验收链路读 contract.md §18.8）
mw plugin install .agents/plugins/com.acme.widget-1.0.0.mindpkg && mw plugin list --json
# 5. 发布到市场（先装成本机产物再发：daemon 取 ~/.mindx/plugins 里的激活代际整包，
#    只重写 manifest.version 与 fingerprint；跨端发布纪律读规范 §10）
mindx market publish plugin com.acme.widget --version 1.1.0
```

**安装根军规**：一切已安装的可执行插件构建物必须落 **`~/.mindx/plugins`**（机器级唯一根——App 主进程与 mw CLI 缺省根一致，dev 与打包发行无差异；**禁入 userData**）。插件**源码**归项目 `.agents/plugins/<id>/`，pack 出的 .mindpkg 安装展开后进 `~/.mindx/plugins`。`MW_PLUGIN_ROOT` env 仅诊断覆盖（多实例/验收隔离），常规链路无需设置。dev 验收四步循环读 contract.md §18.8。

## 开发流程

1. 按场景生成骨架（mindx-work 根目录执行；场景可任意叠加，不带 `--with` 即 basic）：

   ```bash
   python3 .agents/skills/mx-plugin-dev/scripts/scaffold_plugin.py my-plugin --with detail settings
   ```

   脚本自动完成三处注册：`plugins/package.json` exports 子路径、`plugins/src/index.ts` re-export、`app/src/main.ts` 装配清单；锚点不匹配时跳过并提示手工步骤。
2. 按需填充业务逻辑：骨架注释即范式注释；样式严格按 `references/uikit.md`；图标一律 `<MxIcon name="lucide:xxx" :size="16 或 20" />`。
3. 每轮验证（mindx-work 目录）：`pnpm typecheck`（vue-tsc 校验 SFC + TS）+ Python Playwright 断言（浏览器二进制经 `launch(executable_path=...)` 指向本机已缓存版本，勿硬编码版本号）：断言渲染、交互与 0 页面错误，截图确认。禁止猜测。普通插件走 dev 5273；**market/动态插件走真机验收链路**（构建产物 + env + CDP，读 `references/contract.md` §18.8）。

   **Playwright 判据军规**（每条都是实踩教训，违反即断言不可信）：
   - 多元素断言一律 `count()` 判定，严禁裸 `get_by_text(...).is_visible()`——命中多元素抛 strict violation、单元素不可见返回 False，两种失败形态都会把脚本带进错误方向。
   - 设置面板是全屏遮罩：面板开着时点不到 Sidebar/Content（点击超时不是 bug）；且面板内"已安装列表"文本与 Sidebar 行文本同名——**判定 Sidebar 行必须用 `span[class*="rowLabel"]` 类名定位**，文本定位会被面板内同名文本污染。
   - 面板/浮层操作后用 Esc 收起再操作底层视图；验收脚本必须幂等开局（残留 modal 先取消、`navTitle` 判据补开面板、遗留安装先卸载还原）——脚本会反复重跑与中断续跑。
   - `wait_for_selector` 默认 `state='visible'`；被遮挡元素 visible 仍为 True（遮挡不影响几何判定），文本"存在但没渲染"要用 DOM count 而非可见性断言。

   **electron / CDP 实例军规**（实踩）：
   - 常驻 electron 验证实例必须用工具的 `run_in_background` 启动——`&` / nohup / disown 都会被命令结束的进程组清理杀掉（实踩）。
   - CDP 调试必须带 `--remote-allow-origins='*'`（否则 WebSocket 403）与三禁节流开关 `--disable-background-timer-throttling --disable-backgrounding-occluded-windows --disable-renderer-backgrounding`（否则后台窗口 rAF 假死：动画/播放循环停摆、事件延迟，误判功能坏）。
   - disabled 元素 `.click()` 是空操作；合成 PointerEvent/KeyboardEvent 对 Vue handler 常不响应——可靠路径是 CDP `Input.dispatchMouseEvent` / `Input.dispatchKeyEvent`。
   - Pinia store Proxy 经 CDP returnByValue 序列化不稳定（字段回读 undefined 但操作已生效）——表达式内先取基本类型字段组 plain object 再返回，禁止直接返回 store 引用。
   - `Page.captureScreenshot` 在窗口不可见（最小化 / 全遮挡）时永久挂起——截图连续超时先确认窗口可见，不要重跑脚本。
   - vite dev server 绑 IPv6 `[::1]`：探活用 `http://localhost:5273`，`127.0.0.1` 必然连接失败。
