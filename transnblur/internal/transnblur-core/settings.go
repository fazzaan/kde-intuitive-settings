package trblcore

import (
	"fmt"
	"sort"
)

type SettingSpec struct {
	ID           string
	File         string // relative to ~/.config
	Group        string
	Key          string
	Default      string
	ReloadEffect string // if non-empty, calls reconfigureEffect(name)
	ReloadKWin   bool   // if true, calls KWin.reconfigure()
	NotifyBreeze bool   // if true, emits org.kde.Breeze.Style.reparseConfiguration
	KCMPath      string // Where this lives in KDE System Settings (for UI info tooltips)
	Note         string
}

var Registry = map[string]SettingSpec{
	"blur.strength": {
		ID:           "blur.strength",
		File:         "kwinrc",
		Group:        "Effect-blur",
		Key:          "BlurStrength",
		Default:      "5",
		ReloadEffect: "blur",
		KCMPath:      "Window Management → Desktop Effects → Blur",
		Note:         "1 (subtle) to 15 (max)",
	},
	"blur.noise": {
		ID:           "blur.noise",
		File:         "kwinrc",
		Group:        "Effect-blur",
		Key:          "NoiseStrength",
		Default:      "5",
		ReloadEffect: "blur",
		KCMPath:      "Window Management → Desktop Effects → Blur",
		Note:         "0 (smooth) to 14 (grainy)",
	},
	"blur.saturation": {
		ID:           "blur.saturation",
		File:         "kwinrc",
		Group:        "Effect-blur",
		Key:          "Saturation",
		Default:      "150",
		ReloadEffect: "blur",
		KCMPath:      "Window Management → Desktop Effects → Blur",
		Note:         "0 (greyscale) to 500 (5x); 100 = neutral (1x), 150 = KWin default (1.5x)",
	},
	"translucency.menus": {
		ID:           "translucency.menus",
		File:         "kwinrc",
		Group:        "Effect-translucency",
		Key:          "Menus",
		Default:      "100",
		ReloadEffect: "translucency",
		KCMPath:      "Window Management → Desktop Effects → Translucency",
		Note:         "0 (invisible) to 100 (opaque)",
	},
	"translucency.dropdowns": {
		ID:           "translucency.dropdowns",
		File:         "kwinrc",
		Group:        "Effect-translucency",
		Key:          "DropdownMenus",
		Default:      "100",
		ReloadEffect: "translucency",
		KCMPath:      "Window Management → Desktop Effects → Translucency",
		Note:         "0 to 100",
	},
	"translucency.popups": {
		ID:           "translucency.popups",
		File:         "kwinrc",
		Group:        "Effect-translucency",
		Key:          "PopupMenus",
		Default:      "100",
		ReloadEffect: "translucency",
		KCMPath:      "Window Management → Desktop Effects → Translucency",
		Note:         "0 to 100",
	},
	"translucency.torn_off": {
		ID:           "translucency.torn_off",
		File:         "kwinrc",
		Group:        "Effect-translucency",
		Key:          "TornOffMenus",
		Default:      "100",
		ReloadEffect: "translucency",
		KCMPath:      "Window Management → Desktop Effects → Translucency",
		Note:         "0 to 100",
	},
	"breeze.menu_opacity": {
		ID:           "breeze.menu_opacity",
		File:         "breezerc",
		Group:        "Style",
		Key:          "MenuOpacity",
		Default:      "100",
		NotifyBreeze: true,
		KCMPath:      "Colours & Themes → Application Style → Breeze (different section than translucency and blur for other menu types)",
		Note:         "0 to 100 (emits Breeze reparseConfiguration signal)",
	},
}

func ListSettings() []SettingSpec {
	out := make([]SettingSpec, 0, len(Registry))
	for _, setting := range Registry {
		out = append(out, setting)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func GetSetting(id string) (SettingSpec, string, bool, error) {
	spec, ok := Registry[id]
	if !ok {
		return SettingSpec{}, "", false, fmt.Errorf("unknown setting %q", id)
	}
	configFilePath, err := configPath(spec.File)
	if err != nil {
		return spec, "", false, err
	}
	val, found, err := ReadKConfigKey(configFilePath, spec.Group, spec.Key)
	if err != nil {
		return spec, "", false, err
	}
	if !found {
		return spec, spec.Default, false, nil
	}
	return spec, val, true, nil
}

func SetSetting(kwinClient *KWinClient, id, value string) error {
	spec, ok := Registry[id]
	if !ok {
		return fmt.Errorf("unknown setting %q", id)
	}
	configFilePath, err := configPath(spec.File)
	if err != nil {
		return err
	}
	if err := WriteKConfigKey(configFilePath, spec.Group, spec.Key, value); err != nil {
		return err
	}
	if spec.ReloadEffect != "" {
		if err := kwinClient.ReconfigureEffect(spec.ReloadEffect); err != nil {
			return fmt.Errorf("wrote %s but reload effect %q failed: %w", spec.File, spec.ReloadEffect, err)
		}
	}
	if spec.ReloadKWin {
		if err := kwinClient.ReconfigureKWin(); err != nil {
			return fmt.Errorf("wrote %s but KWin reconfigure failed: %w", spec.File, err)
		}
	}
	if spec.NotifyBreeze {
		if err := kwinClient.NotifyBreezeReparse(); err != nil {
			return fmt.Errorf("wrote %s but Breeze reparse signal failed: %w", spec.File, err)
		}
	}
	return nil
}
