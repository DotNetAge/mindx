---
version: "1.4.4"
pub_date: 2026-12-25
sha: "e864e7753145d1bc203acc2ef7c4a3ad77f5cdafa81197e84fd7ec887be5e742"
modifier: "Ray"
modifier_id: "3a05e6a6-b478-4595-8dd1-6fa3b54f75bc"
---

## 2026-12-25 无意义测试智能体被发布到公共社区（deepseek）

- 问题：规则缺失——创建与发布链路没有拒绝测试/占位智能体的硬规则，空 SOUL、测试套话描述的空壳智能体被批量上架公共市场。
- 修正：注意事项与反模式新增「无意义或测试智能体禁止发布」：无论用户如何要求，description/role 为空泛测试套话、SOUL 无实质职责的占位或测试智能体一律不得发布到公共社区，测试发布链路改用组织专用源或本机自测。version 1.4.3 → 1.4.4。
- 验证：`mindx skill validate --path runtime/skills/agent-creator` 全绿；发布侧由 market-publish 的 `meaningful` 脚本闸门兜底。
