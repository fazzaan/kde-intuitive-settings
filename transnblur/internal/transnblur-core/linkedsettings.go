package trblcore

import (
	"fmt"
	"math"
	"strconv"
)

// BlurTargets holds the raw KWin Blur effect parameters driven by the linked slider.
type BlurTargets struct {
	Strength int // 1..15 (kwinrc [Effect-blur] BlurStrength)
	Noise    int // 0..14 (kwinrc [Effect-blur] NoiseStrength)
}

// MenuOpacityTargets holds the raw opacity parameters driven by the linked slider.
type MenuOpacityTargets struct {
	BreezeOpacity int // 0..100 (breezerc [Style] MenuOpacity)
	Menus         int // 0..100 (kwinrc [Effect-translucency] Menus)
	Dropdowns     int // 0..100 (kwinrc [Effect-translucency] DropdownMenus)
	Popups        int // 0..100 (kwinrc [Effect-translucency] PopupMenus)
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

// ComputeLinkedBlur maps a 0..100 intensity slider to blur strength (up) and noise (inverse, down).
func ComputeLinkedBlur(level int) BlurTargets {
	level = clamp(level, 0, 100)
	t := float64(level) / 100.0

	strength := 1 + int(math.Round(t*14.0)) // 1..15
	noise := 14 - int(math.Round(t*14.0))   // 14..0

	return BlurTargets{
		Strength: clamp(strength, 1, 15),
		Noise:    clamp(noise, 0, 14),
	}
}

// SetLinkedBlur writes both blur.strength and blur.noise and reloads the blur effect once.
func SetLinkedBlur(kw *KWinClient, level int) (BlurTargets, error) {
	targets := ComputeLinkedBlur(level)

	kwinPath, err := configPath("kwinrc")
	if err != nil {
		return targets, err
	}
	if err := WriteKConfigKey(kwinPath, "Effect-blur", "BlurStrength", strconv.Itoa(targets.Strength)); err != nil {
		return targets, err
	}
	if err := WriteKConfigKey(kwinPath, "Effect-blur", "NoiseStrength", strconv.Itoa(targets.Noise)); err != nil {
		return targets, err
	}
	if err := kw.ReconfigureEffect("blur"); err != nil {
		return targets, fmt.Errorf("wrote kwinrc but reload effect \"blur\" failed: %w", err)
	}
	return targets, nil
}

// ComputeLinkedMenuOpacity maps a 0..100 opacity slider to Breeze + KWin translucency keys.
// Popups/dropdowns stay slightly more opaque than generic menus so dense text stays readable.
func ComputeLinkedMenuOpacity(level int) MenuOpacityTargets {
	level = clamp(level, 0, 100)
	slightlyMoreOpaque := clamp(level+15, 0, 100)

	return MenuOpacityTargets{
		BreezeOpacity: level,
		Menus:         clamp(level+10, 0, 100),
		Dropdowns:     slightlyMoreOpaque,
		Popups:        slightlyMoreOpaque,
	}
}

// SetLinkedMenuOpacity updates Breeze MenuOpacity and all three KWin translucency menu keys.
func SetLinkedMenuOpacity(kw *KWinClient, level int) (MenuOpacityTargets, error) {
	targets := ComputeLinkedMenuOpacity(level)

	breezePath, err := configPath("breezerc")
	if err != nil {
		return targets, err
	}
	if err := WriteKConfigKey(breezePath, "Style", "MenuOpacity", strconv.Itoa(targets.BreezeOpacity)); err != nil {
		return targets, err
	}

	kwinPath, err := configPath("kwinrc")
	if err != nil {
		return targets, err
	}
	if err := WriteKConfigKey(kwinPath, "Effect-translucency", "Menus", strconv.Itoa(targets.Menus)); err != nil {
		return targets, err
	}
	if err := WriteKConfigKey(kwinPath, "Effect-translucency", "DropdownMenus", strconv.Itoa(targets.Dropdowns)); err != nil {
		return targets, err
	}
	if err := WriteKConfigKey(kwinPath, "Effect-translucency", "PopupMenus", strconv.Itoa(targets.Popups)); err != nil {
		return targets, err
	}

	if err := kw.ReconfigureEffect("translucency"); err != nil {
		return targets, fmt.Errorf("wrote kwinrc but reload effect \"translucency\" failed: %w", err)
	}
	if err := kw.NotifyBreezeReparse(); err != nil {
		return targets, fmt.Errorf("wrote breezerc but Breeze reparse signal failed: %w", err)
	}
	return targets, nil
}
