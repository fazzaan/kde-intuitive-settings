package trblcore

// CapabilityState tracks whether a KWin effect or style backend is usable.
type CapabilityState int

const (
	CapActive       CapabilityState = iota // Loaded and running
	CapAvailable                           // Installed, supported, currently off
	CapUnsupported                         // Missing plugin or incompatible KWin/style
)

type Capability struct {
	ID            string          // e.g. "blur", "glass", "breeze_style", "kvantum"
	Label         string          // Human name for UI
	State         CapabilityState
	Reason        string          // Why it's unsupported (if applicable)
	PluginName    string          // KWin effect plugin ID, if applicable
	Forceable     bool            // True if user can attempt loadEffect anyway
	ForceWarning  string          // Shown behind "Advanced settings"
}

type SettingID string

const (
	SettingBlurStrength    SettingID = "blur.strength"     // 1..15 (kwinrc [Effect-blur] BlurStrength)
	SettingNoiseStrength   SettingID = "blur.noise"        // 0..14 (kwinrc [Effect-blur] NoiseStrength)
	SettingMenuOpacity     SettingID = "menu.opacity"      // 0..100 (breezerc [Common] MenuOpacity)
	SettingBreezeTransl    SettingID = "menu.translucent"  // bool (breezerc [Style] MenuOpacity/etc)
)

type SettingValue struct {
	ID    SettingID
	Value any // int or bool
}

// Engine is the single entry point for CLI, TUI, and GUI.
type Engine struct {
	KWin       *kwin.Client
	ConfigDir  string // defaults to ~/.config
	advanced   bool   // gates force-enable
	snapshot   map[SettingID]any // captured on init for Revert()
}
