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
	out, err := exec.Command("fc-list", ":", "family", "style").Output()
	if err != nil {
		return fontsLoadedMsg{err: err}
	}

	families := make(map[string]map[string]bool)

	for _, line := range strings.Split(string(out), "\n") {
		idx := strings.Index(line, ":style=")
		if idx == -1 {
			continue
		}
		family := strings.TrimSpace(line[:idx])
		style := strings.TrimSpace(line[idx+7:])
		if family == "" || style == "" {
			continue
		}

		if families[family] == nil {
			families[family] = make(map[string]bool)
		}
		families[family][style] = true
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
