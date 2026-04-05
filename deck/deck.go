package deck

import (
	"fmt"
	"math/rand"
	"time"
)

type Suit int

type Rank int

type Card struct {
	Suit Suit
	Rank Rank
}

const (
	Spades Suit = iota
	Hearts
	Diamonds
	Clubs
)

const (
	Ace   Rank = 1
	Two   Rank = 2
	Three Rank = 3
	Four  Rank = 4
	Five  Rank = 5
	Six   Rank = 6
	Seven Rank = 7
	Eight Rank = 8
	Nine  Rank = 9
	Ten   Rank = 10
	Jack  Rank = 11
	Queen Rank = 12
	King  Rank = 13
)

func (c Card) String() string {
	rank := ""
	switch c.Rank {
	case Ace:
		rank = "A"
	case Jack:
		rank = "J"
	case Queen:
		rank = "Q"
	case King:
		rank = "K"
	default:
		rank = fmt.Sprintf("%d", int(c.Rank))
	}

	suit := ""
	switch c.Suit {
	case Spades:
		suit = "♠"
	case Hearts:
		suit = "♥"
	case Diamonds:
		suit = "♦"
	case Clubs:
		suit = "♣"
	}
	return rank + suit
}

func Deck(decks int) []Card {
	cards := make([]Card, 0, decks*52)
	suits := []Suit{Spades, Hearts, Diamonds, Clubs}
	ranks := []Rank{Ace, Two, Three, Four, Five, Six, Seven, Eight, Nine, Ten, Jack, Queen, King}
	for i := 0; i < decks; i++ {
		for _, s := range suits {
			for _, r := range ranks {
				cards = append(cards, Card{Suit: s, Rank: r})
			}
		}
	}
	return cards
}

type Option func([]Card) []Card

func New(cards []Card, opts ...Option) []Card {
	for _, opt := range opts {
		cards = opt(cards)
	}
	return cards
}

func Shuffle(cards []Card) []Card {
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(cards), func(i, j int) {
		cards[i], cards[j] = cards[j], cards[i]
	})
	return cards
}
