---
version: "1.14.2"
pub_date: 2026-12-25
sha: "1e1d41235e8f87d4f825ffee48a8f25dea4ca808d7e2e32e9b9e032b7d5e5289"
modifier: "Ray"
modifier_id: "3a05e6a6-b478-4595-8dd1-6fa3b54f75bc"
---

## 2026-12-25 无意义测试技能被创建并发布到公共社区（deepseek）

- 问题：规则缺失——创建流程没有意义审查，用户要求「造一个测试技能验证发布流程」时执行者照做并上架，占位技能（测试套话描述、`# X body` 正文）进入公共市场。
- 修正：纪律与边界新增「无意义内容拒绝创建与发布」硬规则：没有真实用途的测试/占位/空壳技能直接拒绝并说明缺少的真实用途，不得进入技能库更不得发布。version 1.14.1 → 1.14.2。
- 验证：`mindx skill validate --path runtime/skills/skill-creator` 全绿；与 market-publish 的 `meaningful` 脚本闸门形成双保险。
