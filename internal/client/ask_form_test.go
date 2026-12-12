package client

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/DotNetAge/mindx/internal/client/component/choices"
)

// TestRenderAskAnswersSingle 单题保持纯文本：旧口径，对模型最自然。
func TestRenderAskAnswersSingle(t *testing.T) {
	got := renderAskAnswers([]askAnswer{{ID: "db", Answer: "Bbolt"}})
	if got != "Bbolt" {
		t.Fatalf("renderAskAnswers(single) = %q, want 纯文本", got)
	}
}

// TestRenderAskAnswersMulti 多题必须带 id 对齐，否则模型分不清哪句话答的哪一问。
func TestRenderAskAnswersMulti(t *testing.T) {
	got := renderAskAnswers([]askAnswer{
		{ID: "db", Answer: "Bbolt"},
		{ID: "when", Answer: "下周"},
	})

	var payload struct {
		Answers []struct {
			ID     string `json:"id"`
			Answer string `json:"answer"`
		} `json:"answers"`
	}
	if err := json.Unmarshal([]byte(got), &payload); err != nil {
		t.Fatalf("multi answer should be JSON, got %q: %v", got, err)
	}
	if len(payload.Answers) != 2 {
		t.Fatalf("answers len = %d, want 2", len(payload.Answers))
	}
	if payload.Answers[0].ID != "db" || payload.Answers[1].Answer != "下周" {
		t.Fatalf("unexpected payload: %#v", payload.Answers)
	}
}

func TestRenderAskAnswersEmpty(t *testing.T) {
	if got := renderAskAnswers(nil); got != "" {
		t.Fatalf("renderAskAnswers(nil) = %q, want empty", got)
	}
}

// TestParseAskQuestionsReadsAll 校验解析不再只认第一题，且带 id。
func TestParseAskQuestionsReadsAll(t *testing.T) {
	qs := parseAskQuestions(map[string]any{
		"questions": []any{
			map[string]any{"id": "db", "question": "引擎？", "options": []any{"A", "B"}},
			map[string]any{"question": "上线时间？", "multi_select": true},
		},
	})
	if len(qs) != 2 {
		t.Fatalf("got %d questions, want 2", len(qs))
	}
	if qs[0].ID != "db" || qs[0].Question != "引擎？" || len(qs[0].Options) != 2 {
		t.Fatalf("first question = %#v", qs[0])
	}
	if !qs[1].MultiSelect {
		t.Fatal("multi_select not parsed for second question")
	}
}

// TestParseAskQuestionsMissingID 事件里没有 id 时必须是空串，不能是字面量 "<nil>"。
// 旧实现用 fmt.Sprint(qm["id"])，map 取不到就是 nil，答案会带着 "<nil>" 回传，
// 模型对不上题。
func TestParseAskQuestionsMissingID(t *testing.T) {
	qs := parseAskQuestions(map[string]any{
		"questions": []any{map[string]any{"question": "引擎？"}},
	})
	if len(qs) != 1 {
		t.Fatalf("got %d questions, want 1", len(qs))
	}
	if qs[0].ID != "" {
		t.Fatalf("missing id = %q, want empty", qs[0].ID)
	}
	if qs[0].Question != "引擎？" {
		t.Fatalf("question = %q", qs[0].Question)
	}
}

// TestParseAskQuestionsObjectOption 模型偶尔把选项传成 {label} 对象，取 label 而不是 "map[...]"。
func TestParseAskQuestionsObjectOption(t *testing.T) {
	qs := parseAskQuestions(map[string]any{
		"questions": []any{map[string]any{
			"id":       "db",
			"question": "引擎？",
			"options":  []any{map[string]any{"label": "Bbolt"}, "Pebble"},
		}},
	})
	if len(qs) != 1 || len(qs[0].Options) != 2 {
		t.Fatalf("options = %#v", qs)
	}
	if qs[0].Options[0] != "Bbolt" || qs[0].Options[1] != "Pebble" {
		t.Fatalf("options = %#v", qs[0].Options)
	}
}

// TestRecordAskAnswerSequential 三题表单：逐题记录且不提前收口，最后一题才产出提交文本。
func TestRecordAskAnswerSequential(t *testing.T) {
	m := &rootModel{
		askFormQueue: []askQuestion{
			{ID: "db", Question: "引擎？"},
			{ID: "when", Question: "上线时间？"},
			{ID: "scope", Question: "范围？"},
		},
	}

	if done, text := m.recordAskAnswer("Bbolt", nil); done || text != "" {
		t.Fatalf("第 1 题不应收口: done=%v text=%q", done, text)
	}
	if m.askFormIndex != 1 || len(m.askFormAnswers) != 1 {
		t.Fatalf("第 1 题后 index=%d answers=%d", m.askFormIndex, len(m.askFormAnswers))
	}
	if done, _ := m.recordAskAnswer("下周", nil); done {
		t.Fatal("第 2 题不应收口")
	}
	done, text := m.recordAskAnswer("后端", nil)
	if !done {
		t.Fatal("第 3 题应整组收口")
	}
	if len(m.askFormAnswers) != 3 {
		t.Fatalf("answers = %d, want 3", len(m.askFormAnswers))
	}
	var payload struct {
		Answers []struct {
			ID     string `json:"id"`
			Answer string `json:"answer"`
		} `json:"answers"`
	}
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		t.Fatalf("提交文本应为 JSON: %q (%v)", text, err)
	}
	if len(payload.Answers) != 3 || payload.Answers[2].ID != "scope" || payload.Answers[0].Answer != "Bbolt" {
		t.Fatalf("payload = %#v", payload.Answers)
	}
}

// TestRenderAskAnswersMultiSelectUsesSelected 多选勾选必须走 selected 数组，
// 不能拼成「Bbolt、Pebble」——拼串后模型分不清两个选项还是一个带顿号的标签。
func TestRenderAskAnswersMultiSelectUsesSelected(t *testing.T) {
	got := renderAskAnswers([]askAnswer{{ID: "db", Selected: []string{"Bbolt", "Pebble"}}})

	var payload struct {
		Answers []struct {
			ID       string   `json:"id"`
			Selected []string `json:"selected"`
			Answer   string   `json:"answer"`
		} `json:"answers"`
	}
	if err := json.Unmarshal([]byte(got), &payload); err != nil {
		t.Fatalf("single multi-select should still be JSON, got %q: %v", got, err)
	}
	if len(payload.Answers) != 1 || len(payload.Answers[0].Selected) != 2 {
		t.Fatalf("selected = %#v", payload.Answers)
	}
	if payload.Answers[0].Answer != "" {
		t.Fatalf("multi-select answer field should stay empty, got %q", payload.Answers[0].Answer)
	}
}

// TestRenderAskAnswersMultiSelectWithCustom 多选的「其它」文本与勾选项分列两个字段。
func TestRenderAskAnswersMultiSelectWithCustom(t *testing.T) {
	got := renderAskAnswers([]askAnswer{{ID: "db", Selected: []string{"Bbolt"}, Answer: "自研引擎"}})
	var payload struct {
		Answers []struct {
			Selected []string `json:"selected"`
			Answer   string   `json:"answer"`
		} `json:"answers"`
	}
	if err := json.Unmarshal([]byte(got), &payload); err != nil {
		t.Fatalf("unmarshal: %v (%q)", err, got)
	}
	if len(payload.Answers) != 1 || payload.Answers[0].Selected[0] != "Bbolt" || payload.Answers[0].Answer != "自研引擎" {
		t.Fatalf("payload = %#v", payload.Answers)
	}
}

// TestRecordAskAnswerMultiSelect 只勾选不打字也算作答；纯空提交仍不推进。
func TestRecordAskAnswerMultiSelect(t *testing.T) {
	m := &rootModel{askFormQueue: []askQuestion{
		{ID: "db", Question: "引擎？", MultiSelect: true},
		{ID: "when", Question: "上线时间？"},
	}}
	if done, text := m.recordAskAnswer("", []string{"Bbolt", "Pebble"}); done || text != "" {
		t.Fatalf("第 1 题不应收口: done=%v text=%q", done, text)
	}
	done, text := m.recordAskAnswer("下周", nil)
	if !done {
		t.Fatal("第 2 题应整组收口")
	}
	if !strings.Contains(text, `"selected":["Bbolt","Pebble"]`) {
		t.Fatalf("提交文本缺少 selected 数组: %s", text)
	}
}

// TestRecordAskAnswerEmpty 空答案（误触）保持当前题，不推进也不收口。
func TestRecordAskAnswerEmpty(t *testing.T) {
	m := &rootModel{askFormQueue: []askQuestion{{ID: "db", Question: "引擎？"}}}
	if done, text := m.recordAskAnswer("", nil); done || text != "" {
		t.Fatalf("空答案不应收口: done=%v text=%q", done, text)
	}
	if m.askFormIndex != 0 || len(m.askFormAnswers) != 0 {
		t.Fatalf("空答案改动了状态: index=%d answers=%d", m.askFormIndex, len(m.askFormAnswers))
	}
}

// TestMapAskUserReplyRearmsChoicesActive 逐题推进必须重新认领 ChoiceSelectedMsg。
//
// 回归：AskUserEventMsg 分支置 askChoicesActive=true，答完第一题时该标记被
// 清掉，而 showAskFormQuestion 没再置回来；第二题的回车于是走进授权栏分支，
// 发出 PermissionAllow 魔术词，面板消失、第三题再也出不来，整组提问悬在
// 挂起态（用户下一条消息会被当成答案吞掉）。
func TestMapAskUserReplyRearmsChoicesActive(t *testing.T) {
	m := &rootModel{askChoices: choices.New()}
	m.askFormQueue = []askQuestion{
		{ID: "db", Question: "引擎？", Options: []string{"Bbolt", "Pebble"}},
		{ID: "deploy", Question: "部署？", Options: []string{"单机", "集群"}},
		{ID: "when", Question: "上线？", Options: []string{"尽快", "待定"}},
	}
	m.askFormIndex = 0
	// 模拟：事件到达时置位，处理选择消息时先清位，再交给 mapAskUserReply。
	m.askChoicesActive = false
	m.mapAskUserReply(false, 0, nil, "", false)

	if m.askFormIndex != 1 {
		t.Fatalf("第 1 题作答后 index = %d, want 1", m.askFormIndex)
	}
	if !m.askChoicesActive {
		t.Fatal("推进到第 2 题后必须重新置位 askChoicesActive，否则下一次回车被当成授权栏选择")
	}
	if !m.askChoices.Visible {
		t.Fatal("第 2 题面板应可见")
	}

	// 第 2 题再答一次，仍应推进到第 3 题，而不是收口。
	m.askChoicesActive = false
	m.mapAskUserReply(false, 1, nil, "", false)
	if m.askFormIndex != 2 {
		t.Fatalf("第 2 题作答后 index = %d, want 2", m.askFormIndex)
	}
	if len(m.askFormAnswers) != 2 || m.askFormAnswers[1].Answer != "集群" {
		t.Fatalf("answers = %#v", m.askFormAnswers)
	}
	if !m.askChoicesActive {
		t.Fatal("第 3 题面板同样要重新置位")
	}
}
