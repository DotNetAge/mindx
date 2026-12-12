package welcome

import (
	"strings"
	"testing"

	"github.com/DotNetAge/mindx/internal/client/data"
)

// TestViewShowsOnlyDirName 侧栏 Project 只显示目录名，不展示整条路径。
func TestViewShowsOnlyDirName(t *testing.T) {
	w := New()
	w.Width = 24
	w.Data = data.WelcomeData{Workspace: "/Users/ray/workspaces/ai-ecosystem"}
	v := w.View()
	if !strings.Contains(v, "ai-ecosystem") {
		t.Fatalf("missing project name:\n%s", v)
	}
	if strings.Contains(v, "/Users/ray") {
		t.Errorf("full path leaked into panel:\n%s", v)
	}
}

func TestShortDir(t *testing.T) {
	cases := map[string]string{
		"/Users/ray/workspaces/ai-ecosystem": "ai-ecosystem",
		"/tmp/x/":                            "x",
		"/":                                  "/",
		"":                                   "",
	}
	for in, want := range cases {
		if got := shortDir(in); got != want {
			t.Errorf("shortDir(%q)=%q, want %q", in, got, want)
		}
	}
}
