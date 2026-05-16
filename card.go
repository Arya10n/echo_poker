package main

// Suit represents a playing card suit
type Suit int

const (
	Hearts Suit = iota
	Diamonds
	Clubs
	Spades
)

// Rank represents a playing card rank
type Rank int

const (
	Two Rank = iota + 2
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
	Ace
)

// Card represents a playing card
type Card struct {
	Suit
	Rank
}

func (c Card) String() string {
	rankNames := map[Rank]string{
		Two:   "2",
		Three: "3",
		Four:  "4",
		Five:  "5",
		Six:   "6",
		Seven: "7",
		Eight: "8",
		Nine:  "9",
		Ten:   "10",
		Jack:  "J",
		Queen: "Q",
		King:  "K",
		Ace:   "A",
	}

	suitSymbols := map[Suit]string{
		Hearts:   "♥",
		Diamonds: "♦",
		Clubs:    "♣",
		Spades:   "♠",
	}

	return rankNames[c.Rank] + suitSymbols[c.Suit]
}
