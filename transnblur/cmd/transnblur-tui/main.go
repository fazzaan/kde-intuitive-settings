package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	trblcore "transnblur/internal/transnblur-core"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	styleTitle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	styleGroup     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("255"))
	styleSelected  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	styleChildLive = lipgloss.NewStyle().Foreground(lipgloss.Color("117"))
	styleDim       = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	styleInfo      = lipgloss.NewStyle().Foreground(lipgloss.Color("110"))
	stylePrompt    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	styleErr       = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	styleBarFill   = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	styleBarChild  = lipgloss.NewStyle().Foreground(lipgloss.Color("117"))
	styleBarDim    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleBadgeInd  = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
)

type settingItem struct {
	id    string
	label string
	min   int
	max   int
	step  int
	unit  string
	val   int
}

type group struct {
	label       string
	effectName  string // KWin effect toggled by 'e'
	kcmSummary  string // Shown on ℹ line when header is selected
	enabled     bool
	expanded    bool
	independent bool
	level       int // 0..100 linked master slider
	children    []settingItem
	applyLinked func(kw *trblcore.KWinClient, level int, children []settingItem) error
	syncLevel   func(children []settingItem) int
}

type rowRef struct {
	groupIdx int
	childIdx int // -1 means group header
}

type model struct {
	kw          *trblcore.KWinClient
	groups      []group
	snapshot    map[string]string
	cursor      int
	confirmExit bool
	errMsg      string
	status      string
}

func readIntSetting(id string, fallback int) int {
	if _, val, _, err := trblcore.GetSetting(id); err == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
			return n
		}
	}
	return fallback
}

func initialModel(kw *trblcore.KWinClient) model {
	groups := []group{
		{
			label:      "Blur Intensity",
			effectName: "blur",
			kcmSummary: "Linked group: Window Management → Desktop Effects → Blur (strength + inverse noise)",
			children: []settingItem{
				{id: "blur.strength", label: "blur.strength", min: 1, max: 15, step: 1, unit: "/15", val: readIntSetting("blur.strength", 10)},
				{id: "blur.noise", label: "blur.noise", min: 0, max: 14, step: 1, unit: "/14", val: readIntSetting("blur.noise", 0)},
				{id: "blur.saturation", label: "blur.saturation", min: 0, max: 200, step: 5, unit: "%", val: readIntSetting("blur.saturation", 100)},
			},
			applyLinked: func(kw *trblcore.KWinClient, level int, children []settingItem) error {
				t, err := trblcore.SetLinkedBlur(kw, level)
				if err != nil {
					return err
				}
				children[0].val = t.Strength
				children[1].val = t.Noise
				return nil
			},
			syncLevel: func(children []settingItem) int {
				return ((children[0].val - 1) * 100) / 14
			},
		},
		{
			label:      "Menu Opacity",
			effectName: "translucency",
			kcmSummary: "Linked group: Desktop Effects → Translucency  +  Colours & Themes → Application Style → Breeze",
			children: []settingItem{
				{id: "breeze.menu_opacity", label: "breeze.menu_opacity", min: 0, max: 100, step: 5, unit: "%", val: readIntSetting("breeze.menu_opacity", 45)},
				{id: "translucency.menus", label: "translucency.menus", min: 0, max: 100, step: 5, unit: "%", val: readIntSetting("translucency.menus", 70)},
				{id: "translucency.dropdowns", label: "translucency.dropdowns", min: 0, max: 100, step: 5, unit: "%", val: readIntSetting("translucency.dropdowns", 80)},
				{id: "translucency.popups", label: "translucency.popups", min: 0, max: 100, step: 5, unit: "%", val: readIntSetting("translucency.popups", 80)},
			},
			applyLinked: func(kw *trblcore.KWinClient, level int, children []settingItem) error {
				t, err := trblcore.SetLinkedMenuOpacity(kw, level)
				if err != nil {
					return err
				}
				children[0].val = t.BreezeOpacity
				children[1].val = t.Menus
				children[2].val = t.Dropdowns
				children[3].val = t.Popups
				return nil
			},
			syncLevel: func(children []settingItem) int {
				return children[0].val
			},
		},
	}

	// Capture snapshot for revert/dirty check and probe live effect states.
	snap := make(map[string]string)
	for i := range groups {
		g := &groups[i]
		g.level = g.syncLevel(g.children)
		if loaded, err := kw.IsEffectLoaded(g.effectName); err == nil {
			g.enabled = loaded
		}
		for _, ch := range g.children {
			snap[ch.id] = strconv.Itoa(ch.val)
		}
	}

	return model{
		kw:       kw,
		groups:   groups,
		snapshot: snap,
	}
}

func (m model) visibleRows() []rowRef {
	var rows []rowRef
	for gi, g := range m.groups {
		rows = append(rows, rowRef{groupIdx: gi, childIdx: -1})
		if g.expanded {
			for ci := range g.children {
				rows = append(rows, rowRef{groupIdx: gi, childIdx: ci})
			}
		}
	}
	return rows
}

func (m model) isDirty() bool {
	for _, g := range m.groups {
		for _, ch := range g.children {
			if orig, ok := m.snapshot[ch.id]; ok && orig != strconv.Itoa(ch.val) {
				return true
			}
		}
	}
	return false
}

func (m *model) applyMap(values map[string]string, label string) {
	for gi := range m.groups {
		g := &m.groups[gi]
		for ci := range g.children {
			ch := &g.children[ci]
			raw, ok := values[ch.id]
			if !ok {
				continue
			}
			if err := trblcore.SetSetting(m.kw, ch.id, raw); err != nil {
				m.errMsg = err.Error()
				return
			}
			if n, err := strconv.Atoi(raw); err == nil {
				ch.val = n
			}
		}
		g.level = g.syncLevel(g.children)
	}
	m.status = label
}

func (m *model) revertToSnapshot() {
	m.applyMap(m.snapshot, "Reverted all changes to session start")
}

func (m *model) resetToDefaults() {
	defaults := make(map[string]string)
	for _, g := range m.groups {
		for _, ch := range g.children {
			if spec, ok := trblcore.Registry[ch.id]; ok {
				defaults[ch.id] = spec.Default
			}
		}
	}
	m.applyMap(defaults, "Reset all settings to system defaults")
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	key := keyMsg.String()

	if m.confirmExit {
		switch key {
		case "s", "enter":
			return m, tea.Quit
		case "r":
			m.revertToSnapshot()
			return m, tea.Quit
		case "c", "esc":
			m.confirmExit = false
			m.status = "Exit cancelled"
		}
		return m, nil
	}

	rows := m.visibleRows()
	if m.cursor >= len(rows) {
		m.cursor = len(rows) - 1
	}
	cur := rows[m.cursor]
	g := &m.groups[cur.groupIdx]
	m.errMsg = ""

	switch key {
	case "ctrl+c", "q":
		if m.isDirty() {
			m.confirmExit = true
			return m, nil
		}
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		if m.cursor < len(rows)-1 {
			m.cursor++
		}

	case "enter", " ":
		if cur.childIdx == -1 {
			g.expanded = !g.expanded
		}

	case "e":
		next := !g.enabled
		if err := trblcore.SetEffectEnabled(m.kw, g.effectName, next, true); err != nil {
			m.errMsg = err.Error()
		} else {
			g.enabled = next
			m.status = fmt.Sprintf("%s effect: %v", g.effectName, next)
		}

	case "u":
		g.independent = !g.independent
		if g.independent {
			g.expanded = true
		}

	case "r":
		m.revertToSnapshot()

	case "d":
		m.resetToDefaults()

	case "left", "h", "right", "l":
		dir := 1
		if key == "left" || key == "h" {
			dir = -1
		}
		if cur.childIdx == -1 {
			g.level = clamp(g.level+(dir*5), 0, 100)
			if err := g.applyLinked(m.kw, g.level, g.children); err != nil {
				m.errMsg = err.Error()
			} else {
				m.status = fmt.Sprintf("Applied linked %s %d%%", g.label, g.level)
			}
		} else if g.independent {
			ch := &g.children[cur.childIdx]
			ch.val = clamp(ch.val+(dir*ch.step), ch.min, ch.max)
			if err := trblcore.SetSetting(m.kw, ch.id, strconv.Itoa(ch.val)); err != nil {
				m.errMsg = err.Error()
			} else {
				m.status = fmt.Sprintf("%s = %d%s", ch.id, ch.val, ch.unit)
			}
		}
	}

	return m, nil
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func renderBar(val, min, max, width int, style lipgloss.Style) string {
	ratio := float64(val-min) / float64(max-min)
	filled := clamp(int(ratio*float64(width)), 0, width)
	return style.Render(strings.Repeat("█", filled) + strings.Repeat("░", width-filled))
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString(styleTitle.Render("transnblur — Transparency & Blur"))
	b.WriteString("\n\n")

	rows := m.visibleRows()
	for i, ref := range rows {
		g := m.groups[ref.groupIdx]
		if ref.childIdx == -1 && i > 0 {
			b.WriteString("\n")
		}

		prefix := "  "
		if i == m.cursor {
			prefix = styleSelected.Render("❯ ")
		}

		var line string
		if ref.childIdx == -1 {
			tri := "▸"
			if g.expanded {
				tri = "▾"
			}
			chk := "[ ]"
			barStyle := styleBarDim
			if g.enabled {
				chk = "[x]"
				barStyle = styleBarFill
			}
			badge := styleDim.Render("[linked]")
			if g.independent {
				badge = styleBadgeInd.Render("[independent]")
			}
			line = fmt.Sprintf("%s %s %s %s %3d%%  %s",
				tri, chk, styleGroup.Render(fmt.Sprintf("%-16s", g.label)),
				renderBar(g.level, 0, 100, 16, barStyle), g.level, badge)
		} else {
			ch := g.children[ref.childIdx]
			conn := "├─"
			if ref.childIdx == len(g.children)-1 {
				conn = "└─"
			}
			barStyle := styleBarDim
			if g.independent {
				barStyle = styleBarChild
			}
			text := fmt.Sprintf("   %s %-22s %s %3d%s", conn, ch.label, renderBar(ch.val, ch.min, ch.max, 16, barStyle), ch.val, ch.unit)
			if g.independent {
				line = styleChildLive.Render(text)
			} else {
				line = styleDim.Render(text)
			}
		}
		b.WriteString(prefix + line + "\n")
	}

	b.WriteString("\n")
	if m.confirmExit {
		b.WriteString(stylePrompt.Render("Unsaved changes — [s] Save & quit   [r] Revert & quit   [c] Cancel"))
		b.WriteString("\n")
		return b.String()
	}

	if m.cursor < len(rows) {
		cur := rows[m.cursor]
		if cur.childIdx == -1 {
			b.WriteString(styleInfo.Render("ℹ " + m.groups[cur.groupIdx].kcmSummary))
		} else if spec, ok := trblcore.Registry[m.groups[cur.groupIdx].children[cur.childIdx].id]; ok && spec.KCMPath != "" {
			b.WriteString(styleInfo.Render("ℹ " + spec.KCMPath))
		}
		b.WriteString("\n")
	}

	if m.errMsg != "" {
		b.WriteString(styleErr.Render("error: " + m.errMsg))
		b.WriteString("\n")
	} else if m.status != "" {
		b.WriteString(styleDim.Render(m.status))
		b.WriteString("\n")
	}

	b.WriteString("\n" + styleDim.Render("↑/↓ move  ←/→ adjust  enter expand  e toggle effect  u independent  r revert  d defaults  q quit"))
	b.WriteString("\n")
	return b.String()
}

func main() {
	kw, err := trblcore.NewKWinClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer kw.Close()

	p := tea.NewProgram(initialModel(kw), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
