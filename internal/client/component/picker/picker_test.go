package picker

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func key(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code})
}

func sample(n int) []Item {
	items := make([]Item, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, Item{Key: "k", Title: "item"})
	}
	return items
}

// TestSetSelectsCurrent 打开时默认落在带 ▶ 的当前项上。
func TestSetSelectsCurrent(t *testing.T) {
	p := New()
	items := sample(4)
	items[2].Current = true
	p.Set("title", "", items)
	if p.Selected() == nil || p.Selected().Title != "item" {
		t.Fatal("expected selection")
	}
	if p.Sel != 2 {
		t.Errorf("Sel=%d, want 2 (current)", p.Sel)
	}
}

// TestViewIsBounded 列表只渲染 MaxRows 行，长清单不会撑爆屏幕。
func TestViewIsBounded(t *testing.T) {
	p := New()
	p.MaxRows = 5
	p.Width = 80
	p.Set("模型", "", sample(40))
	v := p.View()
	listLines := 0
	for _, line := range strings.Split(v, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "item") {
			listLines++
		}
	}
	if listLines > 5 {
		t.Errorf("rendered %d rows, want <= 5", listLines)
	}
	if !strings.Contains(v, "1/40") {
		t.Errorf("expected position indicator, got:\n%s", v)
	}
}

// TestScrollKeepsSelectionVisible 光标移动时窗口跟随，不越界。
func TestScrollKeepsSelectionVisible(t *testing.T) {
	p := New()
	p.MaxRows = 3
	p.Set("x", "", sample(10))
	for i := 0; i < 8; i++ {
		p.Update(key(tea.KeyDown))
	}
	if p.Sel != 8 {
		t.Fatalf("Sel=%d, want 8", p.Sel)
	}
	if p.offset > p.Sel || p.Sel >= p.offset+p.MaxRows {
		t.Errorf("selection %d outside window [%d,%d)", p.Sel, p.offset, p.offset+p.MaxRows)
	}
	for i := 0; i < 8; i++ {
		p.Update(key(tea.KeyUp))
	}
	if p.Sel != 0 {
		t.Fatalf("Sel=%d after moving to top, want 0", p.Sel)
	}
	if p.offset != 0 {
		t.Errorf("offset=%d after scrolling to top, want 0", p.offset)
	}
}

// TestDisabledSkipped 不可选项（未雇佣 Agent）跳过，不占焦点。
func TestDisabledSkipped(t *testing.T) {
	p := New()
	items := []Item{
		{Title: "a"},
		{Title: "b", Disabled: true},
		{Title: "c"},
	}
	p.Set("x", "", items)
	p.Update(key(tea.KeyDown))
	if p.Items[p.Sel].Title != "c" {
		t.Errorf("Sel on %q, want skip disabled to c", p.Items[p.Sel].Title)
	}
}

// TestEnterConfirmsAndEscCloses 回车确认、Esc 收起。
func TestEnterConfirmsAndEscCloses(t *testing.T) {
	p := New()
	p.Set("x", "", sample(2))
	if !p.Update(key(tea.KeyEnter)) {
		t.Error("Enter should confirm")
	}
	p.Set("x", "", sample(2))
	p.Update(key(tea.KeyEsc))
	if p.Visible {
		t.Error("Esc should close picker")
	}
}

// TestCloseClearsState 收起后不留残项，避免下次误用上一轮数据。
func TestCloseClearsState(t *testing.T) {
	p := New()
	p.Set("x", "", sample(2))
	p.Close()
	if p.Visible || len(p.Items) != 0 || p.View() != "" {
		t.Error("Close should reset state and render nothing")
	}
}
