package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/crung0/scoundrel-cli/internal/deck"
	"github.com/crung0/scoundrel-cli/internal/highscore"
)

func press(m model, key string) model {
	var msg tea.KeyMsg
	switch key {
	case "left":
		msg = tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
	next, _ := m.Update(msg)
	return next.(model)
}

// card is shorthand for building test cards.
func card(r deck.Rank, s deck.Suit) deck.Card { return deck.Card{Rank: r, Suit: s} }

// spare is a monster left in the deck so tests don't end the game by
// clearing every black card from the hand.
var spare = card(2, deck.Clubs)

// roomModel returns a game in room 1 holding the given hand, with deckCards
// (top first) left in the deck.
func roomModel(hand []deck.Card, deckCards ...deck.Card) model {
	return model{
		deck:     deck.Of(deckCards...),
		hand:     slices.Clone(hand),
		selected: -1,
		health:   maxHealth,
		room:     1,
	}
}

// do selects the hand card at index i and chooses action a from its options.
func do(t *testing.T, m model, i int, a action) model {
	t.Helper()
	m = press(m, string(rune('1'+i)))
	m = press(m, "enter")
	idx := slices.IndexFunc(m.options(), func(o option) bool { return o.action == a })
	if idx < 0 {
		t.Fatalf("%v is not an option for %v", a, m.hand[i])
	}
	m.actionCursor = idx
	return press(m, "enter")
}

func TestScoundrelDeckHasNoRedFaceCardsOrAces(t *testing.T) {
	d := newScoundrelDeck()
	if d.Len() != 44 {
		t.Fatalf("deck has %d cards, want 44", d.Len())
	}
	for _, c := range d.Cards() {
		if c.Suit.IsRed() && (c.Rank.IsFace() || c.Rank == deck.Ace) {
			t.Fatalf("found red face card or ace %v", c)
		}
	}
}

func TestNewGameDealsFirstRoom(t *testing.T) {
	m := initialModel()
	if len(m.hand) != handSize || m.deck.Len() != 44-handSize {
		t.Fatalf("hand = %d cards, deck = %d; want %d and %d", len(m.hand), m.deck.Len(), handSize, 44-handSize)
	}
	if m.room != 1 || m.health != maxHealth || m.state != playing {
		t.Fatalf("room = %d, health = %d, state = %v", m.room, m.health, m.state)
	}
	if !m.canRun() {
		t.Fatal("should be able to run from the first room")
	}
}

func TestAttackUnarmedTakesFullValue(t *testing.T) {
	tests := []struct {
		c    deck.Card
		want int
	}{
		{card(7, deck.Spades), 13},
		{card(deck.Jack, deck.Clubs), 9},
		{card(deck.Queen, deck.Spades), 8},
		{card(deck.King, deck.Clubs), 7},
		{card(deck.Ace, deck.Spades), 6},
	}
	for _, tt := range tests {
		m := do(t, roomModel([]deck.Card{tt.c}, spare), 0, actionAttack)
		if m.health != tt.want {
			t.Errorf("after attacking %v: health = %d, want %d", tt.c, m.health, tt.want)
		}
		if !slices.Equal(m.discard, []deck.Card{tt.c}) {
			t.Errorf("discard = %v, want [%v]", m.discard, tt.c)
		}
	}
}

func TestAttackWithWeaponSubtractsWeaponValue(t *testing.T) {
	m := roomModel([]deck.Card{card(5, deck.Diamonds), card(deck.Jack, deck.Spades), card(3, deck.Clubs)}, spare)
	m = do(t, m, 0, actionEquip)
	m = do(t, m, 0, actionAttackWeapon) // J♠: 11 - 5 = 6 damage
	if m.health != 14 {
		t.Fatalf("health = %d after J♠ with 5♦, want 14", m.health)
	}
	m = do(t, m, 0, actionAttackWeapon) // 3♣: 3 - 5 → 0 damage, never negative
	if m.health != 14 {
		t.Fatalf("health = %d after 3♣ with 5♦, want 14", m.health)
	}
	want := []deck.Card{card(deck.Jack, deck.Spades), card(3, deck.Clubs)}
	if !slices.Equal(m.slain, want) {
		t.Fatalf("slain = %v, want %v", m.slain, want)
	}
	if m.message != "You attack 3♣ with 5♦ and take 0 damage. Room cleared: press r for the next room." {
		t.Fatalf("message = %q", m.message)
	}
}

func TestWeaponOnlyAttacksLowerThanLastAttacked(t *testing.T) {
	hand := []deck.Card{card(10, deck.Spades), card(10, deck.Clubs), card(deck.Jack, deck.Spades), card(9, deck.Clubs)}
	m := roomModel(hand, spare)
	m.weapon = &deck.Card{Rank: 5, Suit: deck.Diamonds}

	m = do(t, m, 0, actionAttackWeapon) // 10♠ is the first, so anything goes
	for i, c := range m.hand {
		m := press(m, string(rune('1'+i)))
		m = press(m, "enter")
		weaponOK := !m.options()[0].disabled
		if want := c.Rank < 10; weaponOK != want {
			t.Errorf("%v after 10♠: weapon allowed = %v, want %v", c, weaponOK, want)
		}
	}

	// On a card the weapon can't attack, the highlight starts on Attack unarmed,
	// moving left can't reach the disabled option, and confirming it does nothing.
	m = press(m, "2") // J♠
	m = press(m, "enter")
	if got := m.options()[m.actionCursor].action; got != actionAttackUnarmed {
		t.Fatalf("highlight on %v, want Attack unarmed", got)
	}
	m = press(m, "left")
	if got := m.options()[m.actionCursor].action; got != actionAttackUnarmed {
		t.Fatalf("left moved highlight to %v", got)
	}
	m.actionCursor = 0
	m = press(m, "enter")
	if m.selected != 1 || len(m.slain) != 1 {
		t.Fatalf("choosing the disabled option acted: selected = %d, slain = %v", m.selected, m.slain)
	}
}

func TestHealOncePerRoom(t *testing.T) {
	m := roomModel([]deck.Card{card(9, deck.Hearts), card(6, deck.Hearts), card(4, deck.Spades)}, spare)
	m.health = 8
	m = do(t, m, 0, actionHeal)
	if m.health != 17 || !m.healedThisRoom {
		t.Fatalf("health = %d after 9♥ from 8, want 17", m.health)
	}
	m = do(t, m, 0, actionHeal) // 6♥ is discarded without healing
	if m.health != 17 {
		t.Fatalf("health = %d after second heal, want 17", m.health)
	}
	if !slices.Equal(m.discard, []deck.Card{card(9, deck.Hearts), card(6, deck.Hearts)}) {
		t.Fatalf("discard = %v, want both hearts", m.discard)
	}
	if m.actionsTaken != 2 {
		t.Fatalf("actionsTaken = %d, want 2: both hearts count", m.actionsTaken)
	}
}

func TestHealCapsAtMax(t *testing.T) {
	m := roomModel([]deck.Card{card(10, deck.Hearts)}, spare)
	m.health = 15
	m = do(t, m, 0, actionHeal)
	if m.health != maxHealth || m.message != "You drink 10♥ and heal 5. Room cleared: press r for the next room." {
		t.Fatalf("health = %d, message = %q", m.health, m.message)
	}
}

func TestRunPutsRoomAtBottomInOrder(t *testing.T) {
	hand := []deck.Card{card(7, deck.Hearts), card(9, deck.Clubs), card(4, deck.Diamonds), card(deck.King, deck.Spades)}
	next := []deck.Card{card(2, deck.Spades), card(3, deck.Spades), card(4, deck.Spades), card(5, deck.Spades)}
	m := roomModel(hand, next...)

	m = press(m, "r")
	if !slices.Equal(m.hand, next) {
		t.Fatalf("hand = %v, want %v", m.hand, next)
	}
	if !slices.Equal(m.deck.Cards(), hand) {
		t.Fatalf("deck = %v, want the old room %v in order", m.deck.Cards(), hand)
	}
	if m.room != 2 || !m.ranLastRoom || m.canRun() {
		t.Fatalf("room = %d, ranLastRoom = %v, canRun = %v", m.room, m.ranLastRoom, m.canRun())
	}

	// Can't run twice in a row.
	m = press(m, "r")
	if m.room != 2 || !strings.Contains(m.message, "can't run") {
		t.Fatalf("ran twice: room = %d, message = %q", m.room, m.message)
	}
}

func TestCantRunAfterActing(t *testing.T) {
	m := roomModel([]deck.Card{card(3, deck.Spades), card(4, deck.Spades), card(5, deck.Spades)}, spare)
	m = do(t, m, 0, actionAttack)
	m = press(m, "r")
	if m.room != 1 || m.message != "You can't run once you've acted. Take 2 more actions to move on." {
		t.Fatalf("room = %d, message = %q", m.room, m.message)
	}
}

func TestThreeActionsThenNextRoom(t *testing.T) {
	hand := []deck.Card{card(3, deck.Spades), card(4, deck.Clubs), card(5, deck.Spades), card(6, deck.Hearts)}
	m := roomModel(hand, card(7, deck.Clubs), card(8, deck.Clubs), card(9, deck.Clubs), spare)
	m.ranLastRoom = true

	for range actionsPerRoom {
		m = do(t, m, 0, actionAttack)
	}
	if !m.canAdvance() || m.health != 8 {
		t.Fatalf("canAdvance = %v, health = %d; want true and 8", m.canAdvance(), m.health)
	}

	// A fourth action isn't allowed.
	m = press(m, "enter")
	if m.selected != -1 || !strings.Contains(m.message, "all your actions") {
		t.Fatalf("selected = %d, message = %q", m.selected, m.message)
	}

	m = press(m, "r")
	want := []deck.Card{card(6, deck.Hearts), card(7, deck.Clubs), card(8, deck.Clubs), card(9, deck.Clubs)}
	if !slices.Equal(m.hand, want) {
		t.Fatalf("hand = %v, want leftover card first then new ones: %v", m.hand, want)
	}
	if m.room != 2 || m.actionsTaken != 0 || m.ranLastRoom || !m.canRun() {
		t.Fatalf("room = %d, actions = %d, ranLastRoom = %v, canRun = %v", m.room, m.actionsTaken, m.ranLastRoom, m.canRun())
	}
}

func TestNewRoomResetsHeal(t *testing.T) {
	hand := []deck.Card{card(2, deck.Hearts), card(3, deck.Hearts), card(4, deck.Hearts), card(5, deck.Hearts)}
	m := roomModel(hand, spare)
	m = do(t, m, 0, actionHeal)
	m = do(t, m, 0, actionHeal)
	m = do(t, m, 0, actionHeal)
	m = press(m, "r")
	if m.healedThisRoom {
		t.Fatal("heal still used after moving to a new room")
	}
}

func TestWinWhenNoMonstersRemain(t *testing.T) {
	m := roomModel([]deck.Card{card(3, deck.Spades), card(5, deck.Hearts)}, card(4, deck.Diamonds))
	m = do(t, m, 0, actionAttack)
	if m.state != won {
		t.Fatalf("state = %v, want won", m.state)
	}
	if !strings.Contains(m.View(), "You win!") {
		t.Fatal("view doesn't show the win")
	}
	// Play is over: only n and q do anything.
	if m2 := press(m, "enter"); m2.selected != -1 {
		t.Fatal("could select a card after winning")
	}
	if m2 := press(m, "n"); m2.state != playing || m2.deck.Len() != 44-handSize {
		t.Fatal("n didn't start a new game")
	}
}

func TestNoWinWhileMonstersInDeck(t *testing.T) {
	m := roomModel([]deck.Card{card(3, deck.Spades)}, card(4, deck.Diamonds), card(9, deck.Clubs))
	m = do(t, m, 0, actionAttack)
	if m.state != playing {
		t.Fatalf("state = %v with 9♣ still in the deck, want playing", m.state)
	}
}

func TestLoseAtZeroHealth(t *testing.T) {
	m := roomModel([]deck.Card{card(deck.Ace, deck.Spades)}, spare)
	m.health = 10
	m = do(t, m, 0, actionAttack)
	if m.state != lost || m.health != 0 {
		t.Fatalf("state = %v, health = %d; want lost and 0", m.state, m.health)
	}
	if !strings.Contains(m.View(), "You died.") {
		t.Fatal("view doesn't show the loss")
	}
}

func TestEquipReplacesAndDiscardsOldWeaponAndAttacked(t *testing.T) {
	m := roomModel([]deck.Card{card(5, deck.Diamonds), card(10, deck.Spades), card(8, deck.Diamonds)}, spare)
	m = do(t, m, 0, actionEquip)
	m = do(t, m, 0, actionAttackWeapon)
	m = do(t, m, 0, actionEquip)
	if m.weapon == nil || *m.weapon != card(8, deck.Diamonds) || len(m.slain) != 0 {
		t.Fatalf("weapon = %v, slain = %v; want 8♦ and none", m.weapon, m.slain)
	}
	want := []deck.Card{card(5, deck.Diamonds), card(10, deck.Spades)}
	if !slices.Equal(m.discard, want) {
		t.Fatalf("discard = %v, want %v", m.discard, want)
	}
}

func TestBlackCardOptions(t *testing.T) {
	actions := func(m model) []action {
		m = press(m, "1")
		m = press(m, "enter")
		var got []action
		for _, o := range m.options() {
			got = append(got, o.action)
		}
		return got
	}
	m := roomModel([]deck.Card{card(9, deck.Spades)}, spare)
	if got := actions(m); !slices.Equal(got, []action{actionAttack, actionBack}) {
		t.Errorf("no weapon: options = %v", got)
	}
	m.weapon = &deck.Card{Rank: 5, Suit: deck.Diamonds}
	if got := actions(m); !slices.Equal(got, []action{actionAttackWeapon, actionAttackUnarmed, actionBack}) {
		t.Errorf("with weapon: options = %v", got)
	}
}

func TestCursorAndMenuNavigation(t *testing.T) {
	m := roomModel([]deck.Card{card(2, deck.Spades), card(3, deck.Spades), card(4, deck.Spades), card(5, deck.Spades)}, spare)
	m = press(m, "left")
	if m.cursor != 0 {
		t.Fatalf("cursor = %d, want it to stay at 0", m.cursor)
	}
	for range 10 {
		m = press(m, "right")
	}
	if m.cursor != handSize-1 {
		t.Fatalf("cursor = %d, want it to stop at %d", m.cursor, handSize-1)
	}
	m = press(m, "enter")
	m = press(m, "right") // moves to Back
	m = press(m, "enter")
	if m.selected != -1 || m.actionsTaken != 0 || len(m.hand) != 4 {
		t.Fatalf("Back acted: selected = %d, actions = %d", m.selected, m.actionsTaken)
	}
	m = press(m, "enter")
	m = press(m, "esc")
	if m.selected != -1 {
		t.Fatal("esc did not close the menu")
	}
}

func TestShortDeckGivesSmallerRoom(t *testing.T) {
	m := roomModel([]deck.Card{card(2, deck.Spades), card(3, deck.Spades), card(4, deck.Spades)}, card(9, deck.Clubs))
	for range actionsPerRoom {
		m = do(t, m, 0, actionAttack)
	}
	m = press(m, "r")
	if !slices.Equal(m.hand, []deck.Card{card(9, deck.Clubs)}) || m.deck.Len() != 0 {
		t.Fatalf("hand = %v, deck has %d", m.hand, m.deck.Len())
	}
	_ = m.View() // renders the empty slots without panicking
}

func TestViewShowsStaggeredWeapon(t *testing.T) {
	m := roomModel([]deck.Card{card(5, deck.Diamonds), card(10, deck.Spades), card(4, deck.Clubs)}, spare)
	if v := m.View(); !strings.Contains(v, "20/20") || !strings.Contains(v, "No weapon") {
		t.Fatalf("view missing health or empty weapon slot:\n%s", v)
	}
	m = do(t, m, 0, actionEquip)
	m = do(t, m, 0, actionAttackWeapon) // 10♠
	m = do(t, m, 0, actionAttackWeapon) // 4♣
	// The weapon and the first attacked card are covered but their ranks still show.
	top := strings.Split(ansi.Strip(m.renderEquipment()), "\n")[1]
	if top != "│ 5♦ │ 10♠│ 4♣          │" {
		t.Fatalf("stack top row = %q", top)
	}
}

func TestDamagePreview(t *testing.T) {
	m := roomModel([]deck.Card{card(deck.Jack, deck.Spades), card(3, deck.Hearts)}, spare)
	m.weapon = &deck.Card{Rank: 4, Suit: deck.Diamonds}
	m.health = 12

	if _, ok := m.previewChange(); ok {
		t.Fatal("preview shown with nothing selected")
	}
	m = press(m, "1")
	m = press(m, "enter") // Attack with weapon highlighted: 11 - 4
	if got, _ := m.previewChange(); got != -7 {
		t.Fatalf("weapon preview = %d, want 7", got)
	}
	health := ansi.Strip(m.renderHealth())
	if !strings.Contains(health, "12/20 → 5/20") || strings.Count(health, "▒") != 7 {
		t.Fatalf("health line = %q", health)
	}
	opts := ansi.Strip(m.renderOptions())
	if !strings.Contains(opts, "Attack with weapon (-7)") || !strings.Contains(opts, "Attack unarmed (-11)") {
		t.Fatalf("options = %q", opts)
	}
	if strings.Contains(opts, "would kill you") {
		t.Fatal("warned about a survivable attack")
	}

	m = press(m, "right") // Attack unarmed: the full 11
	if got, _ := m.previewChange(); got != -11 {
		t.Fatalf("unarmed preview = %d, want 11", got)
	}
	m.health = 11
	if !strings.Contains(ansi.Strip(m.renderOptions()), "This attack would kill you.") {
		t.Fatal("no warning for a lethal attack")
	}

	m = press(m, "right") // Back: no preview
	if _, ok := m.previewChange(); ok || strings.Contains(ansi.Strip(m.renderHealth()), "→") {
		t.Fatal("preview shown for Back")
	}

}

func TestHealPreview(t *testing.T) {
	hand := []deck.Card{card(7, deck.Hearts), card(9, deck.Hearts), card(4, deck.Diamonds)}
	m := roomModel(hand, spare)
	m.health = 10

	m = press(m, "1")
	m = press(m, "enter") // Heal highlighted
	if got, ok := m.previewChange(); got != 7 || !ok {
		t.Fatalf("heal preview = %d, %v; want 7, true", got, ok)
	}
	health := ansi.Strip(m.renderHealth())
	if !strings.Contains(health, "10/20 → 17/20") || strings.Count(health, "▒") != 7 || strings.Count(health, "░") != 3 {
		t.Fatalf("health line = %q", health)
	}
	if opts := ansi.Strip(m.renderOptions()); !strings.Contains(opts, "Heal (+7)") {
		t.Fatalf("options = %q", opts)
	}

	// Capped at max health.
	m.health = 16
	if got, _ := m.previewChange(); got != 4 {
		t.Fatalf("heal preview at 16 = %d, want 4", got)
	}
	if health := ansi.Strip(m.renderHealth()); !strings.Contains(health, "16/20 → 20/20") || strings.Contains(health, "░") {
		t.Fatalf("health line = %q", health)
	}

	// After healing once this room, a heart previews no change.
	m.health = 10
	m = press(m, "enter") // drink 7♥
	m = press(m, "1")
	m = press(m, "enter") // 9♥
	if got, ok := m.previewChange(); got != 0 || !ok {
		t.Fatalf("second heal preview = %d, %v; want 0, true", got, ok)
	}
	if opts := ansi.Strip(m.renderOptions()); !strings.Contains(opts, "Heal (+0)") {
		t.Fatalf("options = %q", opts)
	}

	// Diamonds don't change health.
	m = press(m, "esc")
	m = press(m, "2")
	m = press(m, "enter")
	if _, ok := m.previewChange(); ok {
		t.Fatal("preview shown for a diamond")
	}
}

func TestZeroDamageWeaponAttackLabel(t *testing.T) {
	m := roomModel([]deck.Card{card(3, deck.Spades)}, spare)
	m.weapon = &deck.Card{Rank: 8, Suit: deck.Diamonds}
	m = press(press(m, "1"), "enter")
	if opts := ansi.Strip(m.renderOptions()); !strings.Contains(opts, "Attack with weapon (-0)") {
		t.Fatalf("options = %q", opts)
	}
}

func TestActionsLeftShown(t *testing.T) {
	m := roomModel([]deck.Card{card(2, deck.Spades), card(3, deck.Spades), card(4, deck.Spades), card(5, deck.Spades)}, spare)
	if s := ansi.Strip(m.renderRoomStatus()); !strings.Contains(s, "● ● ● 3 left") {
		t.Fatalf("status = %q", s)
	}
	m = do(t, m, 0, actionAttack)
	if s := ansi.Strip(m.renderRoomStatus()); !strings.Contains(s, "● ● ○ 2 left") {
		t.Fatalf("status = %q", s)
	}
	m = do(t, m, 0, actionAttack)
	m = do(t, m, 0, actionAttack)
	if s := ansi.Strip(m.renderRoomStatus()); !strings.Contains(s, "○ ○ ○ none left: press r") {
		t.Fatalf("status = %q", s)
	}
}

func TestScoreWhenLost(t *testing.T) {
	// Room: A♠ kills, leaving K♣ and 5♥ in the room. Deck: 4♦ and 9♠.
	hand := []deck.Card{card(deck.Ace, deck.Spades), card(deck.King, deck.Clubs), card(5, deck.Hearts)}
	m := roomModel(hand, card(4, deck.Diamonds), card(9, deck.Spades))
	m.health = 10
	m = do(t, m, 0, actionAttack)
	score, why := m.score()
	if score != -22 || why != "0 health − 22 from monsters left in the dungeon" {
		t.Fatalf("score = %d (%q), want -22: K♣ 13 + 9♠ 9", score, why)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "Score: -22") {
		t.Fatalf("view doesn't show the score:\n%s", v)
	}
}

func TestScoreWhenWon(t *testing.T) {
	m := roomModel([]deck.Card{card(3, deck.Spades), card(5, deck.Hearts)}, card(4, deck.Diamonds))
	m = do(t, m, 0, actionAttack)
	if score, why := m.score(); score != 17 || why != "17 health" {
		t.Fatalf("score = %d (%q), want 17", score, why)
	}
}

func TestScoreBonusForFinishingOnHeartAtFullHealth(t *testing.T) {
	m := roomModel(nil)
	m.state, m.health = won, maxHealth
	m.lastPlayed = &deck.Card{Rank: 7, Suit: deck.Hearts}
	if score, why := m.score(); score != 27 || why != "20 health + 7 for finishing on 7♥" {
		t.Fatalf("score = %d (%q), want 27", score, why)
	}
	m.health = 19 // no bonus below full health
	if score, _ := m.score(); score != 19 {
		t.Fatalf("score = %d at 19 health, want 19", score)
	}
	m.health, m.lastPlayed = maxHealth, &deck.Card{Rank: 7, Suit: deck.Spades} // or when the last card wasn't a heart
	if score, _ := m.score(); score != 20 {
		t.Fatalf("score = %d after a monster, want 20", score)
	}
}

// finishGame wins a one-monster game with scores saved to store and returns the
// model after the high score result has arrived.
func finishGame(t *testing.T, store *highscore.Store, health int) model {
	t.Helper()
	m := roomModel([]deck.Card{card(3, deck.Spades)})
	m.scores, m.health = store, health
	m = press(press(m, "1"), "enter")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // attack the last monster
	m = next.(model)
	if m.state != won || cmd == nil {
		t.Fatalf("state = %v, cmd = %v; want won with a command to save the score", m.state, cmd)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "High score: …") {
		t.Fatalf("view before the result arrives:\n%s", v)
	}
	next, _ = m.Update(cmd())
	return next.(model)
}

func TestHighScoreSavedAndShown(t *testing.T) {
	store := highscore.New(filepath.Join(t.TempDir(), "highscore.json"))

	m := finishGame(t, store, 15) // score 12
	if v := ansi.Strip(m.View()); !strings.Contains(v, "New high score: 12!") {
		t.Fatalf("first game:\n%s", v)
	}

	// A new game keeps the store and forgets the last result.
	m = press(m, "n")
	if m.scores != store || m.best != nil {
		t.Fatalf("after restart: scores = %v, best = %v", m.scores, m.best)
	}

	m = finishGame(t, store, 10) // score 7, lower
	if v := ansi.Strip(m.View()); !strings.Contains(v, "High score: 12") || strings.Contains(v, "New high score") {
		t.Fatalf("lower score:\n%s", v)
	}

	m = finishGame(t, store, 20) // score 17, beats it
	if v := ansi.Strip(m.View()); !strings.Contains(v, "New high score: 17!") {
		t.Fatalf("higher score:\n%s", v)
	}
	if best, _, _ := store.Load(); best != 17 {
		t.Fatalf("saved high score = %d, want 17", best)
	}
}

func TestNoHighScoreWithoutStore(t *testing.T) {
	m := roomModel([]deck.Card{card(3, deck.Spades)})
	m = press(press(m, "1"), "enter")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Fatal("got a save command with high scores off")
	}
	if strings.Contains(next.(model).View(), "High score") {
		t.Fatal("view mentions a high score with high scores off")
	}
}

func TestRKeyRunsOrMovesOn(t *testing.T) {
	hand := []deck.Card{card(2, deck.Spades), card(3, deck.Spades), card(4, deck.Spades), card(5, deck.Spades)}
	m := roomModel(hand, card(6, deck.Clubs), card(7, deck.Clubs), card(8, deck.Clubs), card(9, deck.Clubs), spare)

	if got := ansi.Strip(m.renderLeaveButton()); got != "  Run (r)  " {
		t.Fatalf("button = %q in an untouched room", got)
	}
	m = press(m, "d") // d no longer does anything
	if m.room != 1 || m.message != "" {
		t.Fatalf("d acted: room = %d, message = %q", m.room, m.message)
	}

	// In a cleared room, r moves on instead of running.
	for range actionsPerRoom {
		m = do(t, m, 0, actionAttack)
	}
	if got := ansi.Strip(m.renderLeaveButton()); got != "  Next room (r)  " {
		t.Fatalf("button = %q in a cleared room", got)
	}
	m = press(m, "r")
	if m.room != 2 || m.ranLastRoom || len(m.hand) != handSize || m.hand[0] != card(5, deck.Spades) {
		t.Fatalf("room = %d, ranLastRoom = %v, hand = %v; want room 2 keeping 5♠", m.room, m.ranLastRoom, m.hand)
	}
	if !strings.Contains(m.View(), "r: run / next room") {
		t.Fatal("help line doesn't describe r")
	}
}
