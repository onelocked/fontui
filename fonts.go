package main

import (
	"os/exec"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type fontFamily struct {
	family string
	styles []string
}

type fontsLoadedMsg struct {
	fonts []fontFamily
	err   error
}

func loadFonts() tea.Msg {
	// Use format to get "Family|Style" pairs clearly
	out, err := exec.Command("fc-list", "--format=%{family[0]}|%{style[0]}\n").Output()
	if err != nil {
		return fontsLoadedMsg{err: err}
	}

	families := make(map[string]map[string]bool)

	for _, line := range strings.Split(string(out), "\n") {
		parts := strings.Split(line, "|")
		if len(parts) < 2 {
			continue
		}
		family := strings.TrimSpace(parts[0])
		style := strings.TrimSpace(parts[1])
		
		if family == "" {
			continue
		}

		if families[family] == nil {
			families[family] = make(map[string]bool)
		}
		if style != "" {
			families[family][style] = true
		}
	}

	var fonts []fontFamily
	for family, styles := range families {
		styleList := make([]string, 0, len(styles))
		for style := range styles {
			styleList = append(styleList, style)
		}
		sort.Strings(styleList)
		fonts = append(fonts, fontFamily{family: family, styles: styleList})
	}

	sort.Slice(fonts, func(i, j int) bool {
		return strings.ToLower(fonts[i].family) < strings.ToLower(fonts[j].family)
	})

	return fontsLoadedMsg{fonts: fonts}
}
