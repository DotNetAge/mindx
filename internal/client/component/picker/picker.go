// Package picker 提供贴在输入框上方的内联单选列表。
//
// 它服务于 /agent、/model、/skills 这类“先列出来再挑”的命令：
// 列表固定可见行数（超出部分滚动），绝不把整份清单刷进对话区，
// 也不弹占满屏幕的居中对话框。
package picker

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"

	"github.com/DotNetAge/mindx/internal/client/style"
)

// Item 是候选行。Title 为展示主名，Desc 为右侧补充信息。
type Item struct {
	Key     string
	Title   string
	Desc    string
	Current bool
	// Disabled 为真时不可选中（例如未雇佣的 Agent），仍然列出。
	Disabled bool
}

// Picker 是一个内联单选面板。
type Picker struct {
	Title   string
	Hint    string
	Items   []Item
	Sel     int
	Visible bool
	// MaxRows 是列表最多占用的行数，默认 8。
	MaxRows int
	Width   int
	// offset 是滚动窗口的起始下标，由 Sel 推导。
	offset int
}

// New 创建一个空面板（不可见）。
func New() *Picker {
	return &Picker{MaxRows: 8}
}

// Set 装载一组候选并显示面板，默认选中第一条可用项。
func (p *Picker) Set(title, hint string, items []Item) {
	p.Title = title
	p.Hint = hint
	p.Items = items
	p.Visible = len(items) > 0
	p.Sel = 0
	p.offset = 0
	for i, it := range items {
		if it.Current && !it.Disabled {
			p.Sel = i
			break
		}
	}
	if it := p.itemAt(p.Sel); it == nil || it.Disabled {
		p.Sel = p.nextSelectable(0, 1)
	}
	p.clampOffset()
}

// Close 收起面板并清空候选。
func (p *Picker) Close() {
	p.Visible = false
	p.Items = nil
	p.Sel = 0
	p.offset = 0
}

// Selected 返回当前高亮项（可能为 nil）。
func (p *Picker) Selected() *Item {
	if !p.Visible {
		return nil
	}
	return p.itemAt(p.Sel)
}

func (p *Picker) itemAt(i int) *Item {
	if i < 0 || i >= len(p.Items) {
		return nil
	}
	return &p.Items[i]
}

func (p *Picker) rows() int {
	if p.MaxRows <= 0 {
		return 8
	}
	return p.MaxRows
}

// move 在可选项之间移动，跳过 Disabled。
func (p *Picker) move(step int) {
	if len(p.Items) == 0 {
		return
	}
	idx := p.Sel
	for i := 0; i < len(p.Items); i++ {
		idx += step
		if idx < 0 {
			idx = len(p.Items) - 1
		}
		if idx >= len(p.Items) {
			idx = 0
		}
		if !p.Items[idx].Disabled {
			p.Sel = idx
			break
		}
	}
	p.clampOffset()
}

func (p *Picker) nextSelectable(from, step int) int {
	idx := from
	for i := 0; i < len(p.Items); i++ {
		if idx >= 0 && idx < len(p.Items) && !p.Items[idx].Disabled {
			return idx
		}
		idx += step
		if idx < 0 || idx >= len(p.Items) {
			return 0
		}
	}
	return 0
}

func (p *Picker) clampOffset() {
	rows := p.rows()
	if len(p.Items) <= rows {
		p.offset = 0
		return
	}
	if p.Sel < p.offset {
		p.offset = p.Sel
	}
	if p.Sel >= p.offset+rows {
		p.offset = p.Sel - rows + 1
	}
	if p.offset > len(p.Items)-rows {
		p.offset = len(p.Items) - rows
	}
	if p.offset < 0 {
		p.offset = 0
	}
}

// Update 处理按键。confirmed=true 表示用户按了回车确认当前项。
func (p *Picker) Update(msg tea.Msg) (confirmed bool) {
	if !p.Visible {
		return false
	}
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false
	}
	k := tea.Key(key)
	switch k.Code {
	case tea.KeyEsc:
		p.Close()
		return false
	case tea.KeyEnter:
		if it := p.Selected(); it != nil && !it.Disabled {
			return true
		}
		return false
	case tea.KeyUp:
		p.move(-1)
	case tea.KeyDown:
		p.move(1)
	case tea.KeyPgUp:
		for i := 0; i < p.rows(); i++ {
			p.move(-1)
		}
	case tea.KeyPgDown:
		for i := 0; i < p.rows(); i++ {
			p.move(1)
		}
	case tea.KeyHome:
		p.Sel = 0
		p.Sel = p.nextSelectable(0, 1)
		p.clampOffset()
	case tea.KeyEnd:
		p.Sel = len(p.Items) - 1
		p.Sel = p.nextSelectable(p.Sel, -1)
		p.clampOffset()
	}
	return false
}

// View 渲染标题行 + 可见列表 + 提示行。不可见时返回空串。
func (p *Picker) View() string {
	if !p.Visible || len(p.Items) == 0 {
		return ""
	}
	titleStyle := lipgloss.NewStyle().Bold(true)
	dimStyle := lipgloss.NewStyle().Faint(true)
	selStyle := lipgloss.NewStyle().Bold(true).Reverse(true)

	rows := p.rows()
	end := p.offset + rows
	if end > len(p.Items) {
		end = len(p.Items)
	}
	count := fmt.Sprintf(" %d/%d", p.Sel+1, len(p.Items))

	hint := p.Hint
	if hint == "" {
		hint = "↑↓ 选择 · Enter 确认 · Esc 取消"
	}

	var b strings.Builder
	if p.Title != "" {
		b.WriteString(" " + titleStyle.Render(p.Title) + dimStyle.Render(count+"  ·  "+hint) + "\n")
	}
	for i := p.offset; i < end; i++ {
		it := p.Items[i]
		mark := "  "
		if it.Current {
			mark = "▶ "
		}
		line := fmt.Sprintf("%s%s", mark, it.Title)
		if it.Desc != "" {
			line += "  " + it.Desc
		}
		// 不可选标记要在裁剪前预留位置，否则长描述会把标记整段吃掉。
		limit := p.Width - 2
		if it.Disabled {
			line = clip(line, limit-8) + "  ·未雇佣"
		} else {
			line = clip(line, limit)
		}
		if i == p.Sel {
			b.WriteString(selStyle.Render(line))
		} else if it.Disabled {
			b.WriteString(dimStyle.Render(line))
		} else {
			b.WriteString(line)
		}
		b.WriteString("\n")
	}
	if p.offset > 0 || end < len(p.Items) {
		b.WriteString(dimStyle.Render(fmt.Sprintf(" ↑↓ 滚动（%d-%d / %d）\n", p.offset+1, end, len(p.Items))))
	}
	if p.Title == "" {
		b.WriteString(dimStyle.Render(hint))
	}
	return b.String()
}

// 宽度工具统一收口在 style 包：面板与对话框必须用同一套列宽算法，
// 否则两处对中文行的宽度判断会不一致。
func clip(s string, width int) string { return style.Clip(s, width) }
