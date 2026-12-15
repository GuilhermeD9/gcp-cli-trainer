package tui

import "github.com/charmbracelet/lipgloss"

var (
	colorBlue   = lipgloss.Color("#4285F4")
	colorGreen  = lipgloss.Color("#34A853")
	colorYellow = lipgloss.Color("#FBBC05")
	colorRed    = lipgloss.Color("#EA4335")
	colorCyan   = lipgloss.Color("#38BDF8")
	colorWhite  = lipgloss.Color("#F8FAFC")
	colorMuted  = lipgloss.Color("#94A3B8")
	colorBorder = lipgloss.Color("#334155")
	colorBgCard = lipgloss.Color("#0F172A")

	titleBannerStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorWhite).
				Background(colorBlue).
				Padding(0, 2)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	sectionTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorCyan).
				MarginTop(1)

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(1, 2)

	activeCardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBlue).
			Padding(1, 2)

	successCardStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorGreen).
				Padding(1, 2)

	errorCardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorRed).
			Padding(1, 2)

	hintCardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorYellow).
			Padding(0, 2)

	menuItemStyle = lipgloss.NewStyle().
			PaddingLeft(2).
			Foreground(colorWhite)

	menuSelectedStyle = lipgloss.NewStyle().
				PaddingLeft(1).
				Bold(true).
				Foreground(colorWhite).
				Background(colorBlue)

	badgeBlue = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorWhite).
			Background(colorBlue).
			Padding(0, 1)

	badgeGreen = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBgCard).
			Background(colorGreen).
			Padding(0, 1)

	badgeYellow = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBgCard).
			Background(colorYellow).
			Padding(0, 1)

	badgeRed = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorWhite).
			Background(colorRed).
			Padding(0, 1)

	badgeMuted = lipgloss.NewStyle().
			Foreground(colorMuted).
			Border(lipgloss.NormalBorder(), false, false, false, false)

	codeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorCyan)

	promptSignStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorGreen)

	helpBarStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			MarginTop(1)

	okTextStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorGreen)

	errTextStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorRed)

	warnTextStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorYellow)
)
