package main

// import (
// 	"fmt"
// 	"strings"
// )

// // GameState represents the current state of a poker round
// type GameState int

// const (
// 	Dealing GameState = iota
// 	PlayerTurn
// 	RoundOver
// )

// // Game represents a single game session
// type Game struct {
// 	Deck         *Deck
// 	PlayerHand   []Card
// 	DiscardPile  []Card // Cards discarded this round (return to deck later)
// 	PlayedCards  []Card // Cards played this round (removed from game)
// 	HandsPlayed  int
// 	MaxHands     int
// 	DiscardsUsed int
// 	MaxDiscards  int
// 	State        GameState
// 	CurrentRound int
// 	CurrentAct   int
// 	TargetScore  int
// 	CurrentScore int
// 	HandScores   []int // Track scores for each hand played
// }

// // NewGame creates a new game with a fresh shuffled deck
// func NewGame() *Game {
// 	game := &Game{
// 		Deck:         NewDeck(),
// 		PlayerHand:   make([]Card, 0, 8),
// 		DiscardPile:  make([]Card, 0),
// 		PlayedCards:  make([]Card, 0),
// 		HandsPlayed:  0,
// 		MaxHands:     3,
// 		DiscardsUsed: 0,
// 		MaxDiscards:  3,
// 		State:        Dealing,
// 		CurrentRound: 1,
// 		CurrentAct:   1,
// 		TargetScore:  300,
// 		CurrentScore: 0,
// 		HandScores:   make([]int, 0, 3),
// 	}

// 	// Shuffle the deck
// 	game.Deck.Shuffle()
// 	return game
// }

// // StartRound begins a new round
// func (g *Game) StartRound() {
// 	fmt.Println("\n═══════════════════════════════════════")
// 	fmt.Printf("🎯 Act %d - Round %d\n", g.CurrentAct, g.CurrentRound)
// 	fmt.Printf("Target Score: %d\n", g.TargetScore)
// 	fmt.Printf("Hands to play: %d | Discards: %d\n", g.MaxHands, g.MaxDiscards)
// 	fmt.Println("═══════════════════════════════════════")

// 	// Return discard pile to deck (they're only gone for one round)
// 	if len(g.DiscardPile) > 0 {
// 		g.Deck.Cards = append(g.Deck.Cards, g.DiscardPile...)
// 		g.Deck.Shuffle()
// 		fmt.Printf("♻️  Returning %d discarded cards to deck\n", len(g.DiscardPile))
// 	}

// 	// Check if deck needs reshuffling
// 	if g.Deck.Remaining() < 8 {
// 		fmt.Println("♻️  Deck running low - reshuffling with played cards...")
// 		// In a real game, played cards would be permanently gone
// 		// For now, let's reshuffle everything
// 		freshDeck := NewDeck()
// 		freshDeck.Shuffle()
// 		g.Deck = freshDeck
// 		g.PlayedCards = make([]Card, 0)
// 	}

// 	// Reset round state
// 	g.PlayerHand = make([]Card, 0, 8)
// 	g.DiscardPile = make([]Card, 0)
// 	g.HandsPlayed = 0
// 	g.DiscardsUsed = 0
// 	g.CurrentScore = 0
// 	g.HandScores = make([]int, 0, 3)

// 	// Deal 8 cards
// 	g.State = Dealing
// 	g.DealCards(8)

// 	// Ready for player input
// 	g.State = PlayerTurn
// }

// // DealCards deals n cards from the deck to the player
// func (g *Game) DealCards(n int) error {
// 	if g.Deck.Remaining() < n {
// 		return fmt.Errorf("not enough cards in deck (need %d, have %d)", n, g.Deck.Remaining())
// 	}

// 	newCards := g.Deck.Draw(n)
// 	g.PlayerHand = append(g.PlayerHand, newCards...)
// 	return nil
// }

// // DisplayStatus shows current game state
// func (g *Game) DisplayStatus() {
// 	fmt.Println("\n" + strings.Repeat("─", 40))
// 	fmt.Printf("🎯 Target: %d | Current Score: %d/%d\n",
// 		g.TargetScore, g.CurrentScore, g.TargetScore)
// 	fmt.Printf("🃏 Hands played: %d/%d | Discards used: %d/%d\n",
// 		g.HandsPlayed, g.MaxHands, g.DiscardsUsed, g.MaxDiscards)
// 	fmt.Printf("📦 Deck: %d cards | Discard pile: %d cards\n",
// 		g.Deck.Remaining(), len(g.DiscardPile))
// 	fmt.Println(strings.Repeat("─", 40))

// 	fmt.Println("\nYour Hand:")
// 	for i, card := range g.PlayerHand {
// 		fmt.Printf("  [%d] %s\n", i+1, card)
// 	}

// 	// Show hand evaluation hint
// 	bestHand := EvaluateHand(g.PlayerHand)
// 	fmt.Printf("\n💡 Best possible: %s (play your best 1-5 cards)\n", bestHand.Type)
// }

// // DiscardCards removes up to 5 cards from hand
// func (g *Game) DiscardCards(indices []int) error {
// 	if g.State != PlayerTurn {
// 		return fmt.Errorf("cannot discard right now")
// 	}

// 	if g.DiscardsUsed >= g.MaxDiscards {
// 		return fmt.Errorf("no discards remaining this round")
// 	}

// 	if len(indices) == 0 {
// 		return fmt.Errorf("must select at least 1 card to discard")
// 	}

// 	if len(indices) > 5 {
// 		return fmt.Errorf("can discard at most 5 cards at once")
// 	}

// 	if len(indices) > len(g.PlayerHand) {
// 		return fmt.Errorf("cannot discard more cards than you have")
// 	}

// 	// Sort indices in descending order to avoid index shifting
// 	sortedIndices := make([]int, len(indices))
// 	copy(sortedIndices, indices)
// 	sortDescending(sortedIndices)

// 	// Validate all indices
// 	for _, idx := range sortedIndices {
// 		if idx < 0 || idx >= len(g.PlayerHand) {
// 			return fmt.Errorf("invalid card index: %d (hand has %d cards)",
// 				idx+1, len(g.PlayerHand))
// 		}
// 	}

// 	// Check if enough cards in deck to replace
// 	if g.Deck.Remaining() < len(indices) {
// 		return fmt.Errorf("not enough cards in deck to draw replacements")
// 	}

// 	// Move cards to discard pile (they'll return to deck next round)
// 	for _, idx := range sortedIndices {
// 		g.DiscardPile = append(g.DiscardPile, g.PlayerHand[idx])
// 		g.PlayerHand = append(g.PlayerHand[:idx], g.PlayerHand[idx+1:]...)
// 	}

// 	// Draw replacement cards
// 	newCards := g.Deck.Draw(len(indices))
// 	g.PlayerHand = append(g.PlayerHand, newCards...)

// 	g.DiscardsUsed++

// 	fmt.Printf("✅ Discarded %d cards and drew %d new ones.\n",
// 		len(indices), len(indices))

// 	return nil
// }

// // PlayCards plays selected cards and scores them
// func (g *Game) PlayCards(indices []int) (Hand, int, error) {
// 	if g.State != PlayerTurn {
// 		return Hand{}, 0, fmt.Errorf("cannot play right now")
// 	}

// 	if g.HandsPlayed >= g.MaxHands {
// 		return Hand{}, 0, fmt.Errorf("no hands remaining this round")
// 	}

// 	if len(indices) == 0 {
// 		return Hand{}, 0, fmt.Errorf("must select at least 1 card to play")
// 	}

// 	if len(indices) > 5 {
// 		return Hand{}, 0, fmt.Errorf("can play at most 5 cards")
// 	}

// 	// Sort indices descending
// 	sortedIndices := make([]int, len(indices))
// 	copy(sortedIndices, indices)
// 	sortDescending(sortedIndices)

// 	// Validate indices
// 	for _, idx := range sortedIndices {
// 		if idx < 0 || idx >= len(g.PlayerHand) {
// 			return Hand{}, 0, fmt.Errorf("invalid card index: %d", idx+1)
// 		}
// 	}

// 	// Extract played cards from hand
// 	playedCards := make([]Card, len(indices))
// 	for i, idx := range sortedIndices {
// 		playedCards[i] = g.PlayerHand[idx]
// 		// Remove from hand
// 		g.PlayerHand = append(g.PlayerHand[:idx], g.PlayerHand[idx+1:]...)
// 	}

// 	// Evaluate the played hand
// 	// If less than 5 cards, we need special handling
// 	var hand Hand
// 	if len(playedCards) < 5 {
// 		hand = evaluatePartialHand(playedCards)
// 	} else {
// 		hand = EvaluateHand(playedCards)
// 	}

// 	// Calculate score
// 	score := g.CalculateScore(hand)

// 	// Track played cards
// 	g.PlayedCards = append(g.PlayedCards, playedCards...)

// 	// Update game state
// 	g.CurrentScore += score
// 	g.HandsPlayed++
// 	g.HandScores = append(g.HandScores, score)

// 	fmt.Printf("\n🎮 Played: ")
// 	for _, card := range playedCards {
// 		fmt.Printf("%s ", card)
// 	}
// 	fmt.Printf("\n📊 Hand: %s | Score: %d\n", hand.Type, score)

// 	// Auto-draw cards to fill hand back to 8 (if deck has cards)
// 	cardsNeeded := 8 - len(g.PlayerHand)
// 	if cardsNeeded > 0 && g.Deck.Remaining() > 0 {
// 		drawCount := cardsNeeded
// 		if g.Deck.Remaining() < drawCount {
// 			drawCount = g.Deck.Remaining()
// 		}
// 		g.DealCards(drawCount)
// 		fmt.Printf("🃏 Drew %d cards to refill hand.\n", drawCount)
// 	}

// 	// Check if round is complete
// 	if g.HandsPlayed >= g.MaxHands {
// 		g.EndRound()
// 	}

// 	return hand, score, nil
// }

// // evaluatePartialHand handles hands with less than 5 cards
// func evaluatePartialHand(playedCards []Card) Hand {
// 	if len(playedCards) == 0 {
// 		return Hand{Type: HighCard, Cards: playedCards, Score: 0}
// 	}

// 	// Sort by rank
// 	sorted := make([]Card, len(playedCards))
// 	copy(sorted, playedCards)
// 	sortByRank(sorted)

// 	// Check for pair, three of kind, etc. based on card count
// 	counts := countRanks(sorted)

// 	// Find the best combination in the partial hand
// 	for rank, count := range counts {
// 		if count == 4 {
// 			// Four of a kind from 4 cards
// 			var cards []Card
// 			for _, card := range sorted {
// 				if card.Rank == rank {
// 					cards = append(cards, card)
// 				}
// 			}
// 			return Hand{Type: FourOfAKind, Cards: cards, Score: calculateScore(FourOfAKind, cards, nil)}
// 		}
// 		if count == 3 {
// 			// Three of a kind
// 			var cards []Card
// 			for _, card := range sorted {
// 				if card.Rank == rank {
// 					cards = append(cards, card)
// 				}
// 			}
// 			return Hand{Type: ThreeOfAKind, Cards: cards, Score: calculateScore(ThreeOfAKind, cards, nil)}
// 		}
// 		if count == 2 && len(playedCards) >= 4 {
// 			// Could be two pair - check for another pair
// 			for rank2, count2 := range counts {
// 				if rank2 != rank && count2 == 2 {
// 					var cards []Card
// 					for _, card := range sorted {
// 						if card.Rank == rank || card.Rank == rank2 {
// 							cards = append(cards, card)
// 						}
// 					}
// 					return Hand{Type: TwoPair, Cards: cards, Score: calculateScore(TwoPair, cards, nil)}
// 				}
// 			}
// 		}
// 		if count == 2 {
// 			// One pair
// 			var cards []Card
// 			for _, card := range sorted {
// 				if card.Rank == rank {
// 					cards = append(cards, card)
// 				}
// 			}
// 			// Add highest kicker if available
// 			for _, card := range sorted {
// 				if card.Rank != rank {
// 					cards = append(cards, card)
// 					break
// 				}
// 			}
// 			return Hand{Type: OnePair, Cards: cards, Score: calculateScore(OnePair, cards, nil)}
// 		}
// 	}

// 	// High card - just use the cards as is
// 	return Hand{Type: HighCard, Cards: sorted, Score: calculateScore(HighCard, sorted, nil)}
// }

// // CalculateScore computes the score for a hand
// func (g *Game) CalculateScore(hand Hand) int {
// 	baseScores := map[HandType]int{
// 		HighCard:      5,
// 		OnePair:       10,
// 		TwoPair:       20,
// 		ThreeOfAKind:  30,
// 		Straight:      40,
// 		Flush:         50,
// 		FullHouse:     80,
// 		FourOfAKind:   120,
// 		StraightFlush: 200,
// 		RoyalFlush:    400,
// 	}

// 	base := baseScores[hand.Type]

// 	// Add card values as chips
// 	chipBonus := 0
// 	for _, card := range hand.Cards {
// 		chipBonus += int(card.Rank)
// 	}

// 	// Multiplier based on hand type
// 	multiplier := 1
// 	if hand.Type >= Straight {
// 		multiplier = 2
// 	}
// 	if hand.Type >= FourOfAKind {
// 		multiplier = 3
// 	}
// 	if hand.Type == RoyalFlush {
// 		multiplier = 5
// 	}

// 	return (base + chipBonus) * multiplier
// }

// // EndRound finishes the current round
// func (g *Game) EndRound() {
// 	g.State = RoundOver

// 	fmt.Println("\n" + strings.Repeat("═", 40))
// 	fmt.Println("           ROUND SUMMARY")
// 	fmt.Println(strings.Repeat("═", 40))
// 	fmt.Printf("Hands played: %d\n", len(g.HandScores))
// 	for i, score := range g.HandScores {
// 		fmt.Printf("  Hand %d: %d points\n", i+1, score)
// 	}
// 	fmt.Printf("Total Score: %d\n", g.CurrentScore)
// 	fmt.Printf("Target: %d\n", g.TargetScore)

// 	if g.CurrentScore >= g.TargetScore {
// 		fmt.Println("\n✅ ROUND CLEARED!")
// 		g.TargetScore += 200 // Increase difficulty
// 	} else {
// 		fmt.Println("\n❌ ROUND FAILED!")
// 	}
// 	fmt.Println(strings.Repeat("═", 40))
// }

// // IsRoundComplete checks if the round is over
// func (g *Game) IsRoundComplete() bool {
// 	return g.State == RoundOver || g.HandsPlayed >= g.MaxHands
// }

// // CanDiscard checks if player can still discard
// func (g *Game) CanDiscard() bool {
// 	return g.State == PlayerTurn && g.DiscardsUsed < g.MaxDiscards
// }

// // CanPlay checks if player can still play hands
// func (g *Game) CanPlay() bool {
// 	return g.State == PlayerTurn && g.HandsPlayed < g.MaxHands
// }

// // sortDescending sorts a slice of ints in descending order
// func sortDescending(s []int) {
// 	for i := 0; i < len(s); i++ {
// 		for j := i + 1; j < len(s); j++ {
// 			if s[i] < s[j] {
// 				s[i], s[j] = s[j], s[i]
// 			}
// 		}
// 	}
// }
