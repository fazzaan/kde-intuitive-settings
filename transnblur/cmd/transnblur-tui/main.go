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

type keyBindings struct {
	expandLinked string
	toggleEffect string
	independent  string
	revert       string
	defaults     string
	quit         string
}

var defaultKeys = keyBindings{
	expandLinked: "enter",
	toggleEffect: "e",
	independent:  "i",
	revert:       "r",
	defaults:     "d",
	quit:         "q",
}

type settingItem struct {
	id      string
	label   string
	min     int
	max     int
	step    int // plain ←/→ step
	bigStep int // shift+←/→ jump & ctrl+shift+←/→ snap division
	neutral int // optional unaltered baseline tick (-1 for none)
	unit    string
	val     int
}

type group struct {
	label       string
	effectName  string // KWin effect toggled by 'e' (empty if standalone setting)
	kcmSummary  string // Shown on ℹ line when header is selected
	standalone  bool   // True for single unlinked settings (no expand/unlink, direct slider)
	enabled     bool
	expanded    bool
	independent bool
	level       int // 0..100 linked master slider
	children    []settingItem
	applyLinked func(kwinClient *trblcore.KWinClient, level int, children []settingItem) error
	syncLevel   func(children []settingItem) int
}

type rowRef struct {
	groupIdx int
	childIdx int // -1 means group header (or standalone row)
}

type model struct {
	kwinClient  *trblcore.KWinClient // DBus client for communicating with KWin
	groups      []group
	valSnapshot map[string]string
	effSnapshot map[string]bool
	cursor      int
	confirmExit bool
	errMsg      string
	status      string
}

func readIntSetting(id string, fallback int) int {
	if _, val, _, err := trblcore.GetSetting(id); err == nil {
		if numInt, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
			return numInt
		}
	}
	return fallback
}

func initialModel(kwinClient *trblcore.KWinClient) model {
	groups := []group{
		{
			label:      "  KDE - Apps & Plasma - Menu Blur",
			effectName: "blur",
			kcmSummary: "Linked group: Window Management → Desktop Effects → Blur (strength + inverse noise)",
			// Blur Intensity children:
			children: []settingItem{
				{id: "blur.strength", label: "blur.strength", min: 1, max: 15, step: 1, bigStep: 5, neutral: -1, unit: "/15", val: readIntSetting("blur.strength", 10)},
				{id: "blur.noise", label: "blur.noise", min: 0, max: 14, step: 1, bigStep: 5, neutral: -1, unit: "/14", val: readIntSetting("blur.noise", 0)},
			},
			applyLinked: func(kwinClient *trblcore.KWinClient, level int, children []settingItem) error {
				t, err := trblcore.SetLinkedBlur(kwinClient, level)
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
			label:      "  KDE - Apps & Plasma - Menu Saturation",
			standalone: true,
			kcmSummary: "Window Management → Desktop Effects → Blur (0–500% multiplier; 100% = neutral, 150% = KDE's default)",
			// Blur Saturation children:
			children: []settingItem{
				{id: "blur.saturation", label: "blur.saturation", min: 0, max: 500, step: 5, bigStep: 25, neutral: 100, unit: "%", val: readIntSetting("blur.saturation", 150)},
			},
		},
		{
			label:      "  KDE - Apps only     - Menu Opacity",
			standalone: true,
			kcmSummary: "Colours & Themes → Application Style → Breeze (theme-level opacity; supports blur)",
			children: []settingItem{
				{id: "breeze.menu_opacity", label: "breeze.menu_opacity", min: 0, max: 100, step: 2, bigStep: 10, neutral: -1, unit: "%", val: readIntSetting("breeze.menu_opacity", 45)},
			},
		},
		{
			label:      "Other - Apps (some)   - Menu Opacity",
			effectName: "translucency",
			kcmSummary: "Window Management → Desktop Effects → Translucency (compositor-level; no blur, keep high)",
			children: []settingItem{
				{id: "translucency.menus", label: "translucency.menus", min: 0, max: 100, step: 2, bigStep: 10, neutral: -1, unit: "%", val: readIntSetting("translucency.menus", 95)},
				{id: "translucency.dropdowns", label: "translucency.dropdowns", min: 0, max: 100, step: 2, bigStep: 10, neutral: -1, unit: "%", val: readIntSetting("translucency.dropdowns", 95)},
				{id: "translucency.popups", label: "translucency.popups", min: 0, max: 100, step: 2, bigStep: 10, neutral: -1, unit: "%", val: readIntSetting("translucency.popups", 95)},
				{id: "translucency.torn_off", label: "translucency.torn_off", min: 0, max: 100, step: 2, bigStep: 10, neutral: -1, unit: "%", val: readIntSetting("translucency.torn_off", 95)},
			},
			applyLinked: func(kwinClient *trblcore.KWinClient, level int, children []settingItem) error {
				rawValue := strconv.Itoa(level)
				for childIndex := range children {
					if err := trblcore.SetSetting(kwinClient, children[childIndex].id, rawValue); err != nil {
						return err
					}
					children[childIndex].val = level
				}
				return nil
			},
			syncLevel: func(children []settingItem) int {
				return children[0].val
			},
		},
	}

	valSnap := make(map[string]string)
	effSnap := make(map[string]bool)
	for i := range groups {
		currentGroup := &groups[i]
		if !currentGroup.standalone && currentGroup.syncLevel != nil {
			currentGroup.level = currentGroup.syncLevel(currentGroup.children)
		}
		if currentGroup.effectName != "" {
			if loaded, err := kwinClient.IsEffectLoaded(currentGroup.effectName); err == nil {
				currentGroup.enabled = loaded
				effSnap[currentGroup.effectName] = loaded
			}
		}
		for _, childSetting := range currentGroup.children {
			valSnap[childSetting.id] = strconv.Itoa(childSetting.val)
		}
	}

	return model{
		kwinClient:  kwinClient,
		groups:      groups,
		valSnapshot: valSnap,
		effSnapshot: effSnap,
	}
}

func (teaState model) visibleRows() []rowRef {
	var rows []rowRef
	for groupIndex, settingsGroup := range teaState.groups {
		rows = append(rows, rowRef{groupIdx: groupIndex, childIdx: -1})
		if !settingsGroup.standalone && settingsGroup.expanded {
			for childIndex := range settingsGroup.children {
				rows = append(rows, rowRef{groupIdx: groupIndex, childIdx: childIndex})
			}
		}
	}
	return rows
}

func (teaState model) isDirty() bool {
	for _, settingsGroup := range teaState.groups {
		if settingsGroup.effectName != "" {
			if orig, ok := teaState.effSnapshot[settingsGroup.effectName]; ok && orig != settingsGroup.enabled {
				return true
			}
		}
		for _, childSetting := range settingsGroup.children {
			if orig, ok := teaState.valSnapshot[childSetting.id]; ok && orig != strconv.Itoa(childSetting.val) {
				return true
			}
		}
	}
	return false
}

func (teaState *model) applyMap(values map[string]string, label string) {
	var errs []string
	for groupIndex := range teaState.groups {
		settingsGroup := &teaState.groups[groupIndex]
		for childIndex := range settingsGroup.children {
			childSetting := &settingsGroup.children[childIndex]
			raw, ok := values[childSetting.id]
			if !ok {
				continue
			}
			if err := trblcore.SetSetting(teaState.kwinClient, childSetting.id, raw); err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", childSetting.id, err))
				continue
			}
			if numInt, err := strconv.Atoi(raw); err == nil {
				childSetting.val = numInt
			}
		}
		if !settingsGroup.standalone && settingsGroup.syncLevel != nil {
			settingsGroup.level = settingsGroup.syncLevel(settingsGroup.children)
		}
	}
	if len(errs) > 0 {
		teaState.errMsg = strings.Join(errs, "; ")
		return
	}
	teaState.status = label
}

func (teaState *model) revertToSnapshot() {
	var errs []string
	for groupIndex := range teaState.groups {
		settingsGroup := &teaState.groups[groupIndex]
		if settingsGroup.effectName != "" {
			if orig, ok := teaState.effSnapshot[settingsGroup.effectName]; ok && orig != settingsGroup.enabled {
				if err := trblcore.SetEffectEnabled(teaState.kwinClient, settingsGroup.effectName, orig, true); err != nil {
					errs = append(errs, fmt.Sprintf("%s: %v", settingsGroup.effectName, err))
				} else {
					settingsGroup.enabled = orig
				}
			}
		}
	}
	teaState.applyMap(teaState.valSnapshot, "Reverted all changes to session start")
	if len(errs) > 0 {
		if teaState.errMsg != "" {
			teaState.errMsg += "; "
		}
		teaState.errMsg += strings.Join(errs, "; ")
	}
}

func (teaState *model) resetToDefaults() {
	defaults := make(map[string]string)
	for _, settingsGroup := range teaState.groups {
		for _, childSetting := range settingsGroup.children {
			if spec, ok := trblcore.Registry[childSetting.id]; ok {
				defaults[childSetting.id] = spec.Default
			}
		}
	}
	teaState.applyMap(defaults, "Reset all settings to system defaults")
}

func (teaState model) Init() tea.Cmd { return nil }

func (teaState model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return teaState, nil
	}
	key := keyMsg.String()

	if teaState.confirmExit {
		switch key {
		case "s", "enter":
			return teaState, tea.Quit
		case "r":
			teaState.revertToSnapshot()
			return teaState, tea.Quit
		case "c", "esc":
			teaState.confirmExit = false
			teaState.status = "Exit cancelled"
		}
		return teaState, nil
	}

	rows := teaState.visibleRows()
	if teaState.cursor >= len(rows) {
		teaState.cursor = len(rows) - 1
	}
	currentRow := rows[teaState.cursor]
	currentGroup := &teaState.groups[currentRow.groupIdx]
	teaState.errMsg = ""

	switch key {
	case "ctrl+c", defaultKeys.quit:
		if teaState.isDirty() {
			teaState.confirmExit = true
			return teaState, nil
		}
		return teaState, tea.Quit

	case "up", "k":
		if teaState.cursor > 0 {
			teaState.cursor--
		}

	case "down", "j":
		if teaState.cursor < len(rows)-1 {
			teaState.cursor++
		}

	case defaultKeys.expandLinked, " ":
		if !currentGroup.standalone && currentRow.childIdx == -1 {
			currentGroup.expanded = !currentGroup.expanded
		}

	case defaultKeys.toggleEffect:
		if currentGroup.effectName != "" {
			next := !currentGroup.enabled
			if err := trblcore.SetEffectEnabled(teaState.kwinClient, currentGroup.effectName, next, true); err != nil {
				teaState.errMsg = err.Error()
			} else {
				currentGroup.enabled = next
				teaState.status = fmt.Sprintf("%s effect: %v", currentGroup.effectName, next)
			}
		}

	case defaultKeys.independent: // defaultKeys.independent is "i"
		if !currentGroup.standalone {
			currentGroup.independent = !currentGroup.independent
			if currentGroup.independent {
				currentGroup.expanded = true
			}
		}

	case defaultKeys.revert:
		teaState.revertToSnapshot()

	case defaultKeys.defaults:
		teaState.resetToDefaults()

	case "left", "h", "right", "l", "ctrl+left", "ctrl+right", "shift+left", "shift+right", "ctrl+shift+left", "ctrl+shift+right":
		adjDirection := 1
		if strings.Contains(key, "left") || key == "h" {
			adjDirection = -1
		}
		mode := stepNormal
		switch {
		case strings.HasPrefix(key, "ctrl+shift+"):
			mode = stepSnap
		case strings.HasPrefix(key, "ctrl+"):
			mode = stepFine
		case strings.HasPrefix(key, "shift+"):
			mode = stepLarge
		}

		if currentGroup.standalone {
			child := &currentGroup.children[0]
			child.val = applyStep(child.val, child.step, child.bigStep, adjDirection, child.min, child.max, mode)
			if err := trblcore.SetSetting(teaState.kwinClient, child.id, strconv.Itoa(child.val)); err != nil {
				teaState.errMsg = err.Error()
			} else {
				teaState.status = fmt.Sprintf("%s = %d%s", child.id, child.val, child.unit)
			}
		} else if currentRow.childIdx == -1 {
			if currentGroup.independent {
				teaState.status = fmt.Sprintf("Parent slider is deactivated while independent (press %s to re-link)", defaultKeys.independent)
				return teaState, nil
			}
			currentGroup.level = applyStep(currentGroup.level, 5, 10, adjDirection, 0, 100, mode)
			if err := currentGroup.applyLinked(teaState.kwinClient, currentGroup.level, currentGroup.children); err != nil {
				teaState.errMsg = err.Error()
			} else {
				teaState.status = fmt.Sprintf("Applied linked %s %d%%", currentGroup.label, currentGroup.level)
			}
		} else if currentGroup.independent {
			child := &currentGroup.children[currentRow.childIdx]
			child.val = applyStep(child.val, child.step, child.bigStep, adjDirection, child.min, child.max, mode)
			if err := trblcore.SetSetting(teaState.kwinClient, child.id, strconv.Itoa(child.val)); err != nil {
				teaState.errMsg = err.Error()
			} else {
				teaState.status = fmt.Sprintf("%s = %d%s", child.id, child.val, child.unit)
			}
		}
	}

	return teaState, nil
}

func clamp(val, min, max int) int {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}

type stepMode int

const (
	stepFine stepMode = iota
	stepNormal
	stepLarge
	stepSnap
)

func applyStep(value, step, bigStep, adjDirection, minVal, maxVal int, mode stepMode) int {
	switch mode {
	case stepFine:
		return clamp(value+adjDirection, minVal, maxVal)
	case stepLarge:
		return clamp(value+(adjDirection*bigStep), minVal, maxVal)
	case stepSnap:
		if bigStep <= 0 {
			return clamp(value+(adjDirection*step), minVal, maxVal)
		}
		remainder := value % bigStep
		if adjDirection > 0 {
			if remainder == 0 {
				return clamp(value+bigStep, minVal, maxVal)
			}
			return clamp(value+(bigStep-remainder), minVal, maxVal)
		}
		if remainder == 0 {
			return clamp(value-bigStep, minVal, maxVal)
		}
		return clamp(value-remainder, minVal, maxVal)
	default:
		return clamp(value+(adjDirection*step), minVal, maxVal)
	}
}

func renderBar(value, minVal, maxVal, width, neutral int, style lipgloss.Style) string {
	if maxVal <= minVal || width <= 0 {
		return style.Render(strings.Repeat("░", maxInt(0, width)))
	}
	ratio := float64(value-minVal) / float64(maxVal-minVal)
	filled := clamp(int(ratio*float64(width)), 0, width)

	runes := make([]rune, width)
	for index := 0; index < width; index++ {
		if index < filled {
			runes[index] = '█'
		} else {
			runes[index] = '░'
		}
	}

	if neutral >= minVal && neutral <= maxVal {
		neutralRatio := float64(neutral-minVal) / float64(maxVal-minVal)
		neutralPos := clamp(int(neutralRatio*float64(width)), 0, width-1)
		runes[neutralPos] = '│'
	}

	return style.Render(string(runes))
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (teaState model) View() string {
	var builder strings.Builder
	builder.WriteString(styleTitle.Render("transnblur — Transparency & Blur"))
	builder.WriteString("\n\n")

	rows := teaState.visibleRows()
	for i, ref := range rows {
		settingsGroup := teaState.groups[ref.groupIdx]
		if ref.childIdx == -1 && i > 0 {
			builder.WriteString("\n")
		}

		prefix := "  "
		if i == teaState.cursor {
			prefix = styleSelected.Render("❯ ")
		}

		var line string
		if settingsGroup.standalone {
			childSetting := settingsGroup.children[0]
			if childSetting.neutral >= 0 {
				scale := float64(childSetting.val) / 100.0
				line = fmt.Sprintf("      %s %s %3d%s (%.2fx, │=1x)",
						   styleGroup.Render(fmt.Sprintf("%-40s", settingsGroup.label)),
						   renderBar(childSetting.val, childSetting.min, childSetting.max, 20, childSetting.neutral, styleBarFill),
						   childSetting.val, childSetting.unit, scale)
			} else {
				line = fmt.Sprintf("      %s %s %3d%s",
						   styleGroup.Render(fmt.Sprintf("%-40s", settingsGroup.label)),
						   renderBar(childSetting.val, childSetting.min, childSetting.max, 20, -1, styleBarFill),
						   childSetting.val, childSetting.unit)
			}
		} else if ref.childIdx == -1 {
			triangle := "▸"
			if settingsGroup.expanded {
				triangle = "▾"
			}
			checkbox := "[ ]"
			barStyle := styleBarDim
			if settingsGroup.enabled {
				checkbox = "[x]"
				if !settingsGroup.independent {
					barStyle = styleBarFill
				}
			}
			labelStyle := styleGroup
			badge := styleDim.Render("[linked]")
			if settingsGroup.independent {
				labelStyle = styleDim
				badge = styleBadgeInd.Render("[independent]")
			}
			line = fmt.Sprintf("%s %s %s %s %3d%%  %s",
				triangle, checkbox, labelStyle.Render(fmt.Sprintf("%-40s", settingsGroup.label)),
				renderBar(settingsGroup.level, 0, 100, 20, -1, barStyle), settingsGroup.level, badge)
		} else {
			childSetting := settingsGroup.children[ref.childIdx]
			treeConnector := "├─"
			if ref.childIdx == len(settingsGroup.children)-1 {
				treeConnector = "└─"
			}
			barStyle := styleBarDim
			if settingsGroup.independent {
				barStyle = styleBarChild
			}
			text := fmt.Sprintf("   %s %-40s %s %3d%s", treeConnector, childSetting.label, renderBar(childSetting.val, childSetting.min, childSetting.max, 20, -1, barStyle), childSetting.val, childSetting.unit)
			if settingsGroup.independent {
				line = styleChildLive.Render(text)
			} else {
				line = styleDim.Render(text)
			}
		}
		builder.WriteString(prefix + line + "\n")
	}

	builder.WriteString("\n")
	if teaState.confirmExit {
		builder.WriteString(stylePrompt.Render("Unsaved changes — [s] Save & quit   [r] Revert & quit   [c] Cancel"))
		builder.WriteString("\n")
		return builder.String()
	}

	if teaState.cursor < len(rows) {
		currentRow := rows[teaState.cursor]
		if currentRow.childIdx == -1 {
			builder.WriteString(styleInfo.Render("ℹ️ " + teaState.groups[currentRow.groupIdx].kcmSummary))
		} else if spec, ok := trblcore.Registry[teaState.groups[currentRow.groupIdx].children[currentRow.childIdx].id]; ok && spec.KCMPath != "" {
			builder.WriteString(styleInfo.Render("ℹ️ " + spec.KCMPath))
		}
		builder.WriteString("\n")
	}

	if teaState.errMsg != "" {
		builder.WriteString(styleErr.Render("error: " + teaState.errMsg))
		builder.WriteString("\n")
	} else if teaState.status != "" {
		builder.WriteString(styleDim.Render(teaState.status))
		builder.WriteString("\n")
	}

	builder.WriteString("\n" + styleDim.Render("↑/↓ move  ←/→ adjust  ctrl+←/→ fine(1)  shift+←/→ jump  ctrl+shift+←/→ snap"))
	builder.WriteString("\n")
	builder.WriteString("\n" + styleDim.Render(fmt.Sprintf("%s expand  %s toggle effect  %s independent  %s revert  %s defaults  %s quit", defaultKeys.expandLinked, defaultKeys.toggleEffect, defaultKeys.independent, defaultKeys.revert, defaultKeys.defaults, defaultKeys.quit)))
	builder.WriteString("\n")
	return builder.String()
}

func main() {
	kwinClient, err := trblcore.NewKWinClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer kwinClient.Close()

	p := tea.NewProgram(initialModel(kwinClient), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
