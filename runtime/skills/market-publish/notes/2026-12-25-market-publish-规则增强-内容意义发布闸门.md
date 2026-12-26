---
version: "1.2.0"
pub_date: 2026-12-25
sha: "9b9e90f211b100062cb0314325334dbd0c0a19e9f56f71953226ff5d1028b96b"
modifier: "Ray"
modifier_id: "3a05e6a6-b478-4595-8dd1-6fa3b54f75bc"
---

## 2026-12-25 公共社区出现大量无意义测试包，发布流程无内容意义闸门（deepseek）

- 问题：规则缺失——发布前校验只查登录态、版本占用、引用完整性，不判断内容是否有实际用途；对接测试批量产出的占位技能/智能体/团队（空描述、空 SOUL、空正文）直接上了公共货架，污染社区后由管理员人工清理。
- 否决：把把关交给执行者临场判断。用户要求「先发上去测试」时执行者极易放行，必须同时有脚本确定性判定与技能正文硬禁令。
- 修正：`scripts/release_check.py` 的 pre 阶段新增 `meaningful` 校验（description/role 测试占位套话、SKILL.md 正文不足、智能体 SOUL.md 无实质职责、团队无成员或无职责正文均判 fail）；SKILL.md 改为「发布前四道校验」，新增「无意义内容一律拒绝发布」硬禁令与对应失败模式，明确测试发布链路改走组织专用源或本机自测。version 1.1.1 → 1.2.0。
- 验证：以全部官方实体回量零误报（仅内置 default 智能体因无 SOUL 命中，非上架包）；用测试包样本（agent/skill/team 各一）实跑 `check_meaningful` 均返回 fail；`mindx skill validate --path runtime/skills/market-publish` 全绿。
