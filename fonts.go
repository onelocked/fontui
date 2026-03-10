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
	isMono bool
}

type fontsLoadedMsg struct {
	fonts []fontFamily
	err   error
}

func loadFonts() tea.Msg {
	// 1. Get monospaced font families
	monoOut, err := exec.Command("fc-list", ":mono", "family").Output()
	isMono := make(map[string]bool)
	if err == nil {
		for _, line := range strings.Split(string(monoOut), "\n") {
			family := strings.TrimSpace(strings.Split(line, ":")[0])
			if family != "" {
				isMono[family] = true
			}
		}
	}

	// 2. Get all fonts with family|style format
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
		fonts = append(fonts, fontFamily{
			family: family,
			styles: styleList,
			isMono: isMono[family],
		})
	}

	sort.Slice(fonts, func(i, j int) bool {
		return strings.ToLower(fonts[i].family) < strings.ToLower(fonts[j].family)
	})

	return fontsLoadedMsg{fonts: fonts}
}
