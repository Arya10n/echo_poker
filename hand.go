package main

// HandType represents the rank of a poker hand
type HandType int

const (
	HighCard HandType = iota + 1
	OnePair
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
	RoyalFlush
)

func (ht HandType) String() string {
	names := map[HandType]string{
		HighCard:      "High Card",
		OnePair:       "One Pair",
		TwoPair:       "Two Pair",
		ThreeOfAKind:  "Three of a Kind",
		Straight:      "Straight",
		Flush:         "Flush",
		FullHouse:     "Full House",
		FourOfAKind:   "Four of a Kind",
		StraightFlush: "Straight Flush",
		RoyalFlush:    "Royal Flush",
	}

	if name, ok := names[ht]; ok {
		return name
	}
	return "Unkown"
}

// Hand represents an evaluated poker hand
type Hand struct {
	Type  HandType
	Cards []Card
	Score int
}

// Compare return positive if h wins, negative if other wins and 0 if tie
func (h Hand) Compare(other Hand) int {
	return h.Score - other.Score
}

// EvaluateHand evaluates a poker hand
func EvaluateHand(cards []Card) Hand {
	if len(cards) < 5 {
		return Hand{Type: HighCard, Cards: cards}
	}

	if len(cards) == 5 {
		return evaluate5Cards(cards)
	}

	// For more than 5 cards, try all combos
	bestHand := Hand{Type: HighCard, Score: -1}

	// Genereate all 5-card combos
	combinations := generateCombinations(cards, 5)

	for _, combo := range combinations {
		hand := evaluate5Cards(combo)
		if hand.Score > bestHand.Score {
			bestHand = hand
		}
	}

	return bestHand
}

// evaluate5Cards evaluates exactly 5 cards
func evaluate5Cards(cards []Card) Hand {
	// Sort cards by rank
	sorted := make([]Card, len(cards))
	copy(sorted, cards)
	sortByRank(sorted)

	// Check hand types from best to worst
	if hand, ok := checkRoyalFlush(sorted); ok {
		return hand
	}

	if hand, ok := checkStraightFlush(sorted); ok {
		return hand
	}

	if hand, ok := checkFourOfAKind(sorted); ok {
		return hand
	}

	if hand, ok := checkFullHouse(sorted); ok {
		return hand
	}

	if hand, ok := checkFlush(sorted); ok {
		return hand
	}

	if hand, ok := checkStraight(sorted); ok {
		return hand
	}

	if hand, ok := checkThreeOfAKind(sorted); ok {
		return hand
	}

	if hand, ok := checkTwoPair(sorted); ok {
		return hand
	}

	if hand, ok := checkOnePair(sorted); ok {
		return hand
	}

	return Hand{Type: HighCard, Cards: cards}
}

// evaluatePartialHand handles hands with less than 5 cards
func evaluatePartialHand(playedCards []Card) Hand {
	if len(playedCards) == 0 {
		return Hand{Type: HighCard, Cards: playedCards, Score: 0}
	}

	sorted := make([]Card, len(playedCards))
	copy(sorted, playedCards)
	sortByRank(sorted)
	counts := countRanks(sorted)

	for rank, count := range counts {
		if count == 4 {
			var cards []Card
			for _, card := range sorted {
				if card.Rank == rank {
					cards = append(cards, card)
				}
			}
			return Hand{Type: FourOfAKind, Cards: cards, Score: calculateScore(FourOfAKind, cards, nil)}
		}
		if count == 3 {
			var cards []Card
			for _, card := range sorted {
				if card.Rank == rank {
					cards = append(cards, card)
				}
			}
			return Hand{Type: ThreeOfAKind, Cards: cards, Score: calculateScore(ThreeOfAKind, cards, nil)}
		}
		if count == 2 && len(playedCards) >= 4 {
			for rank2, count2 := range counts {
				if rank2 != rank && count2 == 2 {
					var cards []Card
					for _, card := range sorted {
						if card.Rank == rank || card.Rank == rank2 {
							cards = append(cards, card)
						}
					}
					return Hand{Type: TwoPair, Cards: cards, Score: calculateScore(TwoPair, cards, nil)}
				}
			}
		}
		if count == 2 {
			var cards []Card
			for _, card := range sorted {
				if card.Rank == rank {
					cards = append(cards, card)
				}
			}
			return Hand{Type: OnePair, Cards: cards, Score: calculateScore(OnePair, cards, nil)}
		}
	}

	return Hand{Type: HighCard, Cards: sorted, Score: calculateScore(HighCard, playedCards, nil)}
}

// sortByRank sorts cards by rank
func sortByRank(cards []Card) {
	// Simple bubble sort
	for i := 0; i < len(cards)-1; i++ {
		for j := 0; j < len(cards)-1; j++ {
			if cards[j].Rank < cards[j+1].Rank {
				cards[j], cards[j+1] = cards[j+1], cards[j]
			}
		}
	}
}

// generateCombinations generates all combinations of n cards from the slice
func generateCombinations(cards []Card, n int) [][]Card {
	var result [][]Card
	var current []Card

	var backtrack func(start int)
	backtrack = func(start int) {
		// Found a valid combination
		if len(current) == n {
			combo := make([]Card, n)
			copy(combo, current)
			result = append(result, combo)
			return
		}

		// No more cards to choose from
		if start >= len(cards) {
			return
		}

		// Include each remaining card as the next element
		for i := start; i < len(cards); i++ {
			// Include cards[i]
			current = append(current, cards[i])
			// Move to next position
			backtrack(i + 1)
			// Backtrack (exclude cards[i])
			current = current[:len(current)-1]
		}
	}

	backtrack(0)
	return result
}

// calculateScore creates a numerical score
func calculateScore(handType HandType, cards []Card, kickers []Rank) int {
	score := int(handType) * 10 // Base score from hand type
	multiplier := 1000
	for _, card := range cards {
		score += int(card.Rank) * multiplier
		multiplier /= 10
	}

	return score
}
