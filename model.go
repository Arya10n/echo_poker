package main

import (
	"fmt"
	"image/color"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// ─────────────────────────────────────────────
//  View states
// ─────────────────────────────────────────────

// ViewState represents the current view of the game
type ViewState int

const (
	ViewWelcome ViewState = iota
	ViewGame
	ViewDeck
	ViewRoundOver
	ViewGameOver
)

// ─────────────────────────────────────────────
//  Flash message
// ─────────────────────────────────────────────

// flashKind represents the kind of flash message
type flashKind int

const (
	flashNone flashKind = iota
	flashSuccess
	flashError
	flashInfo
)

type flash struct {
	text string
	kind flashKind
}

// Sorting constants
const (
	SortNatural = iota
	SortRank
	SortSuit
)

// ─────────────────────────────────────────────
//  Model
// ─────────────────────────────────────────────

// Model represents the entire model of the game
type Model struct {
	game          *Game
	selectedCards map[int]bool
	viewState     ViewState
	flash         flash
	lastPlay      *PlayResult
	width         int
	height        int
	sortMode      int
}

func NewModel() Model {
	return Model{
		game:          NewGame(),
		selectedCards: make(map[int]bool),
		viewState:     ViewWelcome,
		sortMode:      SortNatural,
	}
}

func (m Model) Init() tea.Cmd { return nil }

// ─────────────────────────────────────────────
//  Update
// ─────────────────────────────────────────────

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyPressMsg:
		switch m.viewState {
		case ViewWelcome:
			return m.handleWelcome(msg)
		case ViewGame:
			return m.handleGame(msg)
		case ViewDeck:
			return m.handleViewDeck(msg)
		case ViewRoundOver:
			return m.handleRoundOver(msg)
		case ViewGameOver:
			return m.handleGameOver()
		}
	}
	return m, nil
}

// ─────────────────────────────────────────────
//  Input handlers
// ─────────────────────────────────────────────

// handleWelcome handles input for the welcome view
func (m Model) handleWelcome(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", " ":
		m.game.StartRound()
		m.viewState = ViewGame
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

// handleGame handles input for the game view
func (m Model) handleGame(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.flash = flash{}
	m.lastPlay = nil

	switch msg.String() {

	// Card selection: keys 1-8
	case "1", "2", "3", "4", "5", "6", "7", "8":
		visualIdx := int(msg.String()[0] - '1')
		actualIdx := m.getActualIndex(visualIdx)

		if actualIdx < len(m.game.PlayerHand) {
			if m.selectedCards[actualIdx] {
				delete(m.selectedCards, actualIdx)
			} else if len(m.selectedCards) < 5 {
				m.selectedCards[actualIdx] = true
			} else {
				m.flash = flash{"Can only select up to 5 cards", flashError}
			}
		}

	// Play hand
	case "p", "P":
		if len(m.selectedCards) == 0 {
			m.flash = flash{"Select at least 1 card to play", flashError}
			break
		}
		if !m.game.CanPlay() {
			m.flash = flash{"No play hands remaining!", flashError}
			break
		}
		result, err := m.game.PlayCards(m.getSelectedIndices())
		if err != nil {
			m.flash = flash{err.Error(), flashError}
		} else {
			m.lastPlay = result
			m.flash = flash{
				fmt.Sprintf("%s  +%d pts", result.Hand.Type, result.Score),
				flashSuccess,
			}
			m.selectedCards = make(map[int]bool)
			if m.game.IsRoundComplete() {
				m.viewState = ViewRoundOver
			}
		}

	// Discard
	case "d", "D":
		if len(m.selectedCards) == 0 {
			m.flash = flash{"Select cards to discard", flashError}
			break
		}
		if !m.game.CanDiscard() {
			m.flash = flash{"No discards remaining!", flashError}
			break
		}
		result, err := m.game.DiscardCards(m.getSelectedIndices())
		if err != nil {
			m.flash = flash{err.Error(), flashError}
		} else {
			m.flash = flash{
				fmt.Sprintf("Discarded %d  ·  Drew %d", result.Discarded, result.Drew),
				flashInfo,
			}
			m.selectedCards = make(map[int]bool)
		}

	// Clear selection
	case "c", "C":
		m.selectedCards = make(map[int]bool)
		m.flash = flash{"Selection cleared", flashInfo}

	// View deck
	case "v", "V":
		m.viewState = ViewDeck

	// Sort Mode
	case "s", "S":
		m.sortMode = (m.sortMode + 1) % 3

		var modeName string
		switch m.sortMode {
		case SortNatural:
			modeName = "Natural order"
		case SortRank:
			modeName = "By Rank (Ace high)"
		case SortSuit:
			modeName = "By Suit"
		}
		m.flash = flash{fmt.Sprintf("Sort: %s", modeName), flashInfo}

	// Select all (up to 5)
	case "a", "A":
		m.selectedCards = make(map[int]bool)
		for i := range m.game.PlayerHand {
			if len(m.selectedCards) >= 5 {
				break
			}
			m.selectedCards[i] = true
		}

	case "esc", "ctrl+c":
		return m, tea.Quit
	}

	return m, nil
}

// handleViewDeck handles input for the deck view
func (m Model) handleViewDeck(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "v", "V":
		m.viewState = ViewGame
	case "esc", "ctrl+c":
		m.viewState = ViewGame
		return m, nil
	}
	return m, nil
}

// handleRoundOver handles input for the round over view
func (m Model) handleRoundOver(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", " ":
		if m.game.CurrentRound >= 2 {
			m.viewState = ViewGameOver
		} else {
			m.game.CurrentRound++
			m.game.StartRound()
			m.selectedCards = make(map[int]bool)
			m.flash = flash{}
			m.viewState = ViewGame
		}
	case "q", "ctrl+c", "esc":
		return m, tea.Quit
	}
	return m, nil
}

// handleGameOver handles input for the game over view
func (m Model) handleGameOver() (tea.Model, tea.Cmd) {
	return m, tea.Quit
}

// ─────────────────────────────────────────────
//  View dispatch
// ─────────────────────────────────────────────

func (m Model) View() tea.View {
	var content string
	switch m.viewState {
	case ViewWelcome:
		content = m.viewWelcome()
	case ViewGame:
		content = m.viewGame()
	case ViewDeck:
		content = m.viewDeck()
	case ViewRoundOver:
		content = m.viewRoundOver()
	case ViewGameOver:
		content = m.viewGameOver()
	default:
		content = "Unknown state"
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

// ─────────────────────────────────────────────
//  Welcome screen
// ─────────────────────────────────────────────

func (m Model) viewWelcome() string {
	w := m.safeWidth()

	logo := strings.Join([]string{
		logoLine("  ████████╗ ██████╗██╗  ██╗ ██████╗     ██████╗  ██████╗ ██╗  ██╗███████╗██████╗  "),
		logoLine("  ██╔════╝██╔════╝██║  ██║██╔═══██╗    ██╔══██╗██╔═══██╗██║ ██╔╝██╔════╝██╔══██╗ "),
		logoLine("  █████╗  ██║     ███████║██║   ██║    ██████╔╝██║   ██║█████╔╝ █████╗  ██████╔╝ "),
		logoLine("  ██╔══╝  ██║     ██╔══██║██║   ██║    ██╔═══╝ ██║   ██║██╔═██╗ ██╔══╝  ██╔══██╗ "),
		logoLine("  ███████╗╚██████╗██║  ██║╚██████╔╝    ██║     ╚██████╔╝██║  ██╗███████╗██║  ██║ "),
		logoLine("  ╚══════╝ ╚═════╝╚═╝  ╚═╝ ╚═════╝     ╚═╝      ╚═════╝ ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝ "),
	}, "\n")

	subtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#a78bfa")).
		Italic(true).
		Align(lipgloss.Center).
		Width(w).
		Render("Your Past Hands Are Hunting You")

	divider := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#374151")).
		Align(lipgloss.Center).
		Width(w).
		Render(strings.Repeat("─", min(60, w-4)))

	rulesBox := lipgloss.NewStyle().
		Border(lipgloss.BlockBorder()).
		BorderForeground(lipgloss.Color("#4b5563")).
		Padding(1, 3).
		Width(min(64, w-4)).
		Render(lipgloss.JoinVertical(lipgloss.Left,
			accent("🃏 How to Play"),
			dimText("  8 cards dealt · 3 play hands · 3 discards per round"),
			dimText("  Play 1-5 cards to score poker hands"),
			dimText("  Reach the target score to clear the round"),
			"",
			accent("🎮 Controls"),
			dimText("  1-8   Select / deselect cards"),
			dimText("  P     Play selected cards"),
			dimText("  D     Discard selected cards"),
			dimText("  A     Select all (up to 5)"),
			dimText("  C     Clear selection"),
			dimText("  Esc   Quit"),
		))

	prompt := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#10b981")).
		Align(lipgloss.Center).
		Width(w).
		Render("▶  Press ENTER to begin  ·  Q to quit")

	content := lipgloss.JoinVertical(lipgloss.Center,
		"",
		logo,
		"",
		subtitle,
		"",
		divider,
		"",
		rulesBox,
		"",
		prompt,
		"",
	)

	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(
			m.width,
			m.height,
			lipgloss.Center,
			lipgloss.Center,
			content,
		)
	}

	return content
}

// Helper logo function
func logoLine(s string) string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7c3aed")).
		Bold(true).
		Render(s)
}

// ─────────────────────────────────────────────
//  Game screen
// ─────────────────────────────────────────────

// viewGame renders the main game screen
func (m Model) viewGame() string {
	w := m.safeWidth()

	headerTitle := m.renderHeaderTitle()
	header := m.renderHeader()
	cardRow := m.renderCards(w)
	infoPanel := m.renderInfoPanel(w)
	controls := m.renderControls(w)
	flashBar := m.renderFlash(w)

	content := lipgloss.JoinVertical(lipgloss.Left,
		headerTitle,
		header,
		cardRow,
		infoPanel,
		controls,
		flashBar,
	)

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}

// renderHeaderTitle renders the header title
func (m Model) renderHeaderTitle() string {
	logo := strings.Join([]string{
		logoLine("  ████████╗ ██████╗██╗  ██╗ ██████╗     ██████╗  ██████╗ ██╗  ██╗███████╗██████╗  "),
		logoLine("  ██╔════╝██╔════╝██║  ██║██╔═══██╗    ██╔══██╗██╔═══██╗██║ ██╔╝██╔════╝██╔══██╗ "),
		logoLine("  █████╗  ██║     ███████║██║   ██║    ██████╔╝██║   ██║█████╔╝ █████╗  ██████╔╝ "),
		logoLine("  ██╔══╝  ██║     ██╔══██║██║   ██║    ██╔═══╝ ██║   ██║██╔═██╗ ██╔══╝  ██╔══██╗ "),
		logoLine("  ███████╗╚██████╗██║  ██║╚██████╔╝    ██║     ╚██████╔╝██║  ██╗███████╗██║  ██║ "),
		logoLine("  ╚══════╝ ╚═════╝╚═╝  ╚═╝ ╚═════╝     ╚═╝      ╚═════╝ ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝ "),
	}, "\n")

	panelStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("#7c3aed")).
		Background(lipgloss.Color("#1e1b4b")).
		Foreground(lipgloss.Color("#f59e0b")).
		Padding(1, 2).
		Bold(true)

	content := panelStyle.Render(logo)

	return lipgloss.NewStyle().
		Width(m.width).
		Align(lipgloss.Center).
		PaddingTop(1).
		PaddingBottom(1).
		Render(content)
}

// renderHeader renders the game header
func (m Model) renderHeader() string {
	g := m.game

	width := m.width - 6
	if width > 80 {
		width = 80
	}

	// Score Component
	pct := float64(g.CurrentScore) / float64(g.TargetScore)
	scoreColor := "#ef4444"
	if pct >= 1.0 {
		scoreColor = "#10b981"
	} else if pct >= 0.6 {
		scoreColor = "#f59e0b"
	}

	scoreStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(scoreColor)).
		Bold(true).
		Underline(true)

	scoreBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#4f46e5")).
		Padding(0, 3).
		Width(width / 2).
		Align(lipgloss.Center).
		Render(fmt.Sprintf("GOAL: %s", scoreStyle.Render(fmt.Sprintf("%d / %d", g.CurrentScore, g.TargetScore))))

	// Stats Component (Hands, Discards, Deck)
	handsLeft := g.MaxHands - g.HandsPlayed
	discardsLeft := g.MaxDiscards - g.DiscardsUsed

	labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#6366f1")).Bold(true)
	valStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#f8fafc"))

	statsContent := lipgloss.JoinVertical(lipgloss.Left,
		fmt.Sprintf("%s %s", labelStyle.Render("HANDS:   "), renderPips(handsLeft, g.MaxHands, "♠", "#a855f7", "#334155")),
		fmt.Sprintf("%s %s", labelStyle.Render("DISCARDS:"), renderPips(discardsLeft, g.MaxDiscards, "↺", "#06b6d4", "#334155")),
		fmt.Sprintf("%s %s", labelStyle.Render("DECK:    "), valStyle.Render(fmt.Sprintf("%d cards remaining", g.Deck.Remaining()))),
	)

	statsBox := lipgloss.NewStyle().
		Padding(1, 2).
		Render(statsContent)

	topRow := lipgloss.JoinHorizontal(lipgloss.Center, scoreBox, statsBox)

	headerContainer := lipgloss.NewStyle().
		Border(lipgloss.BlockBorder()). // Top and Bottom only
		BorderForeground(lipgloss.Color("#312e81")).
		Width(width).
		Align(lipgloss.Center).
		Render(topRow)

	return lipgloss.NewStyle().
		Width(m.width).
		Align(lipgloss.Center).
		PaddingTop(1).
		Render(headerContainer)
}

// renderPips renders filled/empty pips for hands/discards remaining
func renderPips(remaining, total int, symbol, activeColor, inactiveColor string) string {
	var sb strings.Builder
	for i := range total {
		if i < remaining {
			sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(activeColor)).Render(symbol + " "))
		} else {
			sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(inactiveColor)).Render(symbol + " "))
		}
	}
	return sb.String()
}

// renderCards renders the cards in the player's hand
func (m Model) renderCards(w int) string {
	g := m.game
	if len(g.PlayerHand) == 0 {
		return center(w, dimText("No cards in hand"))
	}

	// Get sorted hand for display
	handToRender := m.getSortedHand()

	// Determine highlighted cards (best hand)
	highlighted := map[int]bool{}
	best := g.BestHand()
	if best != nil {
		for i, card := range g.PlayerHand {
			for _, c := range best.Cards {
				if card == c {
					highlighted[i] = true
				}
			}
		}
	}

	// Render each card
	var cardCols []string
	for visualIdx, card := range handToRender {
		actualIdx := m.getActualIndex(visualIdx)

		isSelected := m.selectedCards[actualIdx]
		isHighlighted := highlighted[actualIdx]

		cardView := RenderCard(card, isSelected, isHighlighted)
		label := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6b7280")).
			Align(lipgloss.Center).
			Width(lipgloss.Width(cardView)).
			Render(fmt.Sprintf("[%d]", visualIdx+1))
		cardCols = append(cardCols,
			lipgloss.JoinVertical(lipgloss.Center, label, cardView))
	}

	row := lipgloss.JoinHorizontal(lipgloss.Top, cardCols...)
	return lipgloss.NewStyle().
		Padding(1, 0).
		Width(w).
		Align(lipgloss.Center).
		Render(row)
}

// renderInfoPanel renders the info panel
func (m Model) renderInfoPanel(w int) string {
	g := m.game

	purple := lipgloss.Color("#7F77DD")
	purpleBg := lipgloss.Color("#EEEDFE")
	purpleFg := lipgloss.Color("#3C3489")
	amber := lipgloss.Color("#EF9F27")
	amberBg := lipgloss.Color("#FAEEDA")
	amberFg := lipgloss.Color("#633806")
	teal := lipgloss.Color("#5DCAA5")
	muted := lipgloss.Color("#6b7280")
	dim := lipgloss.Color("#9ca3af")

	badge := func(text string, fg, bg color.Color) string {
		return lipgloss.NewStyle().
			Foreground(fg).Background(bg).
			Padding(0, 1).
			Render(text)
	}

	panelStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#312e81")).
		Padding(1, 3).
		MarginBottom(2).
		Background(lipgloss.Color("#0f172a"))

	var rows []string

	// Row 1: Selected cards
	if len(m.selectedCards) > 0 {
		selectedIcon := lipgloss.NewStyle().Foreground(purple).Render("◈")
		selectedLabel := lipgloss.NewStyle().Foreground(dim).Render(" SELECTED ")
		selectedBadge := badge(fmt.Sprintf("%d/5", len(m.selectedCards)), purpleFg, purpleBg)
		selectedRow := lipgloss.JoinHorizontal(lipgloss.Center,
			selectedIcon, selectedLabel, selectedBadge,
		)
		rows = append(rows, selectedRow, "")
	}

	// Row 2: Best hand
	if best := g.BestHand(); best != nil {
		est := g.CalculateScore(*best)
		bestIcon := lipgloss.NewStyle().Foreground(amber).Render("★")
		bestLabel := lipgloss.NewStyle().Foreground(dim).Render(" BEST ")
		bestBadge := badge(fmt.Sprintf("%s", best.Type), amberFg, amberBg)
		pts := lipgloss.NewStyle().Foreground(muted).Render(fmt.Sprintf(" ~%d pts", est))
		bestRow := lipgloss.JoinHorizontal(lipgloss.Center,
			bestIcon, bestLabel, bestBadge, " ", pts,
		)
		rows = append(rows, bestRow, "")
	}

	// Row 3: History
	if len(g.HandScores) > 0 {
		historyIcon := lipgloss.NewStyle().Foreground(teal).Render("◎")
		historyLabel := lipgloss.NewStyle().Foreground(dim).Render(" HISTORY ")
		best := 0
		for _, s := range g.HandScores {
			if s > best {
				best = s
			}
		}
		var scores []string
		for i, s := range g.HandScores {
			scoreStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#f3f4f6"))
			if s == best {
				scoreStyle = scoreStyle.Bold(true)
			}
			scores = append(scores, fmt.Sprintf("H%d:%s", i+1, scoreStyle.Render(fmt.Sprintf("%d", s))))
		}
		historyRow := lipgloss.JoinHorizontal(lipgloss.Center,
			historyIcon, historyLabel, strings.Join(scores, " · "),
		)
		rows = append(rows, historyRow, "")
	}

	if len(rows) == 0 {
		return ""
	}

	// Trim trailing blank line
	if rows[len(rows)-1] == "" {
		rows = rows[:len(rows)-1]
	}

	content := strings.Join(rows, "\n")

	return lipgloss.Place(
		w,
		lipgloss.Height(content),
		lipgloss.Center,
		lipgloss.Top,
		panelStyle.Render(content),
	)
}

// renderControls renders the game controls
func (m Model) renderControls(w int) string {
	g := m.game

	playBtn := renderBtn("P  Play", g.CanPlay(), "#2563eb")
	discardBtn := renderBtn("D  Discard", g.CanDiscard(), "#dc2626")
	clearBtn := renderBtn("C  Clear", true, "#4b5563")
	showDeckBtn := renderBtn("V  Deck", true, "#7c3aed")
	quitBtn := renderBtn("Esc  Quit", true, "#ea580c")
	sortBtn := renderBtn("S  Sort", true, "#10b981")

	row := lipgloss.JoinHorizontal(lipgloss.Center,
		playBtn, "  ", discardBtn, " ", showDeckBtn, " ", sortBtn, "  ", clearBtn, " ", quitBtn,
	)

	return lipgloss.NewStyle().
		Width(w).
		Align(lipgloss.Center).
		Padding(0, 0, 1, 0).
		Render(row)
}

// renderFlash renders the flash message
func (m Model) renderFlash(w int) string {
	if m.flash.text == "" {
		return ""
	}

	var style lipgloss.Style
	var icon string
	switch m.flash.kind {
	case flashSuccess:
		style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#10b981"))
		icon = "✔"
	case flashError:
		style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#ef4444"))
		icon = "✗"
	case flashInfo:
		style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#3b82f6"))
		icon = "ⓘ"
	default:
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("#60a5fa"))
		icon = "·"
	}

	return lipgloss.NewStyle().Width(w).Align(lipgloss.Center).
		Render(style.Render(icon + "  " + m.flash.text))
}

// ─────────────────────────────────────────────
//  View-Deck screen
// ─────────────────────────────────────────────

// viewDeck renders the deck screen
func (m Model) viewDeck() string {
	w := m.safeWidth()
	content := m.renderDeck(w)
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}

// renderDeck renders the deck
func (m Model) renderDeck(w int) string {
	game := m.game
	deck := game.Deck.Cards

	type cardKey struct {
		suit Suit
		rank Rank
	}

	deckMap := make(map[cardKey]bool)
	for _, card := range deck {
		deckMap[cardKey{suit: card.Suit, rank: card.Rank}] = true
	}

	rankOrder := []Rank{Ace, King, Queen, Jack, Ten, Nine, Eight, Seven, Six, Five, Four, Three, Two}

	// Suit colors
	suitColors := map[Suit]string{
		Hearts:   "#f87171",
		Diamonds: "#fb923c",
		Clubs:    "#94a3b8",
		Spades:   "#cbd5e1",
	}
	suitSymbols := map[Suit]string{
		Hearts: "❤︎", Diamonds: "♦", Clubs: "♣", Spades: "♠",
	}

	suitOrder := []Suit{Spades, Hearts, Clubs, Diamonds}

	// Measure a real card
	sampleCard := RenderCard(Card{Suit: Spades, Rank: Ace}, false, false)
	cardW := lipgloss.Width(sampleCard)
	cardH := lipgloss.Height(sampleCard)

	// Ghost placeholder
	ghostStyle := lipgloss.NewStyle().
		Width(cardW).Height(cardH).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#374151")).
		Foreground(lipgloss.Color("#4b5563")).
		Align(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Render("")

	// Gutter for suit label
	gutterW := 4

	var rows []string

	for _, suit := range suitOrder {
		col := suitColors[suit]
		sym := suitSymbols[suit]

		// Suit label
		suitLabel := lipgloss.NewStyle().
			Foreground(lipgloss.Color(col)).
			Bold(true).
			Width(gutterW).
			Height(cardH + 2).
			AlignVertical(lipgloss.Center).
			Align(lipgloss.Center).
			Render(sym)

		var cells []string
		cells = append(cells, suitLabel)

		for _, rank := range rankOrder {
			key := cardKey{suit: suit, rank: rank}
			if deckMap[key] {
				cells = append(cells, RenderCard(Card{Suit: suit, Rank: rank}, false, false))
			} else {
				cells = append(cells, ghostStyle)
			}
		}

		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cells...))
	}

	deckGrid := lipgloss.JoinVertical(lipgloss.Left, rows...)

	// Simple header
	remaining := len(deck)
	header := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#a78bfa")).
		Bold(true).
		Render(fmt.Sprintf("Deck · %d/52 cards remaining", remaining))

	// Simple footer
	footer := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6b7280")).
		Render("Press 'v' to return")

	// Panel without background
	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#312e81")).
		Padding(1, 2).
		Render(lipgloss.JoinVertical(lipgloss.Center,
			header,
			"",
			deckGrid,
			"",
			footer,
		))

	return lipgloss.Place(w, lipgloss.Height(panel), lipgloss.Center, lipgloss.Top, panel)
}

// ─────────────────────────────────────────────
//  Round-over screen
// ─────────────────────────────────────────────

// viewRoundOver renders the round-over screen
func (m Model) viewRoundOver() string {
	w := m.safeWidth()
	g := m.game
	res := g.LastResult
	if res == nil {
		return "..."
	}

	cleared := res.Cleared
	var headerStyle lipgloss.Style
	var headerText string
	if cleared {
		headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#10b981"))
		headerText = "✅  ROUND CLEARED!"
	} else {
		headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#ef4444"))
		headerText = "✗  ROUND FAILED"
	}

	var rows []string
	rows = append(rows, headerStyle.Render(headerText))
	rows = append(rows, "")
	rows = append(rows,
		lipgloss.NewStyle().Foreground(lipgloss.Color("#d1d5db")).
			Render(fmt.Sprintf("Total: %d / %d", res.TotalScore, res.TargetScore)))
	rows = append(rows, "")

	for i, s := range res.HandScores {
		color := "#9ca3af"
		if s == maxInt(res.HandScores) {
			color = "#fbbf24"
		}
		rows = append(rows,
			lipgloss.NewStyle().Foreground(lipgloss.Color(color)).
				Render(fmt.Sprintf("  Hand %d:  %d pts", i+1, s)))
	}

	rows = append(rows, "")
	rows = append(rows,
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#a78bfa")).
			Render("Press ENTER to continue  ·  Q to quit"))

	box := lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("#4c1d95")).
		Padding(2, 4).
		Render(lipgloss.JoinVertical(lipgloss.Center, rows...))

	return lipgloss.Place(w, m.safeHeight(), lipgloss.Center, lipgloss.Center, box)
}

// ─────────────────────────────────────────────
//  Game-over screen
// ─────────────────────────────────────────────

// viewGameOver renders the game-over screen
func (m Model) viewGameOver() string {
	w := m.safeWidth()
	h := m.safeHeight()

	content := lipgloss.JoinVertical(lipgloss.Center,
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7c3aed")).
			Render("╔══════════════════════╗"),
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7c3aed")).
			Render("║    🎉  GAME OVER!    ║"),
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7c3aed")).
			Render("╚══════════════════════╝"),
		"",
		lipgloss.NewStyle().Foreground(lipgloss.Color("#a78bfa")).Italic(true).
			Render("Your Echoes will remember this..."),
		"",
		dimText("Press any key to exit"),
	)

	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, content)
}

// ─────────────────────────────────────────────
//  Helpers
// ─────────────────────────────────────────────

func (m Model) safeWidth() int {
	if m.width > 0 {
		return m.width
	}
	return 100
}

func (m Model) safeHeight() int {
	if m.height > 0 {
		return m.height
	}
	return 40
}

func center(w int, s string) string {
	return lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(s)
}

func accent(s string) string {
	return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#a78bfa")).Render(s)
}

func dimText(s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#6b7280")).Render(s)
}

func (m Model) getSelectedIndices() []int {
	indices := make([]int, 0, len(m.selectedCards))
	for idx := range m.selectedCards {
		indices = append(indices, idx)
	}
	return indices
}

func maxInt(vals []int) int {
	m := vals[0]
	for _, v := range vals[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

// suitValue returns numeric value for suit sorting
func suitValue(s Suit) int {
	switch s {
	case Spades:
		return 4
	case Hearts:
		return 3
	case Clubs:
		return 2
	case Diamonds:
		return 1
	default:
		return 0
	}
}

// getSortedHand returns a sorted copy of the player's hand based on current sort mode
func (m Model) getSortedHand() []Card {
	hand := m.game.PlayerHand

	sorted := make([]Card, len(hand))
	copy(sorted, hand)

	switch m.sortMode {
	case SortRank:
		// Sort by rank, then suit for ties
		sort.Slice(sorted, func(i, j int) bool {
			if sorted[i].Rank != sorted[j].Rank {
				return sorted[i].Rank > sorted[j].Rank
			}
			return suitValue(sorted[i].Suit) > suitValue(sorted[j].Suit)
		})
	case SortSuit:
		// Sort by suit, then rank within suit
		sort.Slice(sorted, func(i, j int) bool {
			if sorted[i].Suit != sorted[j].Suit {
				return suitValue(sorted[i].Suit) > suitValue(sorted[j].Suit)
			}
			return sorted[i].Rank > sorted[j].Rank
		})
	}

	return sorted
}

// getActualIndex maps a visual position to the actual index in PlayerHand
func (m Model) getActualIndex(visualPos int) int {
	if m.sortMode == SortNatural {
		return visualPos
	}

	sortedHand := m.getSortedHand()
	if visualPos >= len(sortedHand) {
		return visualPos
	}

	targetCard := sortedHand[visualPos]

	// Find this card in the original hand(PlayerHand)
	for i, card := range m.game.PlayerHand {
		if card.Suit == targetCard.Suit && card.Rank == targetCard.Rank {
			return i
		}
	}

	return visualPos
}
