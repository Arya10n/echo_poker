package main

import (
	"cmp"
	"fmt"
	"slices"
)

// GameState represents the current state of a poker round
type GameState int

const (
	Dealing GameState = iota
	PlayerTurn
	RoundOver
)

// RoundResult holds the outcome of a completed round
type RoundResult struct {
	HandScores  []int
	TotalScore  int
	TargetScore int
	Cleared     bool
}

// PlayResult holds the outcome of playing a hand
type PlayResult struct {
	Hand       Hand
	Score      int
	CardsDrawn int
}

// DiscardResult holds the outcome of discarding
type DiscardResult struct {
	Discarded int
	Drew      int
}

// Game represents a single game session
type Game struct {
	Deck         *Deck
	PlayerHand   []Card
	DiscardPile  []Card
	PlayedCards  []Card
	HandsPlayed  int
	MaxHands     int
	DiscardsUsed int
	MaxDiscards  int
	State        GameState
	CurrentRound int
	CurrentAct   int
	TargetScore  int
	CurrentScore int
	HandScores   []int
	LastResult   *RoundResult
}

// NewGame creates a new game with a fresh shuffled deck
func NewGame() *Game {
	game := &Game{
		Deck:         NewDeck(),
		PlayerHand:   make([]Card, 0, 8),
		DiscardPile:  make([]Card, 0),
		PlayedCards:  make([]Card, 0),
		HandsPlayed:  0,
		MaxHands:     3,
		DiscardsUsed: 0,
		MaxDiscards:  3,
		State:        Dealing,
		CurrentRound: 1,
		CurrentAct:   1,
		TargetScore:  300,
		CurrentScore: 0,
		HandScores:   make([]int, 0, 3),
	}
	game.Deck.Shuffle()
	return game
}

// StartRound begins a new round
func (g *Game) StartRound() {
	if len(g.DiscardPile) > 0 {
		g.Deck.Cards = append(g.Deck.Cards, g.DiscardPile...)
		g.Deck.Shuffle()
	}

	if g.Deck.Remaining() < 8 {
		freshDeck := NewDeck()
		freshDeck.Shuffle()
		g.Deck = freshDeck
		g.PlayedCards = make([]Card, 0)
	}

	g.PlayerHand = make([]Card, 0, 8)
	g.DiscardPile = make([]Card, 0)
	g.HandsPlayed = 0
	g.DiscardsUsed = 0
	g.CurrentScore = 0
	g.HandScores = make([]int, 0, 3)
	g.LastResult = nil
	g.State = Dealing
	g.DealCards(8)
	g.State = PlayerTurn
}

// DealCards deals n cards from the top of the deck to the player
func (g *Game) DealCards(n int) {
	if g.Deck.Remaining() < n {
		n = g.Deck.Remaining()
	}
	newCards := g.Deck.Draw(n)
	g.PlayerHand = append(g.PlayerHand, newCards...)
}

// DiscardCards removes selected cards and draws replacements
func (g *Game) DiscardCards(idx []int) (*DiscardResult, error) {
	if g.State != PlayerTurn {
		return nil, fmt.Errorf("cannot discard right now")
	}
	if g.DiscardsUsed >= g.MaxDiscards {
		return nil, fmt.Errorf("no discards remaining this round")
	}
	if len(idx) == 0 {
		return nil, fmt.Errorf("must select at least 1 card to discard")
	}
	if len(idx) > 5 {
		return nil, fmt.Errorf("can discard at most 5 cards at once")
	}

	sortedIdx := make([]int, len(idx))
	copy(sortedIdx, idx)
	slices.SortFunc(sortedIdx, func(a, b int) int {
		return cmp.Compare(b, a)
	})

	for _, i := range sortedIdx {
		if i < 0 || i >= len(g.PlayerHand) {
			return nil, fmt.Errorf("invalid card index: %d", i+1)
		}
	}

	for _, i := range sortedIdx {
		g.DiscardPile = append(g.DiscardPile, g.PlayerHand[i])
		g.PlayerHand = append(g.PlayerHand[:i], g.PlayerHand[i+1:]...)
	}

	newCards := g.Deck.Draw(len(idx))
	drew := len(newCards)
	if drew > 0 {
		g.PlayerHand = append(g.PlayerHand, newCards...)
	}

	g.DiscardsUsed++

	return &DiscardResult{Discarded: len(idx), Drew: drew}, nil
}

// PlayCards plays selected cards and scores them
func (g *Game) PlayCards(idx []int) (*PlayResult, error) {
	if g.State != PlayerTurn {
		return nil, fmt.Errorf("cannot play right now")
	}
	if g.HandsPlayed >= g.MaxHands {
		return nil, fmt.Errorf("no hands remaining this round")
	}
	if len(idx) == 0 {
		return nil, fmt.Errorf("must select at least 1 card to play")
	}
	if len(idx) > 5 {
		return nil, fmt.Errorf("can play at most 5 cards")
	}

	sortedIdx := make([]int, len(idx))
	copy(sortedIdx, idx)
	slices.SortFunc(sortedIdx, func(a, b int) int {
		return cmp.Compare(b, a)
	})

	for _, i := range sortedIdx {
		if i < 0 || i >= len(g.PlayerHand) {
			return nil, fmt.Errorf("invalid card index: %d", i+1)
		}
	}

	playedCards := make([]Card, len(idx))
	for i, idx := range sortedIdx {
		playedCards[i] = g.PlayerHand[idx]
		g.PlayerHand = append(g.PlayerHand[:idx], g.PlayerHand[idx+1:]...)
	}

	var hand Hand
	if len(playedCards) < 5 {
		hand = evaluatePartialHand(playedCards)
	} else {
		hand = EvaluateHand(playedCards)
	}

	score := g.CalculateScore(hand)

	g.PlayedCards = append(g.PlayedCards, playedCards...)
	g.CurrentScore += score
	g.HandsPlayed++
	g.HandScores = append(g.HandScores, score)

	cardsNeeded := 8 - len(g.PlayerHand)
	drew := 0
	if cardsNeeded > 0 && g.Deck.Remaining() > 0 {
		drawCount := cardsNeeded
		if g.Deck.Remaining() < drawCount {
			drawCount = g.Deck.Remaining()
		}
		g.DealCards(drawCount)
		drew = drawCount
	}

	if g.HandsPlayed >= g.MaxHands || g.CurrentScore >= g.TargetScore {
		g.endRound()
	}

	return &PlayResult{Hand: hand, Score: score, CardsDrawn: drew}, nil
}

// endRound finalises the round state (private — UI reads LastResult)
func (g *Game) endRound() {
	cleared := g.CurrentScore >= g.TargetScore
	g.LastResult = &RoundResult{
		HandScores:  append([]int(nil), g.HandScores...),
		TotalScore:  g.CurrentScore,
		TargetScore: g.TargetScore,
		Cleared:     cleared,
	}
	if cleared {
		g.TargetScore += 200
	}
	g.State = RoundOver
}

// CalculateScore computes the score for a hand
func (g *Game) CalculateScore(hand Hand) int {
	baseScores := map[HandType]int{
		HighCard:      5,
		OnePair:       10,
		TwoPair:       20,
		ThreeOfAKind:  30,
		Straight:      40,
		Flush:         50,
		FullHouse:     80,
		FourOfAKind:   120,
		StraightFlush: 200,
		RoyalFlush:    400,
	}

	base := baseScores[hand.Type]

	chipBonus := 0
	for _, card := range hand.Cards {
		chipBonus += int(card.Rank)
	}

	multiplier := 1
	if hand.Type >= Straight {
		multiplier = 2
	}
	if hand.Type >= FourOfAKind {
		multiplier = 3
	}
	if hand.Type == RoyalFlush {
		multiplier = 5
	}

	return (base + chipBonus) * multiplier
}

// IsRoundComplete checks if the round is over
func (g *Game) IsRoundComplete() bool {
	return g.State == RoundOver || g.HandsPlayed >= g.MaxHands
}

// CanDiscard checks if player can still discard
func (g *Game) CanDiscard() bool {
	return g.State == PlayerTurn && g.DiscardsUsed < g.MaxDiscards
}

// CanPlay checks if player can still play hands
func (g *Game) CanPlay() bool {
	return g.State == PlayerTurn && g.HandsPlayed < g.MaxHands
}

// BestHand returns the best evaluatable hand from the current player hand
func (g *Game) BestHand() *Hand {
	if len(g.PlayerHand) < 5 {
		return nil
	}
	h := EvaluateHand(g.PlayerHand)
	return &h
}
