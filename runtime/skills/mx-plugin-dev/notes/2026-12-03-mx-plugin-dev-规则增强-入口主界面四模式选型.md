---
version: "0.3.0"
pub_date: 2026-12-03
sha: "b48bad205bccf2c4ec2e2a017c5ec02a407ac405c2b672dc55af370296d3facc"
modifier: "Ray"
modifier_id: "3a05e6a6-b478-4595-8dd1-6fa3b54f75bc"
---

# 入口-主界面四模式选型（glm）

## 2026-12-03 规格收集缺「入口与主界面怎么落」的判定锚，壳能力升级未收录（glm）

- 问题：规则缺失——四轮问卷直接问席位，缺「插件入口与主界面承载形态」的先验路由；用户提出四模式应用框架（轻量集成 / 深度应用 / 边聊天边看详情 / 独立窗口）需评估收录；同时壳两项升级未进技能：Sidebar 具名插行（append/removeRow，commit 2ebba7c）与 Sheet 栈式多开已在 contract.md 但 seats.md 席位表仍写「同一时刻只存在一个」（过时）。
- 否决：模式一定位为「零插件纯配置集成」——实证壳无配置式 URL→界面通道（ui-shell/src/views.ts 全量阅读），最薄也要约 30 行注册层（入口行 + Sheet 条目 + iframe 组件）；用户拍板写「极薄插件」定位，不承诺零插件。
- 修正：SKILL.md 规格收集节加「入口-主界面选型（四模式）」路由表（version 0.2.0 → 0.3.0）；seats.md 修 Sheet 过时表述（互斥单开 → 栈式多开 + trail）、分节行补具名插行、加四模式速查节；contract.md §3 SidebarViewApi 补 append/removeRow 签名与语义段。实证锚点：SidebarPane.vue 滚动区行点击壳固定 `Content.activate(row.id)`（拉 Sheet 必须走 Footer/Header 组件席位）；SheetPane.vue 栈顶渲染 `entries.at(-1)`；web-viewer = 模式三范式（Toolbar trailing + Detail openMax）；mailbox = 模式二范式（Footer 行 + Content 三栏页）；contract.md §6.2 Floater = 模式四支撑。
- 验证：`mindx skill validate --path mindx/runtime/skills/mx-plugin-dev` 全绿；四模式逐条对照 mindx-work 壳代码（views.ts / SheetPane.vue / SidebarPane.vue / plugins/src/{web-viewer,library}）无发明席位。iframe 硬边界（X-Frame-Options 拒嵌黑屏，web-viewer link_open 注释实证）已写入模式一纪律。
