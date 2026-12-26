// Package deck models a standard 52-card deck.
package deck

import (
	"errors"
	"math/rand/v2"
)

type Suit int

const (
	Spades Suit = iota
	Hearts
	Diamonds
	Clubs
)

var suits = []Suit{Spades, Hearts, Diamonds, Clubs}

func (s Suit) String() string {
	return [...]string{"♠", "♥", "♦", "♣"}[s]
}

// IsRed reports whether the suit is hearts or diamonds.
func (s Suit) IsRed() bool {
	return s == Hearts || s == Diamonds
}

// Rank is the card's value, 2 through 14 (Ace high).
type Rank int

const (
	Jack  Rank = 11
	Queen Rank = 12
	King  Rank = 13
	Ace   Rank = 14
)

// IsFace reports whether the rank is a Jack, Queen or King.
func (r Rank) IsFace() bool {
	return r == Jack || r == Queen || r == King
}

func (r Rank) String() string {
	switch r {
	case Jack:
		return "J"
	case Queen:
		return "Q"
	case King:
		return "K"
	case Ace:
		return "A"
	default:
		return [...]string{"", "", "2", "3", "4", "5", "6", "7", "8", "9", "10"}[r]
	}
}

type Card struct {
	Rank Rank
	Suit Suit
}

func (c Card) String() string {
	return c.Rank.String() + c.Suit.String()
}

// ErrEmpty is returned when drawing from a deck with no cards.
var ErrEmpty = errors.New("deck is empty")

// Deck is an ordered pile of cards. Index 0 is the top.
type Deck struct {
	cards []Card
}

// New returns an unshuffled standard 52-card deck.
func New() *Deck {
	cards := make([]Card, 0, 52)
	for _, s := range suits {
		for r := Rank(2); r <= Ace; r++ {
			cards = append(cards, Card{Rank: r, Suit: s})
		}
	}
	return &Deck{cards: cards}
}

// Of returns a deck holding exactly the given cards, first card on top.
func Of(cards ...Card) *Deck {
	return &Deck{cards: append([]Card(nil), cards...)}
}

// Shuffle randomizes the order of the cards. Pass nil to use the global source.
func (d *Deck) Shuffle(rng *rand.Rand) {
	shuffle := rand.Shuffle
	if rng != nil {
		shuffle = rng.Shuffle
	}
	shuffle(len(d.cards), func(i, j int) {
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	})
}

// Draw removes and returns the top card.
func (d *Deck) Draw() (Card, error) {
	if len(d.cards) == 0 {
		return Card{}, ErrEmpty
	}
	c := d.cards[0]
	d.cards = d.cards[1:]
	return c, nil
}

// PutBottom places a card at the bottom of the deck.
func (d *Deck) PutBottom(c Card) {
	d.cards = append(d.cards, c)
}

// Remove takes every card matching pred out of the deck, keeping the order of the rest.
func (d *Deck) Remove(pred func(Card) bool) {
	kept := d.cards[:0]
	for _, c := range d.cards {
		if !pred(c) {
			kept = append(kept, c)
		}
	}
	d.cards = kept
}

// Cards returns a copy of the deck's cards, top first.
func (d *Deck) Cards() []Card {
	return append([]Card(nil), d.cards...)
}

// Len returns the number of cards remaining.
func (d *Deck) Len() int {
	return len(d.cards)
}
