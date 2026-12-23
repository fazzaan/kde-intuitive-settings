package trblcore

const DefaultForceWarning = "Your system may crash right now and only be recoverable via TTY. Lol, good luck."

func (e *Engine) EnableCapability(id string, force bool) error {
	cap, err := e.ProbeOne(id)
	if err != nil {
		return err
	}
	if cap.State == CapUnsupported && !force {
		return fmt.Errorf("capability %q is unsupported (%s); enable Advanced settings to force", id, cap.Reason)
	}
	if cap.State == CapUnsupported && force && !e.advanced {
		return fmt.Errorf("force-enable requires Advanced settings to be unlocked")
	}

	// Instant in-memory load over D-Bus; no kwinrc rewrite needed to test it.
	if cap.PluginName != "" {
		if err := e.KWin.LoadEffect(cap.PluginName); err != nil {
			return err
		}
	}
	return e.persistPluginEnabled(cap.PluginName, true)
}
