package style

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Color constants (lipgloss colors)
var (
	colRed        = lipgloss.Color("1")
	colGreen      = lipgloss.Color("2")
	colYellow     = lipgloss.Color("3")
	colBlue       = lipgloss.Color("4")
	colMagenta    = lipgloss.Color("5")
	colCyan       = lipgloss.Color("6")
	colGray       = lipgloss.Color("8")
	colBrightCyan = lipgloss.Color("14")
)

// Pre-built styles
var (
	boldStyle        = lipgloss.NewStyle().Bold(true)
	dimStyle         = lipgloss.NewStyle().Faint(true)
	greenStyle       = lipgloss.NewStyle().Foreground(colGreen)
	yellowStyle      = lipgloss.NewStyle().Foreground(colYellow)
	cyanStyle        = lipgloss.NewStyle().Foreground(colCyan)
	magentaStyle     = lipgloss.NewStyle().Foreground(colMagenta)
	grayStyle        = lipgloss.NewStyle().Foreground(colGray)
	redStyle         = lipgloss.NewStyle().Foreground(colRed)
	blueStyle        = lipgloss.NewStyle().Foreground(colBlue)
	boldCyanStyle    = lipgloss.NewStyle().Bold(true).Foreground(colCyan)
	boldYellowStyle  = lipgloss.NewStyle().Bold(true).Foreground(colYellow)
	boldRedStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("9"))
	boldGreenStyle   = lipgloss.NewStyle().Bold(true).Foreground(colGreen)
	boldMagentaStyle = lipgloss.NewStyle().Bold(true).Foreground(colMagenta)
	brightCyanStyle  = lipgloss.NewStyle().Foreground(colBrightCyan)
	faintStyle       = lipgloss.NewStyle().Faint(true)
)

// Style functions
func Bold(s string) string        { return boldStyle.Render(s) }
func Dim(s string) string         { return dimStyle.Render(s) }
func Green(s string) string       { return greenStyle.Render(s) }
func Yellow(s string) string      { return yellowStyle.Render(s) }
func Cyan(s string) string        { return cyanStyle.Render(s) }
func Magenta(s string) string     { return magentaStyle.Render(s) }
func Gray(s string) string        { return grayStyle.Render(s) }
func BoldCyan(s string) string    { return boldCyanStyle.Render(s) }
func BoldYellow(s string) string  { return boldYellowStyle.Render(s) }
func BoldRed(s string) string     { return boldRedStyle.Render(s) }
func BoldGreen(s string) string   { return boldGreenStyle.Render(s) }
func BoldMagenta(s string) string { return boldMagentaStyle.Render(s) }
func BrightCyan(s string) string  { return brightCyanStyle.Render(s) }

// Width returns the visible width of a styled string (ignores ANSI codes)
func Width(s string) int {
	return lipgloss.Width(s)
}

// PadRight pads a styled string so it occupies exactly `width` visible columns
func PadRight(s string, width int) string {
	return lipgloss.NewStyle().Width(width).Render(s)
}

// Strip removes all ANSI escape codes
func Strip(s string) string {
	var result strings.Builder
	i := 0
	for i < len(s) {
		if i+1 < len(s) && s[i] == '\033' && s[i+1] == '[' {
			// Skip CSI sequence: ESC [ (params) letter
			j := i + 2
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == ';' || s[j] == '?') {
				j++
			}
			if j < len(s) && ((s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z')) {
				i = j + 1
				continue
			}
		}
		result.WriteByte(s[i])
		i++
	}
	cur := result.String()
	for _, icon := range []string{IconTree, IconBolt, IconPlus, IconFolder, IconTrash, IconCheck, IconCross} {
		cur = strings.ReplaceAll(cur, icon, "")
	}
	return cur
}

// Icons
const (
	IconTree   = " " // 🌳
	IconBolt   = "\u26A1"     // ⚡
	IconPlus   = "\u2795"     // ➕
	IconFolder = "\U0001F5C2" // 🗂
	IconTrash  = "\U0001F5D1" // 🗑
	IconCheck  = "\u2713"     // ✓
	IconCross  = "\u2717"     // ✗
)
