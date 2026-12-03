---
version: "0.2.0"
pub_date: 2026-11-07
sha: ""
modifier: "Ray"
modifier_id: "1"
---

# Detail 条目 matchContent 对半分声明（glm）

## 2026-11-07 explorer 激活宽度与 Content 区等宽（glm）

- 问题：explorer 声明 `preferredWidth: 760` 是静态 px，用户要求「激活时与 Content 区完全等宽」——窗口大小/侧栏折叠都会让静态值失配；且只有壳知道侧栏实宽（折叠 rail 80 / 展开拖拽宽），插件在注册期算不准。
- 修正：①`ui-shell/src/views.ts` DetailEntry 加可选 `matchContent?: boolean`；②`ui-shell-vue/src/components/DetailPane.vue` applyIdealWidth 插入 matchContent 分支——实测 frame 宽减 `--mx-frame-sidebar` 取一半（WIDTH_MIN 下限），仲裁优先级 openMax > matchContent > preferredWidth > 壳缺省，watcher 触发签名同步加 match 字段；③contract.md §5 同步契约；④消费端 explorer/index.ts 以 `matchContent: true` 替换 `preferredWidth: 760`。typecheck 通过。
- 教训：宽度这类依赖壳几何的声明，静态 px 只适合与壳几何无关的内容诉求；「与某区等宽」类诉求必须走壳侧实时取用，插件侧猜几何（window.innerWidth 减常量）在侧栏折叠/拖拽下必然失配。
