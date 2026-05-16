package main

// ─────────────────────────────────────────────
//  Hand Checkers
// ─────────────────────────────────────────────

// checkRoyalFlush checks if the hand is a royal flush
func checkRoyalFlush(cards []Card) (Hand, bool) {
	// Must be same suit
	if !isFlush(cards) {
		return Hand{}, false
	}

	// Must contain A, K, Q, J, 10
	ranks := make(map[Rank]bool)
	for _, card := range cards {
		ranks[card.Rank] = true
	}

	if ranks[Ace] && ranks[King] && ranks[Queen] && ranks[Jack] && ranks[Ten] {
		return Hand{
			Type:  RoyalFlush,
			Cards: cards,
			Score: calculateScore(RoyalFlush, cards, nil),
		}, true
	}

	return Hand{}, false
}

// checkStraightFlush checks if the hand is a straight flush
func checkStraightFlush(cards []Card) (Hand, bool) {
	// Must be same suit
	if !isFlush(cards) {
		return Hand{}, false
	}

	// Check straight
	if isStraight(cards) {
		// But not royal flush
		if cards[0].Rank == Ace && cards[1].Rank == King {
			return Hand{}, false
		}
		return Hand{
			Type:  StraightFlush,
			Cards: cards,
			Score: calculateScore(StraightFlush, cards, nil),
		}, true
	}

	// Circular check (A-2-3-4-5)
	if cards[0].Rank == Ace && cards[1].Rank == Five && cards[2].Rank == Four && cards[3].Rank == Three && cards[4].Rank == Two {
		// ace low
		wheelCards := []Card{cards[1], cards[2], cards[3], cards[4], cards[0]}
		return Hand{
			Type:  StraightFlush,
			Cards: wheelCards,
			Score: calculateScore(StraightFlush, wheelCards, nil),
		}, true
	}
	return Hand{}, false
}

// checkFourOfAKind checks if the hand is a four of a kind
func checkFourOfAKind(cards []Card) (Hand, bool) {
	counts := countRanks(cards)

	for rank, count := range counts {
		if count == 4 {
			// Found 4 of a kind
			var quads []Card
			var kicker Card

			for _, card := range cards {
				if card.Rank == rank {
					quads = append(quads, card)
				} else {
					kicker = card
				}
			}

			allCards := append(quads, kicker)
			return Hand{
				Type:  FourOfAKind,
				Cards: allCards,
				Score: calculateScore(FourOfAKind, allCards, nil),
			}, true
		}
	}

	return Hand{}, false
}

// checkFullHouse checks if the hand is a full house
func checkFullHouse(cards []Card) (Hand, bool) {
	counts := countRanks(cards)

	var threeRank Rank
	var pairRank Rank

	for rank, count := range counts {
		if count == 3 {
			threeRank = rank
		} else if count == 2 {
			pairRank = rank
		}
	}

	if threeRank != 0 && pairRank != 0 {
		var trips []Card
		var pair []Card

		for _, card := range cards {
			if card.Rank == threeRank {
				trips = append(trips, card)
			} else if card.Rank == pairRank {
				pair = append(pair, card)
			}
		}

		allCards := append(trips, pair...)
		return Hand{
			Type:  FullHouse,
			Cards: allCards,
			Score: calculateScore(FullHouse, allCards, nil),
		}, true
	}

	return Hand{}, false
}

// checkFlush checks if the hand is a flush
func checkFlush(cards []Card) (Hand, bool) {
	if isFlush(cards) {
		return Hand{
			Type:  Flush,
			Cards: cards,
			Score: calculateScore(Flush, cards, nil),
		}, true
	}

	return Hand{}, false
}

// checkStraight checks if the hand is a straight
func checkStraight(cards []Card) (Hand, bool) {
	if isStraight(cards) {
		return Hand{
			Type:  Straight,
			Cards: cards,
			Score: calculateScore(Straight, cards, nil),
		}, true
	}

	// Check wheel
	if cards[0].Rank == Ace && cards[1].Rank == Five &&
		cards[2].Rank == Four && cards[3].Rank == Three && cards[4].Rank == Two {
		wheelCards := []Card{cards[1], cards[2], cards[3], cards[4], cards[0]}
		return Hand{
			Type:  Straight,
			Cards: wheelCards,
			Score: calculateScore(Straight, wheelCards, nil),
		}, true
	}

	return Hand{}, false
}

// checkThreeOfAKind checks if the hand is three of a kind
func checkThreeOfAKind(cards []Card) (Hand, bool) {
	counts := countRanks(cards)

	for rank, count := range counts {
		if count == 3 {
			// Found 3 of a kind
			var trips []Card
			var kickers []Card

			for _, card := range cards {
				if card.Rank == rank {
					trips = append(trips, card)
				} else {
					kickers = append(kickers, card)
				}
			}

			allCards := append(trips, kickers...)
			return Hand{
				Type:  ThreeOfAKind,
				Cards: allCards,
				Score: calculateScore(ThreeOfAKind, allCards, nil),
			}, true
		}
	}

	return Hand{}, false
}

// checkTwoPair checks if the hand is two pair
func checkTwoPair(cards []Card) (Hand, bool) {
	counts := countRanks(cards)

	var pairs []Rank

	for rank, count := range counts {
		if count == 2 {
			pairs = append(pairs, rank)
		}
	}

	if len(pairs) == 2 {
		var pair1 []Card
		var pair2 []Card
		var kicker Card

		for _, card := range cards {
			if card.Rank == pairs[0] {
				pair1 = append(pair1, card)
			} else if card.Rank == pairs[1] {
				pair2 = append(pair2, card)
			} else {
				kicker = card
			}
		}

		allCards := append(pair1, pair2...)
		allCards = append(allCards, kicker)

		return Hand{
			Type:  TwoPair,
			Cards: allCards,
			Score: calculateScore(TwoPair, allCards, nil),
		}, true
	}

	return Hand{}, false
}

// checkOnePair checks if the hand is one pair
func checkOnePair(cards []Card) (Hand, bool) {
	counts := countRanks(cards)

	for rank, count := range counts {
		if count == 2 {
			var pair []Card
			var kickers []Card

			for _, card := range cards {
				if card.Rank == rank {
					pair = append(pair, card)
				} else {
					kickers = append(kickers, card)
				}
			}

			allCards := append(pair, kickers...)
			return Hand{
				Type:  OnePair,
				Cards: allCards,
				Score: calculateScore(OnePair, allCards, nil),
			}, true
		}
	}

	return Hand{}, false
}

// makeHighCard creates a high card hand
func makeHighCard(cards []Card) Hand {
	return Hand{
		Type:  HighCard,
		Cards: cards,
		Score: calculateScore(HighCard, cards, nil),
	}
}

// ─────────────────────────────────────────────
//  Helpers
// ─────────────────────────────────────────────

func isFlush(cards []Card) bool {
	suit := cards[0].Suit
	for _, card := range cards {
		if card.Suit != suit {
			return false
		}
	}

	return true
}

func isStraight(cards []Card) bool {
	for i := 0; i < len(cards)-1; i++ {
		if cards[i].Rank != cards[i+1].Rank+1 {
			return false
		}
	}

	return true
}

func countRanks(cards []Card) map[Rank]int {
	counts := make(map[Rank]int)

	for _, card := range cards {
		counts[card.Rank]++
	}

	return counts
}
