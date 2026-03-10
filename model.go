package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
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
			Foreground(subtle).
			MarginTop(1)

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

type model struct {
	state      state
	searchMode bool
	showStyle  bool
	fonts      []fontFamily
	filtered   []fontFamily
	cursor     int
	offset     int
	search     textinput.Model
	err        error
	width      int
	height     int
}

func newModel() model {
	ti := textinput.New()
	ti.Placeholder = "Search fonts… (/ to start)"
	ti.CharLimit = 64

	return model{
		state:  stateLoading,
		search: ti,
	}
}

// ── Init / Update ─────────────────────────────────────────────────────────────

func (m model) Init() tea.Cmd {
	return tea.Batch(loadFonts, textinput.Blink)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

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
		if m.searchMode {
			switch msg.String() {
			case "esc":
				m.searchMode = false
				m.search.Blur()
				return m, nil
			default:
				var cmd tea.Cmd
				m.search, cmd = m.search.Update(msg)
				m.applyFilter()
				return m, cmd
			}
		}

		switch msg.String() {
		case "/":
			m.searchMode = true
			m.search.Focus()
			return m, textinput.Blink

		case "s":
			m.showStyle = !m.showStyle

		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				if m.cursor < m.offset {
					m.offset--
				}
			}

		case "down", "j":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
				visibleRows := m.listHeight()
				if m.cursor >= m.offset+visibleRows {
					m.offset++
				}
			}

		case "pgup":
			m.cursor -= m.listHeight()
			if m.cursor < 0 {
				m.cursor = 0
			}
			m.offset = m.cursor

		case "pgdown":
			m.cursor += m.listHeight()
			if m.cursor >= len(m.filtered) {
				m.cursor = len(m.filtered) - 1
			}
			if m.cursor >= m.offset+m.listHeight() {
				m.offset = m.cursor - m.listHeight() + 1
			}

		case "g":
			m.cursor = 0
			m.offset = 0

		case "G":
			m.cursor = len(m.filtered) - 1
			m.offset = max(0, m.cursor-m.listHeight()+1)

		case "ctrl+u":
			half := m.listHeight() / 2
			m.cursor -= half
			if m.cursor < 0 {
				m.cursor = 0
			}
			if m.cursor < m.offset {
				m.offset = m.cursor
			}

		case "ctrl+d":
			half := m.listHeight() / 2
			m.cursor += half
			if m.cursor >= len(m.filtered) {
				m.cursor = len(m.filtered) - 1
			}
			if m.cursor >= m.offset+m.listHeight() {
				m.offset = m.cursor - m.listHeight() + 1
			}
		}
	}

	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	return m, cmd
}

func (m *model) applyFilter() {
	q := strings.TrimSpace(m.search.Value())
	if q == "" {
		m.filtered = make([]fontFamily, len(m.fonts))
		copy(m.filtered, m.fonts)
	} else {
		matches := fuzzy.FindFrom(q, fontSource(m.fonts))
		m.filtered = make([]fontFamily, len(matches))
		for i, match := range matches {
			m.filtered[i] = m.fonts[match.Index]
		}
	}
	// reset cursor when filter changes
	m.cursor = 0
	m.offset = 0
}

type fontSource []fontFamily

func (s fontSource) String(i int) string {
	return s[i].family
}

func (s fontSource) Len() int {
	return len(s)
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
	visibleRows := m.listHeight()
	end := m.offset + visibleRows
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	if len(m.filtered) == 0 {
		b.WriteString(dimStyle.Render("No fonts match your search.") + "\n")
	}

	for i := m.offset; i < end; i++ {
		family := m.filtered[i].family

		if m.showStyle {
			if i == m.cursor {
				prefix := selectedStyle.Render("")
				b.WriteString(prefix + lipgloss.NewStyle().Foreground(highlight).Bold(true).Render(family) + "\n")
			} else {
				b.WriteString(normalStyle.Render(family) + "\n")
			}
			for _, style := range m.filtered[i].styles {
				b.WriteString(dimStyle.Render("  "+style) + "\n")
			}
		} else {
			if i == m.cursor {
				prefix := selectedStyle.Render("")
				b.WriteString(prefix + lipgloss.NewStyle().Foreground(highlight).Bold(true).Render(family) + "\n")
			} else {
				b.WriteString(normalStyle.Render(family) + "\n")
			}
		}
	}

	// ── Scrollbar hint ────────────────────────────────────────────────────────
	if len(m.filtered) > visibleRows {
		pct := int(float64(m.cursor+1) / float64(len(m.filtered)) * 100)
		b.WriteString(dimStyle.Render(fmt.Sprintf("── %d%% ──", pct)) + "\n")
	}

	// ── Footer / keybindings ──────────────────────────────────────────────────
	help := helpStyle.Render(" j/k · g/G · ctrl+u/d half-page · / search · s style · q quit")
	b.WriteString("\n" + help)

	return b.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
