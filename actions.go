package main

import (
	"fmt"

	"github.com/crung0/scoundrel-cli/internal/deck"
)

// action is something the player can do with a selected card.
type action int

const (
	actionAttack        action = iota // attack with no weapon equipped
	actionAttackWeapon                // attack with the equipped weapon
	actionAttackUnarmed               // attack without using the equipped weapon
	actionHeal
	actionEquip
	actionBack // close the menu without doing anything
)

func (a action) String() string {
	return [...]string{"Attack", "Attack with weapon", "Attack unarmed", "Heal", "Equip", "Back"}[a]
}

// option is an action as offered in the menu for a particular card.
type option struct {
	action   action
	disabled bool   // shown but can't be chosen
	note     string // explanation shown under the menu, if any
}

// options lists what can be done with the selected card, by suit: black cards
// are monsters to attack, hearts are potions to heal with, diamonds are
// weapons to equip. Back is always last. Returns nil if no card is selected.
func (m model) options() []option {
	if m.selected < 0 {
		return nil
	}
	c := m.hand[m.selected]
	var opts []option
	switch c.Suit {
	case deck.Hearts:
		o := option{action: actionHeal}
		if m.healedThisRoom {
			o.note = "You've already healed this room, so this heart will just be discarded."
		}
		opts = append(opts, o)
	case deck.Diamonds:
		o := option{action: actionEquip}
		if m.weapon != nil {
			o.note = fmt.Sprintf("Equipping discards %v and the cards it attacked.", *m.weapon)
		}
		opts = append(opts, o)
	default: // Spades, Clubs
		if m.weapon == nil {
			opts = append(opts, option{action: actionAttack})
			break
		}
		o := option{action: actionAttackWeapon}
		if !m.canUseWeapon(c) {
			o.disabled = true
			o.note = fmt.Sprintf("%v can only attack cards lower than %v.", *m.weapon, m.slain[len(m.slain)-1])
		}
		opts = append(opts, o, option{action: actionAttackUnarmed})
	}
	return append(opts, option{action: actionBack})
}
