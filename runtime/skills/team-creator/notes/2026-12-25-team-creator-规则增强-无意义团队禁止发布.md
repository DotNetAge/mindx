---
version: "0.9.3"
pub_date: 2026-12-25
sha: "dce86b7e638f3ba8195836b9b08016dd3dfa12968f88a23ab7906c511d099016"
modifier: "Ray"
modifier_id: "3a05e6a6-b478-4595-8dd1-6fa3b54f75bc"
---

## 2026-12-25 无意义测试团队被发布到公共社区（deepseek）

- 问题：规则缺失——团队创建与发布链路没有拒绝测试/占位团队的规则，空描述、无职责正文的测试团队被上架公共市场。
- 修正：反模式新增「无意义或测试团队禁止发布」：无论用户如何要求，无职责正文、无真实成员的占位或测试团队一律不得发布到公共社区，测试发布链路改用组织专用源或本机自测。version 0.9.2 → 0.9.3。
- 验证：`mindx skill validate --path runtime/skills/team-creator` 全绿；发布侧由 market-publish 的 `meaningful` 脚本闸门兜底。
