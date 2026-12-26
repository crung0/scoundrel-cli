package main

import (
	"fmt"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"scoundrel-cli/internal/deck"
	"scoundrel-cli/internal/highscore"
)

const (
	handSize       = 4  // cards in a full room
	maxHealth      = 20 // the player's starting and maximum health
	actionsPerRoom = 3  // actions to clear a room and move on
)

type gameState int

const (
	playing gameState = iota
	won
	lost
)

type model struct {
	deck     *deck.Deck
	hand     []deck.Card // the current room, left to right as shown on screen
	cursor   int         // index into hand of the highlighted card
	selected int         // index into hand of the chosen card, or -1 for none

	// While a card is selected, the keys move through its options instead of the hand.
	actionCursor int    // index into m.options()
	message      string // result of the last thing the player did

	health  int
	weapon  *deck.Card  // equipped diamond, or nil
	slain   []deck.Card // cards attacked with the current weapon, oldest first
	discard []deck.Card

	lastPlayed *deck.Card // the most recent card an action was taken on, for scoring

	// scores saves the high score between games; nil turns high scores off.
	scores *highscore.Store
	best   *highScoreMsg // result of submitting this game's score, once it arrives

	state          gameState
	room           int  // 1 for the first room
	actionsTaken   int  // in the current room
	healedThisRoom bool // only one heart heals per room
	ranLastRoom    bool // the player ran from the previous room, so can't run from this one
}

func initialModel() model {
	return newGame(newScoundrelDeck())
}

// restart starts a new game, keeping the high score store.
func (m model) restart() model {
	next := newGame(newScoundrelDeck())
	next.scores = m.scores
	return next
}

// highScoreMsg reports the high score after a finished game's score was submitted.
type highScoreMsg struct {
	best  int
	isNew bool // this game's score set it
	err   error
}

// submitScore returns a command that records the final score if it beats the
// saved high score, or nil if high scores are off.
func (m model) submitScore() tea.Cmd {
	if m.scores == nil {
		return nil
	}
	score, _ := m.score()
	store := m.scores
	return func() tea.Msg {
		best, isNew, err := store.Submit(score)
		return highScoreMsg{best: best, isNew: isNew, err: err}
	}
}

// newGame starts a game with the given deck and deals the first room.
func newGame(d *deck.Deck) model {
	m := model{deck: d, selected: -1, health: maxHealth}
	return m.enterRoom()
}

// newScoundrelDeck returns a shuffled standard deck with the red face cards
// and red aces removed, leaving 44 cards.
func newScoundrelDeck() *deck.Deck {
	d := deck.New()
	d.Remove(func(c deck.Card) bool {
		return c.Suit.IsRed() && (c.Rank.IsFace() || c.Rank == deck.Ace)
	})
	d.Shuffle(nil)
	return d
}

func (m model) Init() tea.Cmd {
	return nil
}

// enterRoom fills the hand up to handSize from the top of the deck and resets
// the per-room counters. Cards left in the hand stay packed to the left and new
// cards fill the empty slots left to right. If the deck runs short, the room is smaller.
func (m model) enterRoom() model {
	hand := slices.Clone(m.hand)
	for len(hand) < handSize {
		c, err := m.deck.Draw()
		if err != nil {
			break
		}
		hand = append(hand, c)
	}
	m.hand = hand
	m.room++
	m.actionsTaken, m.healedThisRoom = 0, false
	m.cursor, m.selected, m.message = 0, -1, ""
	return m
}

// canRun reports whether the player may leave the room without acting:
// only before taking any action, and never two rooms in a row.
func (m model) canRun() bool {
	return m.state == playing && m.actionsTaken == 0 && !m.ranLastRoom
}

// canAdvance reports whether the room is cleared and the player may move on.
func (m model) canAdvance() bool {
	return m.state == playing && (m.actionsTaken >= actionsPerRoom || len(m.hand) == 0)
}

// run puts the whole room at the bottom of the deck, leftmost card first, and deals a new one.
func (m model) run() model {
	for _, c := range m.hand {
		m.deck.PutBottom(c)
	}
	m.hand = nil
	m = m.enterRoom()
	m.ranLastRoom = true
	m.message = "You run from the room."
	return m
}

// advance moves to the next room, keeping the cards left in this one.
func (m model) advance() model {
	m = m.enterRoom()
	m.ranLastRoom = false
	return m
}

// leaveRoom runs or advances, whichever is allowed, or explains why neither is.
func (m model) leaveRoom() model {
	switch {
	case m.canAdvance():
		return m.advance()
	case m.canRun():
		return m.run()
	case m.state != playing:
	case m.actionsTaken > 0:
		m.message = fmt.Sprintf("You can't run once you've acted. Take %d more action%s to move on.",
			actionsPerRoom-m.actionsTaken, plural(actionsPerRoom-m.actionsTaken))
	default:
		m.message = "You ran from the last room, so you can't run from this one."
	}
	return m
}

// moveCursor moves the highlight by delta, staying within the hand.
func (m model) moveCursor(delta int) model {
	m.cursor = max(0, min(m.cursor+delta, len(m.hand)-1))
	return m
}

// selectCard chooses the card under the cursor and opens its options,
// with the first one that can be chosen highlighted.
func (m model) selectCard() model {
	switch {
	case len(m.hand) == 0:
	case m.actionsTaken >= actionsPerRoom:
		m.message = "You've taken all your actions in this room. Press d for the next room."
	default:
		m.selected, m.actionCursor = m.cursor, 0
		m = m.moveActionCursor(0)
	}
	return m
}

// moveActionCursor moves the option highlight by delta (-1, 0 or 1), skipping
// disabled options. With delta 0 it moves forward to the nearest enabled option.
func (m model) moveActionCursor(delta int) model {
	opts := m.options()
	step := delta
	if step == 0 {
		step = 1
	}
	for i := m.actionCursor + delta; i >= 0 && i < len(opts); i += step {
		if !opts[i].disabled {
			m.actionCursor = i
			break
		}
	}
	return m
}

// canUseWeapon reports whether the equipped weapon may attack c: it must be
// lower than the last card the weapon attacked.
func (m model) canUseWeapon(c deck.Card) bool {
	if m.weapon == nil {
		return false
	}
	return len(m.slain) == 0 || c.Rank < m.slain[len(m.slain)-1].Rank
}

// takeFromHand removes the card at i from the hand, keeping the cursor on a card.
func (m model) takeFromHand(i int) (model, deck.Card) {
	c := m.hand[i]
	m.hand = slices.Delete(slices.Clone(m.hand), i, i+1)
	m.cursor = max(0, min(m.cursor, len(m.hand)-1))
	return m, c
}

// chooseAction carries out the highlighted option and closes the menu.
func (m model) chooseAction() model {
	o := m.options()[m.actionCursor]
	if o.disabled {
		return m
	}
	i := m.selected
	m.selected = -1
	if o.action == actionBack {
		return m
	}
	played := m.hand[i]
	m.lastPlayed = &played

	switch o.action {
	case actionAttack, actionAttackUnarmed:
		m = m.attackUnarmed(i)
	case actionAttackWeapon:
		m = m.attackWithWeapon(i)
	case actionEquip:
		m = m.equip(i)
	case actionHeal:
		m = m.heal(i)
	}
	m.actionsTaken++
	return m.checkEnd()
}

// checkEnd ends the game if the player has died or no black cards remain,
// and otherwise says when the room is cleared.
func (m model) checkEnd() model {
	if m.health <= 0 {
		m.health, m.state = 0, lost
		m.message += " You died."
		return m
	}
	if !slices.ContainsFunc(m.hand, isMonster) && !slices.ContainsFunc(m.deck.Cards(), isMonster) {
		m.state = won
		m.message += " No monsters remain. You win!"
		return m
	}
	if m.canAdvance() {
		m.message += " Room cleared: press d for the next room."
	}
	return m
}

func isMonster(c deck.Card) bool {
	return !c.Suit.IsRed()
}

// score is the final score once the game is over, with a short explanation.
//
// If the player died, it's their health (0) minus the value of every monster
// still in the dungeon: the room and the deck. If they survived, it's their
// health, plus the value of the last card played if that was a heart and
// their health is full.
func (m model) score() (int, string) {
	if m.state == lost {
		remaining := 0
		for _, c := range append(slices.Clone(m.hand), m.deck.Cards()...) {
			if isMonster(c) {
				remaining += int(c.Rank)
			}
		}
		return m.health - remaining, fmt.Sprintf("%d health − %d from monsters left in the dungeon", m.health, remaining)
	}
	if m.health == maxHealth && m.lastPlayed != nil && m.lastPlayed.Suit == deck.Hearts {
		bonus := int(m.lastPlayed.Rank)
		return m.health + bonus, fmt.Sprintf("%d health + %d for finishing on %v", m.health, bonus, *m.lastPlayed)
	}
	return m.health, fmt.Sprintf("%d health", m.health)
}

// healthChange is how taking action a on c would change the player's health,
// and false for actions that don't affect it.
//
// Attacks are negative: the card's full value unarmed, or its value minus the
// weapon's (never below 0) with a weapon. Healing is positive: the heart's
// value, capped at maxHealth, or 0 if the player already healed this room.
func (m model) healthChange(a action, c deck.Card) (int, bool) {
	switch a {
	case actionAttack, actionAttackUnarmed:
		return -int(c.Rank), true
	case actionAttackWeapon:
		return -max(0, int(c.Rank)-int(m.weapon.Rank)), true
	case actionHeal:
		if m.healedThisRoom {
			return 0, true
		}
		return min(int(c.Rank), maxHealth-m.health), true
	}
	return 0, false
}

// previewChange is the health change the highlighted option would cause,
// and false if it doesn't affect health or can't be chosen.
func (m model) previewChange() (int, bool) {
	opts := m.options()
	if opts == nil || opts[m.actionCursor].disabled {
		return 0, false
	}
	return m.healthChange(opts[m.actionCursor].action, m.hand[m.selected])
}

// attackUnarmed takes the card's full value as damage and discards it.
func (m model) attackUnarmed(i int) model {
	m, c := m.takeFromHand(i)
	change, _ := m.healthChange(actionAttackUnarmed, c)
	dmg := -change
	m.health -= dmg
	m.discard = append(slices.Clone(m.discard), c)
	m.message = fmt.Sprintf("You attack %v unarmed and take %d damage.", c, dmg)
	return m
}

// attackWithWeapon takes the card's value minus the weapon's as damage, and
// puts the card on the weapon's stack.
func (m model) attackWithWeapon(i int) model {
	m, c := m.takeFromHand(i)
	change, _ := m.healthChange(actionAttackWeapon, c)
	dmg := -change
	m.health -= dmg
	m.slain = append(slices.Clone(m.slain), c)
	m.message = fmt.Sprintf("You attack %v with %v and take %d damage.", c, *m.weapon, dmg)
	return m
}

// heal restores the heart's value in health, up to maxHealth, once per room.
// Later hearts in the same room are discarded without healing.
func (m model) heal(i int) model {
	gained, _ := m.healthChange(actionHeal, m.hand[i])
	m, c := m.takeFromHand(i)
	m.discard = append(slices.Clone(m.discard), c)
	if m.healedThisRoom {
		m.message = fmt.Sprintf("You've already healed this room. %v is discarded.", c)
		return m
	}
	m.health += gained
	m.healedThisRoom = true
	m.message = fmt.Sprintf("You drink %v and heal %d.", c, gained)
	return m
}

// equip moves the card at hand index i to the weapon slot. Any weapon already
// equipped is discarded along with the cards it attacked.
func (m model) equip(i int) model {
	m, c := m.takeFromHand(i)
	m.message = "You equip " + c.String() + "."
	if old := m.weapon; old != nil {
		m.discard = append(slices.Clone(m.discard), *old)
		m.discard = append(m.discard, m.slain...)
		m.message = fmt.Sprintf("You equip %v, discarding %v", c, *old)
		if n := len(m.slain); n > 0 {
			m.message += fmt.Sprintf(" and %d attacked card%s", n, plural(n))
		}
		m.message += "."
	}
	m.weapon, m.slain = &c, nil
	return m
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case highScoreMsg:
		m.best = &msg
		return m, nil
	case tea.KeyMsg:
		return m.updateKey(msg)
	}
	return m, nil
}

func (m model) updateKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	if m.state != playing {
		if key.String() == "n" {
			return m.restart(), nil
		}
		return m, nil
	}

	var next model
	switch {
	case key.String() == "d":
		next = m.leaveRoom()
	case m.selected >= 0:
		next = m.updateActionMenu(key)
	default:
		next = m.updateHand(key)
	}
	if next.state != playing {
		return next, next.submitScore()
	}
	return next, nil
}

// updateActionMenu handles keys while a selected card's options are showing.
func (m model) updateActionMenu(key tea.KeyMsg) model {
	switch key.String() {
	case "left", "h":
		return m.moveActionCursor(-1)
	case "right", "l":
		return m.moveActionCursor(1)
	case "enter", " ":
		return m.chooseAction()
	case "esc", "backspace":
		m.selected = -1
	}
	return m
}

// updateHand handles keys while moving between cards.
func (m model) updateHand(key tea.KeyMsg) model {
	switch key.String() {
	case "left", "h":
		return m.moveCursor(-1)
	case "right", "l":
		return m.moveCursor(1)
	case "1", "2", "3", "4":
		if i := int(key.String()[0] - '1'); i < len(m.hand) {
			m.cursor = i
		}
	case "enter", " ":
		return m.selectCard()
	}
	return m
}
