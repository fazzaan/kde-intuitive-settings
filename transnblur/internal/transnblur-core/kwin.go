package trblcore

import (
	"fmt"
	"strings"

	"github.com/godbus/dbus/v5"
)

const (
	kwinDest       = "org.kde.KWin"
	effectsPath    = "/Effects"
	effectsIface   = "org.kde.kwin.Effects"
	kwinPath       = "/KWin"
	kwinIface      = "org.kde.KWin"
)

type KWinClient struct {
	conn *dbus.Conn
}

func NewKWinClient() (*KWinClient, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("connect session bus: %w", err)
	}
	return &KWinClient{conn: conn}, nil
}

func (c *KWinClient) Close() error {
	return c.conn.Close()
}

func (c *KWinClient) effectsObj() dbus.BusObject {
	return c.conn.Object(kwinDest, effectsPath)
}

// DiscoverEffects returns all known effects and which ones are currently loaded.
func (c *KWinClient) DiscoverEffects() (available []string, loaded map[string]bool, err error) {
	obj := c.effectsObj()

	var all []string
	if v, e := obj.GetProperty(effectsIface + ".listOfEffects"); e == nil {
		if list, ok := v.Value().([]string); ok {
			all = list
		}
	}

	loadedMap := make(map[string]bool)
	if v, e := obj.GetProperty(effectsIface + ".loadedEffects"); e == nil {
		if list, ok := v.Value().([]string); ok {
			for _, name := range list {
				loadedMap[name] = true
			}
		}
	} else {
		return nil, nil, fmt.Errorf("read loadedEffects: %w", e)
	}

	return all, loadedMap, nil
}

// FilterBlurEffects picks out blur/glass/translucency effects dynamically.
func FilterBlurEffects(all []string, loaded map[string]bool) []string {
	seen := make(map[string]bool)
	var out []string

	check := func(name string) {
		if seen[name] {
			return
		}
		low := strings.ToLower(name)
		if strings.Contains(low, "blur") ||
			strings.Contains(low, "glass") ||
			strings.Contains(low, "translucen") ||
			strings.Contains(low, "contrast") {
				seen[name] = true
				out = append(out, name)
			}
	}

	for _, n := range all {
		check(n)
	}
	for n := range loaded {
		check(n)
	}
	return out
}

func (c *KWinClient) LoadEffect(name string) (bool, error) {
	var ok bool
	err := c.effectsObj().Call(effectsIface+".loadEffect", 0, name).Store(&ok)
	return ok, err
}

func (c *KWinClient) UnloadEffect(name string) error {
	return c.effectsObj().Call(effectsIface+".unloadEffect", 0, name).Err
}

func (c *KWinClient) ReconfigureEffect(name string) error {
	return c.effectsObj().Call(effectsIface+".reconfigureEffect", 0, name).Err
}

func (c *KWinClient) ReconfigureKWin() error {
	return c.conn.Object(kwinDest, kwinPath).Call(kwinIface+".reconfigure", 0).Err
}

// IntrospectEffects returns raw D-Bus XML for capability inspection.
func (c *KWinClient) IntrospectEffects() (string, error) {
	var xml string
	err := c.effectsObj().Call("org.freedesktop.DBus.Introspectable.Introspect", 0).Store(&xml)
	return xml, err
}

// NotifyBreezeReparse broadcasts the Breeze configuration reload signal on the session bus.
func (c *KWinClient) NotifyBreezeReparse() error {
	return c.conn.Emit("/BreezeStyle", "org.kde.Breeze.Style.reparseConfiguration")
}

// IsEffectLoaded reports whether the named KWin effect is currently active in memory.
func (c *KWinClient) IsEffectLoaded(name string) (bool, error) {
	var loaded bool
	err := c.effectsObj().Call(effectsIface+".isEffectLoaded", 0, name).Store(&loaded)
	return loaded, err
}

// SetEffectEnabled loads/unloads a KWin effect immediately over D-Bus.
// When persist is true, it also writes [Plugins] <name>Enabled=true|false to kwinrc.
func SetEffectEnabled(kwinClient *KWinClient, name string, enabled bool, persist bool) error {
	if enabled {
		loaded, err := kwinClient.IsEffectLoaded(name)
		if err != nil {
			return fmt.Errorf("isEffectLoaded %q: %w", name, err)
		}
		if !loaded {
			ok, err := kwinClient.LoadEffect(name)
			if err != nil {
				return fmt.Errorf("loadEffect %q: %w", name, err)
			}
			if !ok {
				return fmt.Errorf("kwin refused to load effect %q (check journalctl --user for JS/metadata errors)", name)
			}
		}
	} else {
		loaded, err := kwinClient.IsEffectLoaded(name)
		if err != nil {
			return fmt.Errorf("isEffectLoaded %q: %w", name, err)
		}
		if loaded {
			if err := kwinClient.UnloadEffect(name); err != nil {
				return fmt.Errorf("unloadEffect %q: %w", name, err)
			}
		}
	}

	if !persist {
		return nil
	}

	kwinrcPath, err := configPath("kwinrc")
	if err != nil {
		return err
	}
	enabledValue := "false"
	if enabled {
		enabledValue = "true"
	}
	return WriteKConfigKey(kwinrcPath, "Plugins", name+"Enabled", enabledValue)
}
