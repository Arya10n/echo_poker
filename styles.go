package main

import (
	"charm.land/lipgloss/v2"
)

// ─────────────────────────────────────────────
//  Color palette
// ─────────────────────────────────────────────

const (
	colorPurple      = "#7c3aed"
	colorPurpleLight = "#a78bfa"
	colorPurpleDark  = "#4c1d95"
	colorPurpleBg    = "#1e1b4b"

	colorGreen     = "#10b981"
	colorGreenDark = "#065f46"

	colorRed   = "#ef4444"
	colorAmber = "#f59e0b"
	colorCyan  = "#06b6d4"
	colorBlue  = "#60a5fa"

	colorGray900 = "#0f172a"
	colorGray800 = "#1f2937"
	colorGray700 = "#374151"
	colorGray500 = "#6b7280"
	colorGray300 = "#d1d5db"
	colorGray100 = "#f3f4f6"

	// Card suit colors
	colorHeartRed   = "#f87171"
	colorDiamondRed = "#fb923c"
	colorClubBlack  = "#94a3b8"
	colorSpadeBlack = "#cbd5e1"
)

// ─────────────────────────────────────────────
//  Shared styles
// ─────────────────────────────────────────────

var (
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(colorPurple)).
			Background(lipgloss.Color(colorGray800)).
			Padding(1, 2).
			MarginBottom(1).
			Align(lipgloss.Center)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorPurpleLight)).
			Italic(true).
			Align(lipgloss.Center)

	// Cards
	CardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(colorGray100)).
			Background(lipgloss.Color(colorGray100)).
			Padding(0, 1).
			Margin(0, 1).
			Height(5).
			Width(9).
			Align(lipgloss.Center)

	SelectedCardStyle = lipgloss.NewStyle().
				Border(lipgloss.ThickBorder()).
				BorderForeground(lipgloss.Color(colorPurple)).
				Background(lipgloss.Color(colorGray300)).
				Padding(0, 1).
				Margin(0, 1).
				Height(5).
				Width(9).
				Align(lipgloss.Center).
				Bold(true)

	HighlightCardStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color(colorGreen)).
				Background(lipgloss.Color(colorGray100)).
				Padding(0, 1).
				Margin(0, 1).
				Height(5).
				Width(9).
				Align(lipgloss.Center)

	// Text
	InfoStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color(colorGray500))
	ScoreStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colorGreen))
	DangerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colorRed))
	AccentStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colorPurpleLight))

	// Buttons
	ButtonStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(colorGray100)).
			Background(lipgloss.Color(colorPurple)).
			Padding(0, 3)

	DisabledButtonStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(colorGray500)).
				Background(lipgloss.Color(colorGray800)).
				Padding(0, 3)
)

// ─────────────────────────────────────────────
//  Card rendering
// ─────────────────────────────────────────────

type suitMeta struct {
	symbol string
	color  string
}

var suitData = map[Suit]suitMeta{
	Hearts:   {"❤︎", "#dc2626"},
	Diamonds: {"♦", "#dc2626"},
	Clubs:    {"♣", "#1f2937"},
	Spades:   {"♠", "#1f2937"},
}

var rankNames = map[Rank]string{
	Two: "2", Three: "3", Four: "4", Five: "5",
	Six: "6", Seven: "7", Eight: "8", Nine: "9",
	Ten: "10", Jack: "J", Queen: "Q", King: "K", Ace: "A",
}

// RenderCard renders a styled card with rank, suit, and selection state.
func RenderCard(card Card, selected, highlighted bool) string {
	meta := suitData[card.Suit]

	rankStr := lipgloss.NewStyle().
		Foreground(lipgloss.Color(meta.color)).
		Bold(true).
		Render(rankNames[card.Rank])

	suitStr := lipgloss.NewStyle().
		Foreground(lipgloss.Color(meta.color)).
		Bold(true).
		Render(meta.symbol)

	// Join content
	inner := lipgloss.JoinVertical(lipgloss.Center, rankStr, suitStr)

	// Card height is 5, content height is 2 lines
	paddedInner := lipgloss.NewStyle().
		PaddingTop(1).
		PaddingBottom(1).
		Render(inner)

	switch {
	case selected:
		return SelectedCardStyle.Render(paddedInner)
	case highlighted:
		return HighlightCardStyle.Render(paddedInner)
	default:
		return CardStyle.Render(paddedInner)
	}
}

// renderBtn renders a styled button with label and active state
func renderBtn(label string, active bool, color string) string {
	if active {
		return lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#f3f4f6")).
			Background(lipgloss.Color(color)).
			Padding(0, 3).
			Render(label)
	}
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#4b5563")).
		Background(lipgloss.Color("#1f2937")).
		Padding(0, 3).
		Render(label)
}
