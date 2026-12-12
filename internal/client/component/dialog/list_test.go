package dialog

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestListDialogFitsHeightAndWidth(t *testing.T) {
	d := NewListDialog("选择模型")
	items := make([]string, 0, 31)
	for i := 0; i < 31; i++ {
		items = append(items, fmt.Sprintf("siliconflow/XingChenAGI/Xing4.1-Preview-非常长的模型名字%02d", i))
	}
	d.SetItems(items)
	d.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	v := d.View()
	lines := strings.Split(v, "\n")
	if len(lines) > 24 {
		t.Fatalf("对话框 %d 行超出终端 24 行", len(lines))
	}
	for _, l := range lines {
		if w := ansi.StringWidth(l); w > 80 {
			t.Fatalf("行宽 %d 超出终端 80 列: %q", w, ansi.Strip(l))
		}
	}
	if !strings.Contains(v, "/ 31") {
		t.Errorf("长列表应显示滚动位置，实际:\n%s", v)
	}
}

func TestListDialogWindowFollowsCursor(t *testing.T) {
	d := NewListDialog("选择模型")
	items := make([]string, 0, 31)
	for i := 0; i < 31; i++ {
		items = append(items, fmt.Sprintf("item-%02d", i))
	}
	d.SetItems(items)
	d.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	for i := 0; i < 30; i++ {
		d.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	}
	v := d.View()
	if !strings.Contains(v, "item-30") {
		t.Fatalf("光标走到末项时窗口应跟到末项，实际:\n%s", v)
	}
	if strings.Contains(v, "item-00") {
		t.Errorf("窗口应已滚离首项，实际:\n%s", v)
	}
}
