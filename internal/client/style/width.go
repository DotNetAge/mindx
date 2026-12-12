package style

import "strings"

// 终端宽度计算与裁剪：CJK 与全角字符占两列，按 rune 数或字节数算都会
// 低估行宽，导致终端把一行折成两行，界面行数超屏后整屏被顶乱。

// RuneWidth 返回字符占用的终端列数（东亚宽字符 2 列，其余 1 列）。
func RuneWidth(r rune) int {
	switch {
	case r == 0:
		return 0
	case r < 32:
		return 0
	case r < 127:
		return 1
	}
	switch {
	case r >= 0x1100 && r <= 0x115F, // Hangul Jamo
		r >= 0x2E80 && r <= 0xA4CF, // CJK 部首、假名、汉字、注音等
		r >= 0xAC00 && r <= 0xD7A3, // Hangul 音节
		r >= 0xF900 && r <= 0xFAFF, // CJK 兼容汉字
		r >= 0xFE30 && r <= 0xFE6F, // CJK 兼容形式
		r >= 0xFF00 && r <= 0xFF60, // 全角 ASCII
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x1F300 && r <= 0x1FAFF, // emoji
		r >= 0x20000 && r <= 0x3FFFD:
		return 2
	}
	return 1
}

// Width 返回字符串在终端里占用的列数。
func Width(s string) int {
	w := 0
	for _, r := range s {
		w += RuneWidth(r)
	}
	return w
}

// Clip 按显示宽度裁剪到 width 列，超出部分以省略号收尾。
func Clip(s string, width int) string {
	if width <= 0 {
		return s
	}
	if Width(s) <= width {
		return s
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		w := RuneWidth(r)
		if used+w > width-1 {
			b.WriteString("…")
			return b.String()
		}
		b.WriteRune(r)
		used += w
	}
	return b.String()
}
