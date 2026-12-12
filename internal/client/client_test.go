package client

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestFitToScreen(t *testing.T) {
	// 超宽行必须按显示宽度裁掉：中文按两列算，否则折行多出的行会把
	// alt-screen 顶出可视区。
	long := strings.Repeat("中", 50)
	got := fitToScreen("a\n"+long+"\nb", 40, 10)
	for _, l := range strings.Split(got, "\n") {
		if w := ansi.StringWidth(l); w > 40 {
			t.Fatalf("行宽 %d 超 40: %q", w, l)
		}
	}

	// 超屏时保住底部，丢掉顶部。
	var lines []string
	for i := 0; i < 30; i++ {
		lines = append(lines, fmt.Sprintf("line-%02d", i))
	}
	got = fitToScreen(strings.Join(lines, "\n"), 80, 10)
	gotLines := strings.Split(got, "\n")
	if len(gotLines) != 10 {
		t.Fatalf("应裁到 10 行，实际 %d", len(gotLines))
	}
	if gotLines[9] != "line-29" {
		t.Errorf("底部必须保留，末行应为 line-29，实际 %q", gotLines[9])
	}
}
