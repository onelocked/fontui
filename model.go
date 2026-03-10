package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/junegunn/fzf/src/algo"
	"github.com/junegunn/fzf/src/util"
)

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	subtle    = lipgloss.AdaptiveColor{Light: "#9B9B9B", Dark: "#585858"}
	highlight = lipgloss.AdaptiveColor{Light: "#874BFD", Dark: "#C8A2FF"}
	accent    = lipgloss.AdaptiveColor{Light: "#F25D94", Dark: "#F25D94"}

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.AdaptiveColor{Light: "#1A1A2E", Dark: "#E8E8F0"}).
			MarginBottom(1)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(subtle).
			Italic(true)

	selectedStyle = lipgloss.NewStyle().
			Foreground(highlight).
			Bold(true).
			PaddingLeft(2).
			SetString("▸ ")

	normalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#333333", Dark: "#CCCCCC"}).
			PaddingLeft(4)

	dimStyle = lipgloss.NewStyle().
			Foreground(subtle).
			PaddingLeft(4)

	counterStyle = lipgloss.NewStyle().
			Foreground(accent).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(subtle)

	activeStyle = lipgloss.NewStyle().
			Foreground(accent).
			Bold(true)

	glowStyle = lipgloss.NewStyle().
			Foreground(highlight).
			Bold(true)

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.AdaptiveColor{Light: "#D0C0FF", Dark: "#5A4A8A"}).
			Padding(0, 1)

	loadingStyle = lipgloss.NewStyle().
			Foreground(highlight).
			Bold(true).
			Italic(true)
)

// ── Model ─────────────────────────────────────────────────────────────────────

type state int

const (
	stateLoading state = iota
	stateBrowsing
	stateError
	stateSearch
)

type clearGlowMsg string
type fuzzySelectMsg int // No longer used, but kept to minimize changes for now

type model struct {
	state       state
	searchMode  bool
	showStyle   bool
	showMono    bool
	fonts       []fontFamily
	filtered    []fontFamily
	cursor      int
	offset      int
	search      textinput.Model
	err         error
	width       int
	height      int
	pressedKeys map[string]bool
}

func newModel() model {
	ti := textinput.New()
	ti.Placeholder = "Search fonts… (/ to start)"
	ti.CharLimit = 64

	return model{
		state:       stateLoading,
		search:      ti,
		pressedKeys: make(map[string]bool),
	}
}

// ── Init / Update ─────────────────────────────────────────────────────────────

func (m model) Init() tea.Cmd {
	return tea.Batch(loadFonts, textinput.Blink)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case clearGlowMsg:
		delete(m.pressedKeys, string(msg))
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case fontsLoadedMsg:
		if msg.err != nil {
			m.state = stateError
			m.err = msg.err
			return m, nil
		}
		m.fonts = msg.fonts
		m.filtered = msg.fonts
		m.state = stateBrowsing
		return m, nil

	case tea.KeyMsg:
		key := msg.String()
		m.pressedKeys[key] = true
		cmds = append(cmds, clearGlow(key))

		if m.searchMode {
			switch key {
			case "esc":
				m.searchMode = false
				m.search.Blur()
				return m, tea.Batch(cmds...)
			case "enter":
				m.searchMode = false
				m.search.Blur()
				return m, tea.Batch(cmds...)
			default:
				var cmd tea.Cmd
				m.search, cmd = m.search.Update(msg)
				m.applyFilter()
				return m, tea.Batch(append(cmds, cmd)...)
			}
		}

		switch key {
		case "/":
			m.searchMode = true
			m.search.Focus()
			return m, tea.Batch(append(cmds, textinput.Blink)...)

		case "s":

			m.showStyle = !m.showStyle

		case "m":
			m.showMono = !m.showMono
			m.applyFilter()

		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				if m.cursor < m.offset {
					m.offset = m.cursor
				}
			}

		case "down", "j":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
				// If the cursor is below the visible range, adjust offset
				for {
					visible := m.visibleCount()
					if m.cursor < m.offset+visible {
						break
					}
					m.offset++
				}
			}

		case "pgup":
			m.cursor -= m.visibleCount()
			if m.cursor < 0 {
				m.cursor = 0
			}
			m.offset = m.cursor

		case "pgdown":
			visible := m.visibleCount()
			m.cursor += visible
			if m.cursor >= len(m.filtered) {
				m.cursor = len(m.filtered) - 1
			}
			// Adjust offset to show the new cursor
			for {
				v := m.visibleCount()
				if m.cursor < m.offset+v {
					break
				}
				m.offset++
			}

		case "g":
			m.cursor = 0
			m.offset = 0

		case "G":
			m.cursor = len(m.filtered) - 1
			// Adjust offset to show the last item
			for {
				v := m.visibleCount()
				if m.cursor < m.offset+v {
					break
				}
				m.offset++
			}

		case "ctrl+u":
			half := m.visibleCount() / 2
			m.cursor -= half
			if m.cursor < 0 {
				m.cursor = 0
			}
			if m.cursor < m.offset {
				m.offset = m.cursor
			}

		case "ctrl+d":
			half := m.visibleCount() / 2
			m.cursor += half
			if m.cursor >= len(m.filtered) {
				m.cursor = len(m.filtered) - 1
			}
			for {
				v := m.visibleCount()
				if m.cursor < m.offset+v {
					break
				}
				m.offset++
			}
		}
	}

	return m, tea.Batch(cmds...)
}

func clearGlow(key string) tea.Cmd {
	return tea.Tick(time.Millisecond*200, func(t time.Time) tea.Msg {
		return clearGlowMsg(key)
	})
}

func (m model) visibleCount() int {
	h := m.listHeight()
	count := 0
	lines := 0
	for i := m.offset; i < len(m.filtered); i++ {
		itemHeight := 1
		if m.showStyle {
			itemHeight += len(m.filtered[i].styles)
		}
		if lines+itemHeight > h {
			if count == 0 {
				return 1 // Always show at least one
			}
			break
		}
		lines += itemHeight
		count++
	}
	return count
}

func (m *model) applyFilter() {
	q := strings.TrimSpace(m.search.Value())
	
	type result struct {
		font  fontFamily
		score int
	}
	var results []result
	
	slab := util.MakeSlab(100*1024, 2048)
	pattern := []rune(q)

	for _, f := range m.fonts {
		// First check mono filter if active
		if m.showMono && !f.isMono {
			continue
		}

		if q == "" {
			results = append(results, result{font: f, score: 0})
		} else {
			chars := util.ToChars([]byte(f.family))
			res, _ := algo.FuzzyMatchV2(false, true, true, &chars, pattern, true, slab)
			if res.Score > 0 {
				results = append(results, result{font: f, score: res.Score})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].score != results[j].score {
			return results[i].score > results[j].score
		}
		return strings.ToLower(results[i].font.family) < strings.ToLower(results[j].font.family)
	})

	m.filtered = make([]fontFamily, len(results))
	for i, res := range results {
		m.filtered[i] = res.font
	}
	// reset cursor when filter changes
	m.cursor = 0
	m.offset = 0
}

func (m model) listHeight() int {
	// header (~5) + search box (~3) + footer (~3)
	reserved := 11
	h := m.height - reserved
	if h < 1 {
		h = 1
	}
	return h
}

// ── View ──────────────────────────────────────────────────────────────────────

func (m model) View() string {
	switch m.state {
	case stateLoading:
		return "\n\n  " + loadingStyle.Render("  Loading system fonts…") + "\n"
	case stateError:
		return fmt.Sprintf("\n\n  Error: %v\n\n  Make sure fontconfig is installed (fc-list).\n\n  Press q to quit.\n", m.err)
	}

	var b strings.Builder

	// ── Header ────────────────────────────────────────────────────────────────
	title := titleStyle.Render("  Font Browser")
	count := counterStyle.Render(fmt.Sprintf("%d", len(m.filtered)))
	total := subtitleStyle.Render(fmt.Sprintf(" / %d fonts", len(m.fonts)))
	b.WriteString(fmt.Sprintf("%s  %s%s\n", title, count, total))

	// ── Search ────────────────────────────────────────────────────────────────
	searchBox := borderStyle.Width(m.width - 4).Render(m.search.View())
	b.WriteString(searchBox + "\n\n")

	// ── Font list ─────────────────────────────────────────────────────────────
	visibleHeight := m.listHeight()
	linesRendered := 0
	
	if len(m.filtered) == 0 {
		b.WriteString(dimStyle.Render("No fonts match your search.") + "\n")
		linesRendered++
	}

	for i := m.offset; i < len(m.filtered); i++ {
		itemHeight := 1
		if m.showStyle {
			itemHeight += len(m.filtered[i].styles)
		}

		if linesRendered+itemHeight > visibleHeight && linesRendered > 0 {
			break
		}

		family := m.filtered[i].family
		if i == m.cursor {
			prefix := selectedStyle.Render("")
			b.WriteString(prefix + lipgloss.NewStyle().Foreground(highlight).Bold(true).Render(family) + "\n")
		} else {
			b.WriteString(normalStyle.Render(family) + "\n")
		}
		linesRendered++

		if m.showStyle {
			for _, style := range m.filtered[i].styles {
				b.WriteString(dimStyle.Render("  "+style) + "\n")
				linesRendered++
			}
		}
	}

	// Fill remaining space with empty lines to keep footer at the bottom
	for linesRendered < visibleHeight {
		b.WriteString("\n")
		linesRendered++
	}

	// ── Scrollbar hint ────────────────────────────────────────────────────────
	if len(m.filtered) > 0 {
		pct := int(float64(m.cursor+1) / float64(len(m.filtered)) * 100)
		b.WriteString(dimStyle.Render(fmt.Sprintf("── %d%% ──", pct)) + "\n")
	}

	// ── Footer / keybindings ──────────────────────────────────────────────────
	styleKey := func(key string, label string, active bool) string {
		s := helpStyle
		if m.pressedKeys[key] {
			s = glowStyle
		} else if active {
			s = activeStyle
		}
		return s.Render(label)
	}

	sep := helpStyle.Render(" · ")
	var footer strings.Builder
	footer.WriteString(styleKey("j", "j", false) + helpStyle.Render("/") + styleKey("k", "k", false))
	footer.WriteString(sep)
	footer.WriteString(styleKey("g", "g", false) + helpStyle.Render("/") + styleKey("G", "G", false))
	footer.WriteString(sep)
	footer.WriteString(styleKey("ctrl+u", "ctrl+u", false) + helpStyle.Render("/") + styleKey("ctrl+d", "d", false) + helpStyle.Render(" half-page"))
	footer.WriteString(sep)
	footer.WriteString(styleKey("/", "/", m.searchMode) + helpStyle.Render(" search"))
	footer.WriteString(sep)
	footer.WriteString(styleKey("s", "s", m.showStyle) + helpStyle.Render(" style"))
	footer.WriteString(sep)
	footer.WriteString(styleKey("m", "m", m.showMono) + helpStyle.Render(" mono"))
	footer.WriteString(sep)
	footer.WriteString(styleKey("q", "q", false) + helpStyle.Render(" quit"))

	b.WriteString("\n " + footer.String())

	return b.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
