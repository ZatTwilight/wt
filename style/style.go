package style

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Duskfox color palette - https://github.com/EdenEast/nightfox.nvim
var (
	// Base colors
	DuskBg            = lipgloss.Color("#232136") // background
	DuskFg            = lipgloss.Color("#e0def4") // foreground
	DuskSelBg         = lipgloss.Color("#433c59") // selection background
	DuskBlack         = lipgloss.Color("#393552") // palette 0
	DuskRed           = lipgloss.Color("#eb6f92") // palette 1
	DuskGreen         = lipgloss.Color("#a3be8c") // palette 2
	DuskYellow        = lipgloss.Color("#f6c177") // palette 3
	DuskBlue          = lipgloss.Color("#569fba") // palette 4
	DuskMagenta       = lipgloss.Color("#c4a7e7") // palette 5
	DuskCyan          = lipgloss.Color("#9ccfd8") // palette 6
	DuskWhite         = lipgloss.Color("#e0def4") // palette 7
	DuskBrightBlack   = lipgloss.Color("#47407d") // palette 8 (gray/dim)
	DuskBrightRed     = lipgloss.Color("#f083a2") // palette 9
	DuskBrightGreen   = lipgloss.Color("#b1d196") // palette 10
	DuskBrightYellow  = lipgloss.Color("#f9cb8c") // palette 11
	DuskBrightBlue    = lipgloss.Color("#65b1cd") // palette 12
	DuskBrightMagenta = lipgloss.Color("#ccb1ed") // palette 13
	DuskBrightCyan    = lipgloss.Color("#a6dae3") // palette 14
	DuskOrange        = lipgloss.Color("#ea9a97") // palette 16
)

// Pre-built styles using Duskfox palette
var (
	boldStyle = lipgloss.NewStyle().Bold(true)
	dimStyle  = lipgloss.NewStyle().Faint(true)

	greenStyle   = lipgloss.NewStyle().Foreground(DuskGreen)
	yellowStyle  = lipgloss.NewStyle().Foreground(DuskYellow)
	cyanStyle    = lipgloss.NewStyle().Foreground(DuskCyan)
	magentaStyle = lipgloss.NewStyle().Foreground(DuskMagenta)
	redStyle     = lipgloss.NewStyle().Foreground(DuskRed)
	grayStyle    = lipgloss.NewStyle().Foreground(DuskBrightBlack)
	whiteStyle   = lipgloss.NewStyle().Foreground(DuskWhite)
	blueStyle    = lipgloss.NewStyle().Foreground(DuskBlue)

	boldCyanStyle    = lipgloss.NewStyle().Bold(true).Foreground(DuskCyan)
	boldYellowStyle  = lipgloss.NewStyle().Bold(true).Foreground(DuskYellow)
	boldRedStyle     = lipgloss.NewStyle().Bold(true).Foreground(DuskRed)
	boldGreenStyle   = lipgloss.NewStyle().Bold(true).Foreground(DuskGreen)
	boldMagentaStyle = lipgloss.NewStyle().Bold(true).Foreground(DuskMagenta)
	boldWhiteStyle   = lipgloss.NewStyle().Bold(true).Foreground(DuskWhite)

	brightCyanStyle    = lipgloss.NewStyle().Foreground(DuskBrightCyan)
	brightYellowStyle  = lipgloss.NewStyle().Foreground(DuskBrightYellow)
	brightMagentaStyle = lipgloss.NewStyle().Foreground(DuskBrightMagenta)

	headerStyle    = lipgloss.NewStyle().Bold(true).Foreground(DuskCyan)
	sectionStyle   = lipgloss.NewStyle().Bold(true).Foreground(DuskYellow)
	separatorStyle = lipgloss.NewStyle().Foreground(DuskBrightBlack)
)

// Style functions
func Bold(s string) string { return boldStyle.Render(s) }
func Dim(s string) string  { return dimStyle.Render(s) }

func Red(s string) string     { return redStyle.Render(s) }
func Green(s string) string   { return greenStyle.Render(s) }
func Yellow(s string) string  { return yellowStyle.Render(s) }
func Blue(s string) string    { return blueStyle.Render(s) }
func Magenta(s string) string { return magentaStyle.Render(s) }
func Cyan(s string) string    { return cyanStyle.Render(s) }
func White(s string) string   { return whiteStyle.Render(s) }

func Gray(s string) string          { return grayStyle.Render(s) }
func BrightCyan(s string) string    { return brightCyanStyle.Render(s) }
func BrightYellow(s string) string  { return brightYellowStyle.Render(s) }
func BrightMagenta(s string) string { return brightMagentaStyle.Render(s) }

// Combinations
func BoldCyan(s string) string    { return boldCyanStyle.Render(s) }
func BoldYellow(s string) string  { return boldYellowStyle.Render(s) }
func BoldRed(s string) string     { return boldRedStyle.Render(s) }
func BoldGreen(s string) string   { return boldGreenStyle.Render(s) }
func BoldMagenta(s string) string { return boldMagentaStyle.Render(s) }
func BoldWhite(s string) string   { return boldWhiteStyle.Render(s) }

// Semantic styles (worktree/branch specific)
func WorktreeIcon(s string) string { return greenStyle.Render(s) }
func BranchIcon(s string) string   { return yellowStyle.Render(s) }
func CreateIcon(s string) string   { return magentaStyle.Render(s) }
func Header(s string) string       { return headerStyle.Render(s) }
func Section(s string) string      { return sectionStyle.Render(s) }
func Separator(s string) string    { return separatorStyle.Render(s) }

// Width returns the visible width of a styled string (ignores ANSI codes)
func Width(s string) int {
	return lipgloss.Width(s)
}

// PadRight pads a styled string so it occupies exactly `width` visible columns
func PadRight(s string, width int) string {
	return lipgloss.NewStyle().Width(width).Render(s)
}

// Truncate shortens a string to fit within `maxWidth` visible columns, adding "…" if truncated
func Truncate(s string, maxWidth int) string {
	if Width(s) <= maxWidth {
		return s
	}
	// Account for the ellipsis width
	ellipsis := "…"
	ellipsisWidth := Width(ellipsis)
	targetWidth := maxWidth - ellipsisWidth
	if targetWidth <= 0 {
		return ellipsis
	}

	// Strip ANSI to measure, then rebuild with truncation
	stripped := Strip(s)
	if len(stripped) <= targetWidth {
		return s
	}

	// Find the byte position to truncate at
	truncated := stripped[:targetWidth]
	return truncated + ellipsis
}

// FormatName combines Truncate + PadRight for consistent display columns
func FormatName(s string, width int) string {
	truncated := Truncate(s, width)
	return PadRight(truncated, width)
}

// Strip removes all ANSI escape codes
func Strip(s string) string {
	var result strings.Builder
	i := 0
	for i < len(s) {
		if i+1 < len(s) && s[i] == '\033' && s[i+1] == '[' {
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
	out := result.String()
	for _, icon := range []string{IconTree, IconBolt, IconPlus, IconFolder, IconTrash, IconCheck, IconCross} {
		out = strings.ReplaceAll(out, icon, "")
	}
	return out
}

// Icons
const (
	IconTree   = " "         // Nerd Font tree
	IconBolt   = " "         // ⚡
	IconPlus   = "\u2795"     // ➕
	IconFolder = "\U0001F5C2" // 🗂
	IconTrash  = "\U0001F5D1" // 🗑
	IconCheck  = "\u2713"     // ✓
	IconCross  = "\u2717"     // ✗
)
