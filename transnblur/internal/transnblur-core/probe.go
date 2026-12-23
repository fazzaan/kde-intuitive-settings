package trblcore

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

type CapState string

const (
	CapActive      CapState = "active"
	CapAvailable   CapState = "available"
	CapUnsupported CapState = "unsupported"
)

type Capability struct {
	ID       string
	Kind     string // "kwin-effect" or "style-engine"
	State    CapState
	Note     string
	Forceable bool
}

type ProbeReport struct {
	WidgetStyle  string
	UnionPresent bool
	Capabilities []Capability
}

func Probe(kwin *KWinClient) (*ProbeReport, error) {
	all, loaded, err := kwin.DiscoverEffects()
	if err != nil {
		return nil, err
	}

	report := &ProbeReport{
		WidgetStyle:  readWidgetStyle(),
		UnionPresent: checkUnionInstalled(),
	}

	for _, name := range FilterBlurEffects(all, loaded) {
		state := CapAvailable
		if loaded[name] {
			state = CapActive
		}
		report.Capabilities = append(report.Capabilities, Capability{
			ID:        name,
			Kind:      "kwin-effect",
			State:     state,
			Forceable: true,
		})
	}

	unionState := CapUnsupported
	unionNote := "not installed (Arch/Garuda: extra/union)"
	if report.UnionPresent {
		if strings.EqualFold(report.WidgetStyle, "union") {
			unionState = CapActive
			unionNote = "active proxy style"
		} else {
			unionState = CapAvailable
			unionNote = "installed, not selected as Application Style"
		}
	}
	report.Capabilities = append(report.Capabilities, Capability{
		ID:        "union",
		Kind:      "style-engine",
		State:     unionState,
		Note:      unionNote,
		Forceable: false,
	})

	return report, nil
}

func readWidgetStyle() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "unknown"
	}
	f, err := os.Open(filepath.Join(home, ".config", "kdeglobals"))
	if err != nil {
		return "default"
	}
	defer f.Close()

	inKDE := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			inKDE = line == "[KDE]"
			continue
		}
		if inKDE && strings.HasPrefix(line, "widgetStyle=") {
			return strings.TrimPrefix(line, "widgetStyle=")
		}
	}
	return "default"
}

func checkUnionInstalled() bool {
	candidates := []string{
		"/usr/lib/libUnion.so",
		"/usr/lib/qt6/plugins/styles/union.so",
		"/usr/share/union",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}
