package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/crung0/scoundrel-cli/internal/highscore"
)

// version is set at build time by GoReleaser (-ldflags "-X main.version=...").
var version = "dev"

// buildVersion returns the release version, falling back to the module version
// recorded by `go install` when the binary wasn't built by GoReleaser.
func buildVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Play the Scoundrel solo card game in your terminal.\n\nUsage: %s [--version]\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("scoundrel", buildVersion())
		return
	}

	m := initialModel()
	if path, err := highscore.DefaultPath(); err == nil {
		m.scores = highscore.New(path)
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
