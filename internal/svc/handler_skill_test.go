package svc

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DotNetAge/mindx/pkg/rpc"
)

// mustWriteProjectSkill 在项目 .agents/skills 目录写入一个最小技能（SKILL.md）。
func mustWriteProjectSkill(t *testing.T, projectDir, name, description string) {
	t.Helper()
	dir := filepath.Join(projectDir, ".agents", "skills", name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("创建技能目录失败: %v", err)
	}
	content := "---\nname: " + name + "\ndescription: " + description + "\n---\n\n指令正文：" + description + "\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0644); err != nil {
		t.Fatalf("写入 SKILL.md 失败: %v", err)
	}
}

// TestSkillProjectDiscover 验收：项目级库发现式扫描（晋升界面的数据来源）。
func TestSkillProjectDiscover(t *testing.T) {
	done := make(chan struct{})
	t.Cleanup(func() { close(done) })
	go func() {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Errorf("测试超时（超过 10 秒）")
		}
	}()

	d, cleanup := newTestDaemon(t)
	defer cleanup()

	projectDir := t.TempDir()
	mustWriteProjectSkill(t, projectDir, "proj-check", "项目部署检查经验")
	mustWriteProjectSkill(t, projectDir, "proj-refactor", "项目重构经验")

	raw, err := d.handleSkillList(context.Background(), mustJSON(t, rpc.SkillListParams{
		ProjectDir: projectDir,
	}))
	if err != nil {
		t.Fatalf("skill.list 失败: %v", err)
	}
	skills := extractProjectSkillList(t, raw)
	if len(skills) != 2 {
		t.Fatalf("应发现 2 个项目技能, 实际 %d: %v", len(skills), skills)
	}
}

// TestSkillProjectResolve 验收：Skill 工具回退解析入口按名装载动态技能。
func TestSkillProjectResolve(t *testing.T) {
	d, cleanup := newTestDaemon(t)
	defer cleanup()

	projectDir := t.TempDir()
	mustWriteProjectSkill(t, projectDir, "proj-resolve", "按名解析经验")

	sk, err := d.app.Skills().ResolveProject(projectDir, "proj-resolve")
	if err != nil {
		t.Fatalf("ResolveProject 失败: %v", err)
	}
	if sk.Name != "proj-resolve" {
		t.Fatalf("技能名不符: %s", sk.Name)
	}
	// 名称含路径分隔符（目录穿越）必须拒绝
	if _, err := d.app.Skills().ResolveProject(projectDir, "../escape"); err == nil {
		t.Fatalf("含路径分隔符的名称应被拒绝")
	}
	// 不存在的技能返回未找到
	if _, err := d.app.Skills().ResolveProject(projectDir, "ghost"); err == nil {
		t.Fatalf("不存在的技能应返回未找到")
	}
}

// TestSkillPromoteRPC 验收 P2：晋升路径正确落库（项目级 → 全局级）。
func TestSkillPromoteRPC(t *testing.T) {
	done := make(chan struct{})
	t.Cleanup(func() { close(done) })
	go func() {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Errorf("测试超时（超过 10 秒）")
		}
	}()

	d, cleanup := newTestDaemon(t)
	defer cleanup()

	projectDir := t.TempDir()
	mustWriteProjectSkill(t, projectDir, "promoted-skill", "项目级经验")

	// 晋升前全局库不可见
	if _, err := d.app.Skills().Global().GetSkill("promoted-skill"); err == nil {
		t.Fatalf("晋升前全局库不应包含项目技能")
	}

	raw, err := d.handleSkillPromote(context.Background(), mustJSON(t, rpc.SkillPromoteParams{
		Name:       "promoted-skill",
		From:       "project",
		To:         "global",
		ProjectDir: projectDir,
	}))
	if err != nil {
		t.Fatalf("skill.promote 失败: %v", err)
	}
	m, _ := raw.(map[string]string)
	if m == nil || m["status"] != "ok" {
		t.Fatalf("晋升返回结构不符: %v", raw)
	}

	// 晋升后全局库即时可见（Promote 内部重载全局注册表），且指向全局库目录
	sk, err := d.app.Skills().Global().GetSkill("promoted-skill")
	if err != nil {
		t.Fatalf("晋升后全局注册表应可检索: %v", err)
	}
	if !strings.Contains(sk.RootDir, "skills") || strings.Contains(sk.RootDir, ".agents") {
		t.Fatalf("晋升后 RootDir 应指向全局库, 实际: %s", sk.RootDir)
	}
}

// TestSkillProjectHasNotes 验收：项目级清单按 notes 履历判定「已进化」，
// 项目副本无记录时回退全局同名副本；NotesDir 带回实际命中的 notes 目录。
func TestSkillProjectHasNotes(t *testing.T) {
	d, cleanup := newTestDaemon(t)
	defer cleanup()

	projectDir := t.TempDir()
	mustWriteProjectSkill(t, projectDir, "with-local-notes", "本地有履历")
	mustWriteProjectSkill(t, projectDir, "no-notes", "本地无履历")
	mustWriteProjectSkill(t, projectDir, "global-notes", "全局有履历")

	// 本地 notes：with-local-notes 项目副本
	mustWriteNotes(t, filepath.Join(projectDir, ".agents", "skills", "with-local-notes"), "2026-12-06-x.md")
	// 全局副本 notes：global-notes 项目副本留空，履历写到全局库；全局技能需
	// 先落 SKILL.md 并 ReloadGlobal 收录注册表，否则 GetSkill 检索不到兜底。
	globalDir := d.app.Skills().GlobalDir()
	globalSkillDir := filepath.Join(globalDir, "global-notes")
	if err := os.MkdirAll(globalSkillDir, 0755); err != nil {
		t.Fatalf("创建全局技能目录失败: %v", err)
	}
	_ = os.WriteFile(filepath.Join(globalSkillDir, "SKILL.md"),
		[]byte("---\nname: global-notes\ndescription: 全局有履历\n---\n\n全局技能正文\n"), 0644)
	mustWriteNotes(t, globalSkillDir, "2026-12-06-y.md")
	if err := d.app.Skills().ReloadGlobal(); err != nil {
		t.Fatalf("重载全局库失败: %v", err)
	}

	raw, err := d.handleSkillList(context.Background(), mustJSON(t, rpc.SkillListParams{
		ProjectDir: projectDir,
	}))
	if err != nil {
		t.Fatalf("skill.list 失败: %v", err)
	}
	m, _ := raw.(map[string]any)
	entries, _ := m["skills"].([]projectSkillEntry)
	byName := make(map[string]projectSkillEntry, len(entries))
	for _, e := range entries {
		byName[e.Name] = e
	}

	local := byName["with-local-notes"]
	if !local.HasNotes || local.NotesDir == "" {
		t.Fatalf("本地有 notes 应判 HasNotes=true, 实际 %+v", local)
	}
	if !strings.Contains(local.NotesDir, ".agents") {
		t.Fatalf("本地命中 NotesDir 应在项目目录, 实际: %s", local.NotesDir)
	}

	missing := byName["no-notes"]
	if missing.HasNotes || missing.NotesDir != "" {
		t.Fatalf("无 notes 应判 HasNotes=false, 实际 %+v", missing)
	}

	global := byName["global-notes"]
	if !global.HasNotes || global.NotesDir == "" {
		t.Fatalf("全局有 notes 应判 HasNotes=true, 实际 %+v", global)
	}
	if strings.Contains(global.NotesDir, ".agents") {
		t.Fatalf("全局兜底 NotesDir 不应在项目目录, 实际: %s", global.NotesDir)
	}
}

// mustWriteNotes 在技能目录下建 notes/ 并写入一条记录文件。
func mustWriteNotes(t *testing.T, skillDir, filename string) {
	t.Helper()
	notesDir := filepath.Join(skillDir, "notes")
	if err := os.MkdirAll(notesDir, 0755); err != nil {
		t.Fatalf("创建 notes 目录失败: %v", err)
	}
	if err := os.WriteFile(filepath.Join(notesDir, filename), []byte("## 履历\n"), 0644); err != nil {
		t.Fatalf("写入 notes 记录失败: %v", err)
	}
}

// extractProjectSkillList 从 skill.list 项目级返回中提取技能条目列表。
func extractProjectSkillList(t *testing.T, raw any) []map[string]any {
	t.Helper()
	m, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("skill.list 返回结构不符: %T", raw)
	}
	list, ok := m["skills"].([]projectSkillEntry)
	if !ok {
		t.Fatalf("skills 字段类型不符: %T", m["skills"])
	}
	out := make([]map[string]any, 0, len(list))
	for _, e := range list {
		out = append(out, map[string]any{
			"name":        e.Name,
			"description": e.Description,
		})
	}
	return out
}
