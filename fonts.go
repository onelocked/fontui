package main

import (
	"os/exec"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type font struct {
	family string
	style  string
}

type fontsLoadedMsg struct {
	fonts []font
	err   error
}

func loadFonts() tea.Msg {
	out, err := exec.Command("fc-list", ":", "family", "style").Output()
	if err != nil {
		return fontsLoadedMsg{err: err}
	}

	seen := make(map[string]bool)
	var fonts []font

	for _, line := range strings.Split(string(out), "\n") {
		idx := strings.Index(line, ":style=")
		if idx == -1 {
			continue
		}
		family := strings.TrimSpace(line[:idx])
		style := strings.TrimSpace(line[idx+7:])
		if family == "" {
			continue
		}
		key := strings.ToLower(family)
		if !seen[key] {
			seen[key] = true
			fonts = append(fonts, font{family: family, style: style})
		}
	}

	sort.Slice(fonts, func(i, j int) bool {
		return strings.ToLower(fonts[i].family) < strings.ToLower(fonts[j].family)
	})

	return fontsLoadedMsg{fonts: fonts}
}
