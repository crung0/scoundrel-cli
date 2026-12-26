# scoundrel-cli

Play Scoundrel, the solo card game, in your terminal. Built in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

Scoundrel was designed by Zach Gage and Kurt Bieg. This is an unofficial version, and a couple of its rules differ from the original (see [Rules](#rules)).

## Install

### Homebrew (macOS and Linux)

```sh
brew install crung0/tap/scoundrel
```

### Install script (macOS and Linux)

```sh
curl -fsSL https://raw.githubusercontent.com/crung0/scoundrel-cli/main/install.sh | sh
```

The script downloads the latest release for your system, checks it against the release's checksums, and puts `scoundrel` in `/usr/local/bin`, or in `~/.local/bin` if `/usr/local/bin` isn't writable. To change where it goes, set `SCOUNDREL_INSTALL_DIR`. To install a specific version, set `SCOUNDREL_VERSION`, for example `SCOUNDREL_VERSION=v0.1.0`.

### Download a build

Builds for macOS, Linux and Windows are on the [releases page](https://github.com/crung0/scoundrel-cli/releases). The builds aren't signed with an Apple Developer ID, so if macOS blocks one you downloaded in a browser, clear the quarantine flag first:

```sh
xattr -d com.apple.quarantine ./scoundrel
```

### With Go

```sh
go install github.com/crung0/scoundrel-cli@latest
```

This needs Go 1.23 or newer and installs the command as `scoundrel-cli`.

## Run

```sh
scoundrel
```

`scoundrel --version` prints the installed version. The game needs a terminal window at least 85 columns wide and 35 rows tall.

## How to play

You explore a dungeon made from a shuffled deck, one room at a time. Each room is 4 cards. Try to defeat every monster before your health runs out.

### The cards

The deck is a standard 52-card deck with the red face cards and red aces removed, leaving 44 cards.

| Cards | What they are | What they do |
| --- | --- | --- |
| ♠ Spades and ♣ clubs | Monsters | Attacking one costs health equal to its value. |
| ♦ Diamonds | Weapons | Equip one to reduce the damage monsters do. |
| ♥ Hearts | Health potions | Restore health equal to their value. |

Card values are 2–10 for number cards, then J = 11, Q = 12, K = 13 and A = 14.

### Rules

- **Health:** you start with 20, which is also the maximum.
- **Rooms:** in each room you either run or take 3 actions. An action is attacking, healing or equipping.
- **Running:** running puts all 4 cards at the bottom of the deck and deals a new room. You can't run twice in a row, and you can't run once you've taken an action in the room.
- **Next room:** after 3 actions you move on. The card you didn't play stays, and 3 new cards fill the room.
- **Attacking unarmed:** you take damage equal to the monster's full value.
- **Attacking with a weapon:** you take the monster's value minus the weapon's value, and never less than 0. The monster is stacked on the weapon.
- **Weapon limit:** once a weapon has attacked a monster, it can only attack monsters lower than the last one it attacked. You can always choose to attack unarmed instead.
- **Equipping:** equipping a new weapon discards the old one along with the monsters stacked on it.
- **Healing:** only one heart heals per room. Using another heart in the same room still counts as an action, but it's discarded without healing.
- **Winning:** you win when no monsters are left in the room or the deck.
- **Losing:** you lose when your health reaches 0.

These rules differ from the original Scoundrel in two places:

- **Winning:** the original has you play through the whole deck. Here the game ends as soon as the last monster is defeated.
- **Weapon limit:** the original lets a weapon attack a monster of equal value to the last one. Here the next monster must be strictly lower.

### Scoring

- **If you die,** your score is your health (0) minus the total value of every monster still in the room and the deck, so it's negative.
- **If you win,** your score is your remaining health. If your health is 20 and the last card you played was a heart, that heart's value is added.

At the end of each game, your score is compared with your saved high score and replaces it if it's higher. The high score is saved in `scoundrel/highscore.json` in your user config folder:

| System | Folder |
| --- | --- |
| macOS | `~/Library/Application Support` |
| Linux | `~/.config` |
| Windows | `%AppData%` |

Delete that file to reset your high score.

## Controls

| Key | What it does |
| --- | --- |
| `←` `→` or `h` `l` | Move between cards, or between options once a card is selected |
| `1`–`4` | Jump to a card |
| `enter` or `space` | Select a card, or confirm an option |
| `esc` | Close a card's options without acting |
| `r` | Run from the room, or go to the next room once it's cleared |
| `n` | Start a new game after winning or losing |
| `q` or `ctrl+c` | Quit |

When you select a card, its options show how much health each one would cost or restore. The health bar previews the result.

## Development

```sh
go run .        # play from a clone
go test ./...   # run the tests
```

### Releasing

Push a version tag to publish a release:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The [release workflow](.github/workflows/release.yml) runs [GoReleaser](https://goreleaser.com) with [`.goreleaser.yaml`](.goreleaser.yaml). It builds every platform, publishes a GitHub Release with the archives and checksums, and updates the Homebrew cask in [crung0/homebrew-tap](https://github.com/crung0/homebrew-tap). The workflow needs a `HOMEBREW_TAP_TOKEN` secret that can push to the tap repo.

### Code

- [`model.go`](model.go): the game state and rules.
- [`actions.go`](actions.go): the options offered for each card.
- [`view.go`](view.go): everything drawn on screen.
- [`internal/deck`](internal/deck): the cards and the deck.
- [`internal/highscore`](internal/highscore): saving and loading the high score.
