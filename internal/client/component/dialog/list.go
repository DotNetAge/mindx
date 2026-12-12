package dialog

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/DotNetAge/mindx/internal/client/style"
	"github.com/DotNetAge/mindx/internal/i18n"
)

type ListDialog struct {
	Visible     bool
	Title       string
	Items       []string
	SearchLabel string

	search textinput.Model
	cursor int
	offset int
	filter string
	width  int
	height int
}

func NewListDialog(title string) *ListDialog {
	ti := textinput.New()
	ti.Placeholder = "Search"

	s := textinput.DefaultDarkStyles()
	s.Focused.Prompt = lipgloss.NewStyle().Foreground(style.ThemePurple)
	s.Focused.Text = style.WhiteStyle
	ti.SetStyles(s)
	ti.Focus()

	return &ListDialog{
		Title:       title,
		SearchLabel: "Search",
		search:      ti,
	}
}

func (d *ListDialog) SetItems(items []string) {
	d.Items = items
	d.cursor = 0
	d.offset = 0
	d.filter = ""
	d.search.SetValue("")
	d.Visible = true
}

func (d *ListDialog) filteredItems() []string {
	if d.filter == "" {
		return d.Items
	}
	var result []string
	for _, item := range d.Items {
		if strings.Contains(strings.ToLower(item), strings.ToLower(d.filter)) {
			result = append(result, item)
		}
	}
	return result
}

func (d *ListDialog) Update(msg any) (*ListDialog, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		d.width = m.Width
		d.height = m.Height
		if d.Visible {
			d.search.SetWidth(dialogWidth(d.width) - 6)
		}
		return d, nil

	case tea.KeyPressMsg:
		if !d.Visible {
			return d, nil
		}
		key := tea.Key(m)
		switch key.Code {
		case tea.KeyEsc:
			d.Visible = false
			return d, func() tea.Msg {
				return ListDialogResult{Cancelled: true}
			}
		case tea.KeyEnter:
			filtered := d.filteredItems()
			if len(filtered) > 0 && d.cursor < len(filtered) {
				selected := filtered[d.cursor]
				d.Visible = false
				return d, func() tea.Msg {
					return ListDialogResult{
						Index:     d.findOriginalIndex(selected),
						Value:     selected,
						Cancelled: false,
					}
				}
			}
			return d, nil
		case tea.KeyUp:
			filtered := d.filteredItems()
			if len(filtered) > 0 {
				d.cursor--
				if d.cursor < 0 {
					d.cursor = len(filtered) - 1
				}
			}
			return d, nil
		case tea.KeyDown:
			filtered := d.filteredItems()
			if len(filtered) > 0 {
				d.cursor++
				if d.cursor >= len(filtered) {
					d.cursor = 0
				}
			}
			return d, nil
		default:
			newSearch, searchCmd := d.search.Update(msg)
			d.search = newSearch
			d.filter = d.search.Value()
			d.cursor = 0
			return d, searchCmd
		}

	case tea.PasteMsg:
		if !d.Visible {
			return d, nil
		}
		newSearch, searchCmd := d.search.Update(msg)
		d.search = newSearch
		d.filter = d.search.Value()
		d.cursor = 0
		return d, searchCmd
	}
	return d, nil
}

func (d *ListDialog) findOriginalIndex(value string) int {
	for i, item := range d.Items {
		if item == value {
			return i
		}
	}
	return -1
}

func (d *ListDialog) View() string {
	if !d.Visible || len(d.Items) == 0 {
		return ""
	}

	w := dialogWidth(d.width)
	innerW := d.innerWidth()

	titleLine := style.BoldWhite.Render("  " + d.Title)
	escHint := style.DimStyle.Render("esc")
	spacer := innerW - lipgloss.Width(titleLine) - lipgloss.Width(escHint)
	if spacer < 1 {
		spacer = 1
	}
	titleRow := lipgloss.JoinHorizontal(lipgloss.Left,
		titleLine,
		lipgloss.NewStyle().Width(spacer).Render(""),
		escHint,
	)

	searchView := d.search.View()

	filtered := d.filteredItems()
	listContent := d.renderList(filtered)

	body := lipgloss.JoinVertical(lipgloss.Left,
		"", titleRow, "",
		searchView, "",
		listContent,
	)

	return dialogBorder.Width(w).Render(body)
}

func (d *ListDialog) renderList(items []string) string {
	if len(items) == 0 {
		return style.DimStyle.Render("  (" + i18n.T("dialog.list.no.match") + ")")
	}

	var lines []string
	total := len(items)
	rows := d.maxRows()
	if d.cursor < d.offset {
		d.offset = d.cursor
	}
	if d.cursor >= d.offset+rows {
		d.offset = d.cursor - rows + 1
	}
	maxOffset := total - rows
	if maxOffset < 0 {
		maxOffset = 0
	}
	if d.offset > maxOffset {
		d.offset = maxOffset
	}
	end := d.offset + rows
	if end > total {
		end = total
	}

	// 行宽必须按显示宽度裁剪：模型名这类长串一旦折行，多出的行会把整屏顶乱。
	// 可用列数要扣掉边框(2)与内边距(4)，剩下的再让出 "  ● " 四列。
	textW := d.innerWidth() - 4
	for i := d.offset; i < end; i++ {
		item := style.Clip(items[i], textW)
		var cursor string
		var label string
		if i == d.cursor {
			cursor = style.PurpleStyle.Render("●")
			label = style.WhiteStyle.Render(item)
		} else {
			cursor = " "
			label = style.GrayStyle.Render(item)
		}
		line := fmt.Sprintf("  %s %s", cursor, label)
		lines = append(lines, line)
	}
	if total > rows {
		lines = append(lines, style.DimStyle.Render(fmt.Sprintf("  ↑↓ 滚动（%d-%d / %d）", d.offset+1, end, total)))
	}
	return strings.Join(lines, "\n")
}

// maxRows 是列表窗口能占的行数。对话框固定开销（边框 2 + 空行 2 +
// 标题 1 + 搜索 1 + 空行 2）之外全部留给候选行，再多也不超过终端。
func (d *ListDialog) maxRows() int {
	if d.height <= 0 {
		return 10
	}
	// 固定开销之外再留一行空白，否则提示行会顶到边框上。
	rows := d.height - 9
	if rows < 3 {
		rows = 3
	}
	if rows > 10 {
		rows = 10
	}
	return rows
}

// innerWidth 是对话框内容区实际可写列数：外框宽度先扣掉边框两列与
// 左右内边距四列，超算会让标题行折行、把高度预算全部打乱。
func (d *ListDialog) innerWidth() int {
	w := dialogWidth(d.width) - 6
	if w < 10 {
		w = 10
	}
	return w
}

type ListDialogResult struct {
	Index     int
	Value     string
	Cancelled bool
}

func dialogWidth(termWidth int) int {
	w := termWidth - 8
	if w < 40 {
		w = 40
	}
	if w > 56 {
		w = 56
	}
	return w
}
