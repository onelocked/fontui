package main

import (
	"os/exec"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type font struct {
	family string
}

type fontsLoadedMsg struct {
	fonts []font
	err   error
}

func loadFonts() tea.Msg {
	out, err := exec.Command("fc-list", ":", "family").Output()
	if err != nil {
		return fontsLoadedMsg{err: err}
	}

	seen := make(map[string]bool)
	var fonts []font

	for _, line := range strings.Split(string(out), "\n") {
		// fc-list can return comma-separated families per line
		for _, part := range strings.Split(line, ",") {
			name := strings.TrimSpace(part)
			if name == "" {
				continue
			}
			key := strings.ToLower(name)
			if !seen[key] {
				seen[key] = true
				fonts = append(fonts, font{family: name})
			}
		}
	}

	sort.Slice(fonts, func(i, j int) bool {
		return strings.ToLower(fonts[i].family) < strings.ToLower(fonts[j].family)
	})

	return fontsLoadedMsg{fonts: fonts}
}
