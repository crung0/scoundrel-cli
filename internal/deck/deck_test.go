package deck

import (
	"math/rand/v2"
	"testing"
)

func TestNewHas52UniqueCards(t *testing.T) {
	d := New()
	if d.Len() != 52 {
		t.Fatalf("Len() = %d, want 52", d.Len())
	}
	seen := map[Card]bool{}
	for d.Len() > 0 {
		c, _ := d.Draw()
		if seen[c] {
			t.Fatalf("duplicate card %v", c)
		}
		seen[c] = true
	}
}

func TestShuffleKeepsAllCards(t *testing.T) {
	d := New()
	d.Shuffle(rand.New(rand.NewPCG(1, 2)))
	if d.Len() != 52 {
		t.Fatalf("Len() = %d, want 52", d.Len())
	}
	unshuffled := New()
	same := true
	for i := range d.cards {
		if d.cards[i] != unshuffled.cards[i] {
			same = false
		}
	}
	if same {
		t.Fatal("shuffle did not change order")
	}
}

func TestDrawAndPutBottom(t *testing.T) {
	d := New()
	top := d.cards[0]
	c, err := d.Draw()
	if err != nil || c != top {
		t.Fatalf("Draw() = %v, %v; want %v, nil", c, err, top)
	}
	if d.Len() != 51 {
		t.Fatalf("Len() = %d, want 51", d.Len())
	}
	d.PutBottom(c)
	if d.Len() != 52 || d.cards[51] != c {
		t.Fatalf("card not placed at bottom")
	}
}

func TestDrawEmpty(t *testing.T) {
	d := &Deck{}
	if _, err := d.Draw(); err != ErrEmpty {
		t.Fatalf("err = %v, want ErrEmpty", err)
	}
}

func TestCardString(t *testing.T) {
	tests := map[Card]string{
		{Rank: Ace, Suit: Spades}:  "A♠",
		{Rank: 10, Suit: Hearts}:   "10♥",
		{Rank: Queen, Suit: Clubs}: "Q♣",
	}
	for c, want := range tests {
		if got := c.String(); got != want {
			t.Errorf("%#v.String() = %q, want %q", c, got, want)
		}
	}
}

func TestRemove(t *testing.T) {
	d := New()
	d.Remove(func(c Card) bool { return c.Suit == Hearts })
	if d.Len() != 39 {
		t.Fatalf("Len() = %d, want 39", d.Len())
	}
	for _, c := range d.cards {
		if c.Suit == Hearts {
			t.Fatalf("found %v after removing hearts", c)
		}
	}
}

func TestIsFace(t *testing.T) {
	for r := Rank(2); r <= Ace; r++ {
		want := r == Jack || r == Queen || r == King
		if got := r.IsFace(); got != want {
			t.Errorf("Rank(%d).IsFace() = %v, want %v", r, got, want)
		}
	}
}

func TestOfAndCards(t *testing.T) {
	a, b := Card{Rank: 2, Suit: Spades}, Card{Rank: Ace, Suit: Hearts}
	d := Of(a, b)
	got := d.Cards()
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("Cards() = %v, want [%v %v]", got, a, b)
	}
	got[0] = b // Cards returns a copy
	if c, _ := d.Draw(); c != a {
		t.Fatalf("Draw() = %v after editing the copy, want %v", c, a)
	}
}
