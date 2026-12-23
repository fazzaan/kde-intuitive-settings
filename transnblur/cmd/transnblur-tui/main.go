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
	styleErr       = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	styleBarFill   = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	styleBarChild  = lipgloss.NewStyle().Foreground(lipgloss.Color("117"))
	styleBarDim    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleBadgeInd  = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
)

type rowKind int

const (
	rowGroupBlur rowKind = iota
	rowChildBlurStrength
	rowChildBlurNoise
	rowGroupMenu
	rowChildBreezeOpacity
	rowChildTransMenus
	rowChildTransDropdowns
	rowChildTransPopups
)

type model struct {
	kw *trblcore.KWinClient

	cursor int
	errMsg string
	status string

	blurEnabled  bool
	blurExpanded bool
	blurUnlinked bool
	blurLevel    int // 0..100
	blurStrength int // 1..15
	blurNoise    int // 0..14

	translucencyEnabled bool
	menuExpanded        bool
	menuUnlinked        bool
	menuLevel           int // 0..100
	breezeOpacity       int // 0..100
	transMenus          int // 0..100
	transDropdowns      int // 0..100
	transPopups         int // 0..100
}

func initialModel(kw *trblcore.KWinClient) model {
	m := model{
		kw:             kw,
		blurLevel:      64,
		blurStrength:   10,
		blurNoise:      0,
		menuLevel:      45,
		breezeOpacity:  45,
		transMenus:     70,
		transDropdowns: 80,
		transPopups:    80,
	}

	readInt := func(id string, fallback int) int {
		if _, val, _, err := trblcore.GetSetting(id); err == nil {
			if n, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
				return n
			}
		}
		return fallback
	}

	m.blurStrength = readInt("blur.strength", m.blurStrength)
	m.blurNoise = readInt("blur.noise", m.blurNoise)
	m.blurLevel = ((m.blurStrength - 1) * 100) / 14

	m.breezeOpacity = readInt("breeze.menu_opacity", m.breezeOpacity)
	m.transMenus = readInt("translucency.menus", m.transMenus)
	m.transDropdowns = readInt("translucency.dropdowns", m.transDropdowns)
	m.transPopups = readInt("translucency.popups", m.transPopups)
	m.menuLevel = m.breezeOpacity

	// Probe live KWin effect states before returning the model.
	if loaded, err := kw.IsEffectLoaded("blur"); err == nil {
		m.blurEnabled = loaded
	}
	if loaded, err := kw.IsEffectLoaded("translucency"); err == nil {
		m.translucencyEnabled = loaded
	}

	return m
}

func (m model) visibleRows() []rowKind {
	rows := []rowKind{rowGroupBlur}
	if m.blurExpanded {
		rows = append(rows, rowChildBlurStrength, rowChildBlurNoise)
	}
	rows = append(rows, rowGroupMenu)
	if m.menuExpanded {
		rows = append(rows, rowChildBreezeOpacity, rowChildTransMenus, rowChildTransDropdowns, rowChildTransPopups)
	}
	return rows
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case tea.KeyMsg:
			rows := m.visibleRows()
			if m.cursor >= len(rows) {
				m.cursor = len(rows) - 1
			}
			current := rows[m.cursor]
			m.errMsg = ""

			switch msg.String() {
				case "ctrl+c", "q":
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
					switch current {
						case rowGroupBlur:
							m.blurExpanded = !m.blurExpanded
						case rowGroupMenu:
							m.menuExpanded = !m.menuExpanded
					}

						case "e":
							switch current {
								case rowGroupBlur, rowChildBlurStrength, rowChildBlurNoise:
									next := !m.blurEnabled
									if err := trblcore.SetEffectEnabled(m.kw, "blur", next, true); err != nil {
										m.errMsg = err.Error()
									} else {
										m.blurEnabled = next
										m.status = fmt.Sprintf("blur effect: %v", next)
									}
								case rowGroupMenu, rowChildBreezeOpacity, rowChildTransMenus, rowChildTransDropdowns, rowChildTransPopups:
									next := !m.translucencyEnabled
									if err := trblcore.SetEffectEnabled(m.kw, "translucency", next, true); err != nil {
										m.errMsg = err.Error()
									} else {
										m.translucencyEnabled = next
										m.status = fmt.Sprintf("translucency effect: %v", next)
									}
							}

								case "u":
									switch current {
										case rowGroupBlur, rowChildBlurStrength, rowChildBlurNoise:
											m.blurUnlinked = !m.blurUnlinked
											if m.blurUnlinked {
												m.blurExpanded = true // force expand so child sliders are visible
											}
										case rowGroupMenu, rowChildBreezeOpacity, rowChildTransMenus, rowChildTransDropdowns, rowChildTransPopups:
											m.menuUnlinked = !m.menuUnlinked
											if m.menuUnlinked {
												m.menuExpanded = true
											}
									}

										case "left", "h", "right", "l":
											delta := 5
											if msg.String() == "left" || msg.String() == "h" {
												delta = -5
											}
											m.adjust(current, delta)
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

func (m *model) adjust(row rowKind, delta int) {
	switch row {
		case rowGroupBlur:
			m.blurLevel = clamp(m.blurLevel+delta, 0, 100)
			t, err := trblcore.SetLinkedBlur(m.kw, m.blurLevel)
			if err != nil {
				m.errMsg = err.Error()
				return
			}
			m.blurStrength = t.Strength
			m.blurNoise = t.Noise
			m.status = fmt.Sprintf("Applied linked blur %d%%", m.blurLevel)

		case rowChildBlurStrength:
			if !m.blurUnlinked {
				return
			}
			step := 1
			if delta < 0 {
				step = -1
			}
			m.blurStrength = clamp(m.blurStrength+step, 1, 15)
			if err := trblcore.SetSetting(m.kw, "blur.strength", strconv.Itoa(m.blurStrength)); err != nil {
				m.errMsg = err.Error()
				return
			}
			m.status = fmt.Sprintf("blur.strength = %d", m.blurStrength)

		case rowChildBlurNoise:
			if !m.blurUnlinked {
				return
			}
			step := 1
			if delta < 0 {
				step = -1
			}
			m.blurNoise = clamp(m.blurNoise+step, 0, 14)
			if err := trblcore.SetSetting(m.kw, "blur.noise", strconv.Itoa(m.blurNoise)); err != nil {
				m.errMsg = err.Error()
				return
			}
			m.status = fmt.Sprintf("blur.noise = %d", m.blurNoise)

		case rowGroupMenu:
			m.menuLevel = clamp(m.menuLevel+delta, 0, 100)
			t, err := trblcore.SetLinkedMenuOpacity(m.kw, m.menuLevel)
			if err != nil {
				m.errMsg = err.Error()
				return
			}
			m.breezeOpacity = t.BreezeOpacity
			m.transMenus = t.Menus
			m.transDropdowns = t.Dropdowns
			m.transPopups = t.Popups
			m.status = fmt.Sprintf("Applied linked menu opacity %d%%", m.menuLevel)

		case rowChildBreezeOpacity:
			if !m.menuUnlinked {
				return
			}
			m.breezeOpacity = clamp(m.breezeOpacity+delta, 0, 100)
			if err := trblcore.SetSetting(m.kw, "breeze.menu_opacity", strconv.Itoa(m.breezeOpacity)); err != nil {
				m.errMsg = err.Error()
				return
			}
			m.status = fmt.Sprintf("breeze.menu_opacity = %d", m.breezeOpacity)

		case rowChildTransMenus:
			if !m.menuUnlinked {
				return
			}
			m.transMenus = clamp(m.transMenus+delta, 0, 100)
			if err := trblcore.SetSetting(m.kw, "translucency.menus", strconv.Itoa(m.transMenus)); err != nil {
				m.errMsg = err.Error()
				return
			}
			m.status = fmt.Sprintf("translucency.menus = %d", m.transMenus)

		case rowChildTransDropdowns:
			if !m.menuUnlinked {
				return
			}
			m.transDropdowns = clamp(m.transDropdowns+delta, 0, 100)
			if err := trblcore.SetSetting(m.kw, "translucency.dropdowns", strconv.Itoa(m.transDropdowns)); err != nil {
				m.errMsg = err.Error()
				return
			}
			m.status = fmt.Sprintf("translucency.dropdowns = %d", m.transDropdowns)

		case rowChildTransPopups:
			if !m.menuUnlinked {
				return
			}
			m.transPopups = clamp(m.transPopups+delta, 0, 100)
			if err := trblcore.SetSetting(m.kw, "translucency.popups", strconv.Itoa(m.transPopups)); err != nil {
				m.errMsg = err.Error()
				return
			}
			m.status = fmt.Sprintf("translucency.popups = %d", m.transPopups)
	}
}

func renderBar(val, min, max, width int, style lipgloss.Style) string {
	ratio := float64(val-min) / float64(max-min)
	filled := int(ratio * float64(width))
	filled = clamp(filled, 0, width)
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	return style.Render(bar)
}

func (m model) kcmInfo(row rowKind) string {
	switch row {
		case rowGroupBlur:
			return "Linked group: Window Management → Desktop Effects → Blur (strength + inverse noise)"
		case rowGroupMenu:
			return "Linked group: Desktop Effects → Translucency  +  Colours & Themes → Application Style → Breeze"
	}

	id := ""
	switch row {
		case rowChildBlurStrength:
			id = "blur.strength"
		case rowChildBlurNoise:
			id = "blur.noise"
		case rowChildBreezeOpacity:
			id = "breeze.menu_opacity"
		case rowChildTransMenus:
			id = "translucency.menus"
		case rowChildTransDropdowns:
			id = "translucency.dropdowns"
		case rowChildTransPopups:
			id = "translucency.popups"
	}
	if spec, ok := trblcore.Registry[id]; ok && spec.KCMPath != "" {
		return spec.KCMPath
	}
	return ""
}

func renderChild(connector, label string, val, min, max int, unit string, active bool) string {
	barStyle := styleBarDim
	if active {
		barStyle = styleBarChild
	}
	text := fmt.Sprintf("   %s %-22s %s %3d%s", connector, label, renderBar(val, min, max, 16, barStyle), val, unit)
	if !active {
		return styleDim.Render(text)
	}
	return styleChildLive.Render(text)
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString(styleTitle.Render("transnblur — Transparency & Blur"))
	b.WriteString("\n\n")

	rows := m.visibleRows()
	for i, r := range rows {
		// Extra breathing room before the second top-level group.
		if r == rowGroupMenu && i > 0 {
			b.WriteString("\n")
		}

		sel := i == m.cursor
		prefix := "  "
		if sel {
			prefix = styleSelected.Render("❯ ")
		}

		var line string
		switch r {
			case rowGroupBlur:
				tri := "▸"
				if m.blurExpanded {
					tri = "▾"
				}
				chk := "[ ]"
				if m.blurEnabled {
					chk = "[x]"
				}
				badge := styleDim.Render("[linked]")
				if m.blurUnlinked {
					badge = styleBadgeInd.Render("[independent]")
				}
				barStyle := styleBarDim
				if m.blurEnabled {
					barStyle = styleBarFill
				}
				line = fmt.Sprintf("%s %s %s %s %3d%%  %s",
						   tri, chk, styleGroup.Render(fmt.Sprintf("%-16s", "Blur Intensity")), renderBar(m.blurLevel, 0, 100, 16, barStyle), m.blurLevel, badge)

			case rowChildBlurStrength:
				line = renderChild("├─", "blur.strength", m.blurStrength, 1, 15, "/15", m.blurUnlinked)

			case rowChildBlurNoise:
				line = renderChild("└─", "blur.noise", m.blurNoise, 0, 14, "/14", m.blurUnlinked)

			case rowGroupMenu:
				tri := "▸"
				if m.menuExpanded {
					tri = "▾"
				}
				chk := "[ ]"
				if m.translucencyEnabled {
					chk = "[x]"
				}
				badge := styleDim.Render("[linked]")
				if m.menuUnlinked {
					badge = styleBadgeInd.Render("[independent]")
				}
				barStyle := styleBarDim
				if m.translucencyEnabled {
					barStyle = styleBarFill
				}
				line = fmt.Sprintf("%s %s %s %s %3d%%  %s",
						   tri, chk, styleGroup.Render(fmt.Sprintf("%-16s", "Menu Opacity")), renderBar(m.menuLevel, 0, 100, 16, barStyle), m.menuLevel, badge)

			case rowChildBreezeOpacity:
				line = renderChild("├─", "breeze.menu_opacity", m.breezeOpacity, 0, 100, "%", m.menuUnlinked)

			case rowChildTransMenus:
				line = renderChild("├─", "translucency.menus", m.transMenus, 0, 100, "%", m.menuUnlinked)

			case rowChildTransDropdowns:
				line = renderChild("├─", "translucency.dropdowns", m.transDropdowns, 0, 100, "%", m.menuUnlinked)

			case rowChildTransPopups:
				line = renderChild("└─", "translucency.popups", m.transPopups, 0, 100, "%", m.menuUnlinked)
		}

		b.WriteString(prefix + line + "\n")
	}

	b.WriteString("\n")
	if m.cursor < len(rows) {
		if info := m.kcmInfo(rows[m.cursor]); info != "" {
			b.WriteString(styleInfo.Render("ℹ " + info))
			b.WriteString("\n")
		}
	}
	if m.errMsg != "" {
		b.WriteString(styleErr.Render("error: " + m.errMsg))
		b.WriteString("\n")
	} else if m.status != "" {
		b.WriteString(styleDim.Render(m.status))
		b.WriteString("\n")
	}
	b.WriteString("\n" + styleDim.Render("↑/↓ move  ←/→ adjust  enter/space expand  e toggle effect  u independent  q quit"))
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
