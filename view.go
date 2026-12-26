package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/crung0/scoundrel-cli/internal/deck"
)

// Card content area, inside the border and padding.
const (
	cardInnerWidth  = 11
	cardInnerHeight = 8
	cardWidth       = cardInnerWidth + 4 // content plus padding and border

	// How much of each covered card shows in the weapon stack: enough for
	// the border, padding and a rank like "10♠".
	staggerWidth = 5
)

// Large suit pictures drawn with half-block characters, 7 columns by 4 rows.
var suitArt = map[deck.Suit][]string{
	deck.Spades: {
		"  ▄█▄  ",
		"▄█████▄",
		"▀██▀██▀",
		"  ▄█▄  ",
	},
	deck.Hearts: {
		"▄██▄██▄",
		"███████",
		" ▀███▀ ",
		"   ▀   ",
	},
	deck.Diamonds: {
		"  ▄█▄  ",
		"▄█████▄",
		" ▀███▀ ",
		"   ▀   ",
	},
	deck.Clubs: {
		"  ███  ",
		"███████",
		"▀▀ █ ▀▀",
		"  ▄█▄  ",
	},
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	helpStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	labelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("250"))

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1).
			Width(cardInnerWidth + 2).
			Height(cardInnerHeight)
	emptyCardStyle = cardStyle.BorderForeground(lipgloss.Color("238")).
			Foreground(lipgloss.Color("238"))

	// The card under the cursor gets a thick border in this color.
	highlightColor = lipgloss.Color("220")
	markerStyle    = lipgloss.NewStyle().Foreground(highlightColor).Bold(true)
	selectedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)

	redStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	blackStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

	healthFullStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	healthEmptyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
	// Health the highlighted attack would take away.
	healthLossStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("217"))
	// Health the highlighted heart would restore.
	healthGainStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	warningStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)

	pipFullStyle  = lipgloss.NewStyle().Foreground(highlightColor)
	pipEmptyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))

	buttonStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("62")).
			Padding(0, 2)
	// Action options: the one under the cursor uses activeOptionStyle.
	optionStyle         = buttonStyle.Bold(false).Foreground(lipgloss.Color("250")).Background(lipgloss.Color("237"))
	activeOptionStyle   = buttonStyle.Foreground(lipgloss.Color("16")).Background(highlightColor)
	disabledOptionStyle = optionStyle.Foreground(lipgloss.Color("240")).Strikethrough(true)
	disabledButtonStyle = optionStyle.Foreground(lipgloss.Color("240"))
	messageStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Italic(true)
	noteStyle           = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	newHighScoreStyle   = lipgloss.NewStyle().Foreground(highlightColor).Bold(true)

	wonStyle  = buttonStyle.Foreground(lipgloss.Color("16")).Background(lipgloss.Color("42")).Padding(1, 4)
	lostStyle = buttonStyle.Foreground(lipgloss.Color("230")).Background(lipgloss.Color("124")).Padding(1, 4)
)

func renderEmptyCard(label string) string {
	return emptyCardStyle.Render(lipgloss.Place(cardInnerWidth, cardInnerHeight, lipgloss.Center, lipgloss.Center, label))
}

func renderCard(c *deck.Card, highlighted bool) string {
	if c == nil {
		return renderEmptyCard("?")
	}
	ink := blackStyle
	if c.Suit.IsRed() {
		ink = redStyle
	}
	// Rank and small suit in the corners, large suit picture in the middle.
	corner := c.Rank.String() + c.Suit.String()
	art := lipgloss.JoinVertical(lipgloss.Left, suitArt[c.Suit]...)
	body := lipgloss.JoinVertical(lipgloss.Left,
		corner,
		"",
		lipgloss.PlaceHorizontal(cardInnerWidth, lipgloss.Center, art),
		"",
		lipgloss.PlaceHorizontal(cardInnerWidth, lipgloss.Right, corner),
	)
	style := cardStyle.BorderForeground(ink.GetForeground())
	if highlighted {
		style = style.Border(lipgloss.ThickBorder()).BorderForeground(highlightColor)
	}
	return style.Render(ink.Render(body))
}

// stagger overlaps rendered cards left to right, each one covering all but the
// first staggerWidth columns of the one before it. The last card shows in full.
func stagger(cards []string) string {
	split := make([][]string, len(cards))
	for i, c := range cards {
		split[i] = strings.Split(c, "\n")
	}
	last := split[len(split)-1]
	rows := make([]string, len(last))
	for r := range rows {
		var b strings.Builder
		for _, lines := range split[:len(split)-1] {
			b.WriteString(ansi.Truncate(lines[r], staggerWidth, ""))
		}
		b.WriteString(last[r])
		rows[r] = b.String()
	}
	return strings.Join(rows, "\n")
}

// renderEquipment draws the weapon with the cards it attacked staggered on top,
// so the weapon's rank and each attacked card's rank stay visible.
func (m model) renderEquipment() string {
	if m.weapon == nil {
		return renderEmptyCard("No weapon")
	}
	cards := []string{renderCard(m.weapon, false)}
	for _, c := range m.slain {
		cards = append(cards, renderCard(&c, false))
	}
	return stagger(cards)
}

// renderHealth draws a bar with one cell per health point. While an option
// that changes health is highlighted, the bar previews it with ▒ cells: light
// red for health an attack would take away, green for health a heart would
// restore. The result follows the arrow.
func (m model) renderHealth() string {
	h := max(0, min(m.health, maxHealth))
	change, ok := m.previewChange()
	loss := min(max(0, -change), h)
	gain := min(max(0, change), maxHealth-h)
	bar := healthFullStyle.Render(strings.Repeat("█", h-loss)) +
		healthLossStyle.Render(strings.Repeat("▒", loss)) +
		healthGainStyle.Render(strings.Repeat("▒", gain)) +
		healthEmptyStyle.Render(strings.Repeat("░", maxHealth-h-gain))
	text := fmt.Sprintf("%d/%d", m.health, maxHealth)
	if ok {
		text += fmt.Sprintf(" → %d/%d", max(0, m.health+change), maxHealth)
	}
	return fmt.Sprintf("%s  %s  %s", labelStyle.Render("Health"), bar, text)
}

// renderRoomStatus shows the room number, the actions left as pips, and whether
// the room's heal is used.
func (m model) renderRoomStatus() string {
	left := max(0, actionsPerRoom-m.actionsTaken)
	pips := make([]string, actionsPerRoom)
	for i := range pips {
		if i < left {
			pips[i] = pipFullStyle.Render("●")
		} else {
			pips[i] = pipEmptyStyle.Render("○")
		}
	}
	actions := fmt.Sprintf("%s %s %d left", labelStyle.Render("Actions"), strings.Join(pips, " "), left)
	if left == 0 {
		actions = fmt.Sprintf("%s %s none left: press r", labelStyle.Render("Actions"), strings.Join(pips, " "))
	}
	heal := "available"
	if m.healedThisRoom {
		heal = "used"
	}
	return fmt.Sprintf("%s %d   %s   %s %s",
		labelStyle.Render("Room"), m.room, actions, labelStyle.Render("Heal"), heal)
}

// renderOptions draws the selected card's options as buttons, with any notes below.
func (m model) renderOptions() string {
	opts := m.options()
	buttons := make([]string, len(opts))
	var notes []string
	for i, o := range opts {
		style := optionStyle
		switch {
		case o.disabled:
			style = disabledOptionStyle
		case i == m.actionCursor:
			style = activeOptionStyle
		}
		label := o.action.String()
		if change, ok := m.healthChange(o.action, m.hand[m.selected]); ok && !o.disabled {
			if o.action == actionHeal {
				label += fmt.Sprintf(" (+%d)", change)
			} else {
				label += fmt.Sprintf(" (-%d)", -change)
			}
		}
		buttons[i] = style.Render(label) + " "
		if o.note != "" {
			notes = append(notes, noteStyle.Render(o.note))
		}
	}
	if change, ok := m.previewChange(); ok && change < 0 && -change >= m.health {
		notes = append(notes, warningStyle.Render("This attack would kill you."))
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top,
		selectedStyle.Render(m.hand[m.selected].String()+": "),
		lipgloss.JoinHorizontal(lipgloss.Top, buttons...),
	)
	return lipgloss.JoinVertical(lipgloss.Left, append([]string{row}, notes...)...)
}

// renderHighScore shows the saved high score at the end of a game, or nothing
// if high scores are off.
func (m model) renderHighScore() string {
	switch {
	case m.scores == nil:
		return ""
	case m.best == nil:
		return noteStyle.Render("High score: …")
	case m.best.err != nil:
		return warningStyle.Render("Couldn't save the high score: " + m.best.err.Error())
	case m.best.isNew:
		return newHighScoreStyle.Render(fmt.Sprintf("New high score: %d!", m.best.best))
	default:
		return noteStyle.Render(fmt.Sprintf("High score: %d", m.best.best))
	}
}

// renderLeaveButton shows what r does right now: run, move on, or nothing.
func (m model) renderLeaveButton() string {
	switch {
	case m.canAdvance():
		return buttonStyle.Render("Next room (r)")
	case m.canRun():
		return buttonStyle.Render("Run (r)")
	default:
		return disabledButtonStyle.Render("Run (r)")
	}
}

func (m model) renderHand() string {
	// Always show handSize slots; empty ones render as blank cards.
	// Under each card is a marker line: ▲ for the cursor, a label for the chosen card.
	slots := make([]string, handSize)
	for i := range slots {
		var c *deck.Card
		if i < len(m.hand) {
			c = &m.hand[i]
		}
		highlighted := c != nil && i == m.cursor
		marker := ""
		switch {
		case c != nil && i == m.selected:
			marker = selectedStyle.Render("✓ selected")
		case highlighted:
			marker = markerStyle.Render("▲")
		}
		slots[i] = lipgloss.JoinVertical(lipgloss.Left,
			renderCard(c, highlighted),
			lipgloss.PlaceHorizontal(cardWidth, lipgloss.Center, marker),
		)
		if i < handSize-1 {
			slots[i] = lipgloss.JoinHorizontal(lipgloss.Top, slots[i], " ")
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, slots...)
}

func (m model) View() string {
	status := fmt.Sprintf("Cards in deck: %d • Discard: %d", m.deck.Len(), len(m.discard))

	// Below the hand: the selected card's options, or the last action's result.
	below := messageStyle.Render(m.message)
	help := "←/→ or 1-4: move • enter/space: select • r: run / next room • q: quit"
	if m.selected >= 0 {
		below = m.renderOptions()
		help = "←/→: choose option • enter/space: confirm • esc: back • r: run / next room • q: quit"
	}

	bottom := m.renderLeaveButton()
	if m.state != playing {
		banner := wonStyle.Render("You win!")
		if m.state == lost {
			banner = lostStyle.Render("You died.")
		}
		score, why := m.score()
		bottom = lipgloss.JoinHorizontal(lipgloss.Center,
			banner,
			"   ",
			lipgloss.JoinVertical(lipgloss.Left,
				titleStyle.Render(fmt.Sprintf("Score: %d", score)),
				noteStyle.Render(why),
				m.renderHighScore(),
			),
		)
		help = "n: new game • q: quit"
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("Scoundrel"),
		m.renderRoomStatus(),
		"",
		m.renderHand(),
		below,
		"",
		m.renderHealth(),
		"",
		labelStyle.Render("Weapon"),
		m.renderEquipment(),
		"",
		bottom,
		"",
		helpStyle.Render(status),
		helpStyle.Render(help),
	) + "\n"
}
