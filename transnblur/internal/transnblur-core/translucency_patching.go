package trblcore

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

const (
	systemTranslucencyJS = "/usr/share/kwin/effects/translucency/contents/code/main.js"
	userTranslucencyDir  = ".local/share/kwin/effects/translucency/contents/code"
	userTranslucencyMeta = ".local/share/kwin/effects/translucency/metadata.json"
	systemMeta           = "/usr/share/kwin/effects/translucency/metadata.json"
	systemTranslucencyXML = "/usr/share/kwin/effects/translucency/contents/config/main.xml"
	userTranslucencyXMLDir = ".local/share/kwin/effects/translucency/contents/config"
)

var settingsAnchorRe = regexp.MustCompile(`(?m)(?:var|let|const)\s+translucencyEffect\s*=\s*\{[^}]*?^[ \t]*settings\s*:\s*\{`)

var shouldManageAnchorRe = regexp.MustCompile(
	`(?m)^[ \t]*shouldManage(?:\s*:\s*function)?\s*\(\s*([A-Za-z_$][A-Za-z0-9_$]*)\s*\)\s*\{`,
)

var loadConfigAnchorRe = regexp.MustCompile(
	`(?m)^[ \t]*translucencyEffect\.updateAnimation\(\)\s*;`,
)

var kcfgGroupCloseRe = regexp.MustCompile(`(?m)^[ \t]*</group>`)

// InstallTranslucencyPatch reads upstream's translucency main.js, injects
// ExcludeClasses support into loadConfig and shouldManage, writes the user
// override under ~/.local/share/kwin/effects/translucency/, and reloads it.
func InstallTranslucencyPatch(kwinClient *KWinClient) error {
	// 1. Ensure excludeClasses exists in settings; insert it at the top if not.
	// 2. Prepend an exclusion guard inside shouldManage, preserving upstream's logic.
	// 3. Read ExcludeClasses from [Effect-translucency] in kwinrc inside loadConfig.
	// 4. Register ExcludeClasses in contents/config/main.xml so effect.readConfig can see it.
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	raw, err := os.ReadFile(systemTranslucencyJS)
	if err != nil {
		return fmt.Errorf("read upstream translucency script: %w", err)
	}
	src := string(raw)

	// 1. Ensure excludeClasses exists in settings; insert it at the top if not.
	loc := settingsAnchorRe.FindStringIndex(src)
	if loc == nil {
		return fmt.Errorf("settings block anchor not found in upstream main.js")
	}
	src = src[:loc[1]] + "\n        excludeClasses: []," + src[loc[1]:]

	// 2. Prepend an exclusion guard inside shouldManage, preserving upstream's logic.
	matches := shouldManageAnchorRe.FindAllStringSubmatchIndex(src, -1)
	if len(matches) != 1 {
		return fmt.Errorf("expected 1 shouldManage anchor in upstream main.js, found %d", len(matches))
	}
	match := matches[0]
	insertAt := match[1]
	paramName := src[match[2]:match[3]]
	guard := fmt.Sprintf(`
	const _tbCls = String(%s.windowClass || "").toLowerCase().split(/\s+/);
	const _tbExcluded = translucencyEffect.settings.excludeClasses || [];
	for (const _tbEx of _tbExcluded) {
		if (_tbEx !== "" && _tbCls.indexOf(_tbEx) !== -1) {
			return false;
		}
	}
	`, paramName)
	src = src[:insertAt] + guard + src[insertAt:]

	// 3. Read ExcludeClasses from [Effect-translucency] in kwinrc inside loadConfig.
	loadMatches := loadConfigAnchorRe.FindAllStringIndex(src, -1)
	if len(loadMatches) != 1 {
		return fmt.Errorf("expected 1 updateAnimation() anchor in upstream main.js, found %d", len(loadMatches))
	}
	excludeLoader := `var _tbRawExclude = String(effect.readConfig("ExcludeClasses", "") || "");
        translucencyEffect.settings.excludeClasses = _tbRawExclude
            .split(",")
            .map(function (s) { return s.trim().toLowerCase(); })
            .filter(function (s) { return s.length > 0; });

        `
	insertLoadAt := loadMatches[0][0]
	src = src[:insertLoadAt] + excludeLoader + src[insertLoadAt:]

	// Write override directory, metadata.json, and patched main.js.
	codeDir := filepath.Join(home, userTranslucencyDir)
	if err := os.MkdirAll(codeDir, 0o755); err != nil {
		return err
	}
	if metaBytes, err := os.ReadFile(systemMeta); err == nil {
		if err := os.WriteFile(filepath.Join(home, userTranslucencyMeta), metaBytes, 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(codeDir, "main.js"), []byte(src), 0o644); err != nil {
		return err
	}

	// 4. Register ExcludeClasses in contents/config/main.xml so effect.readConfig can see it.
	xmlRaw, err := os.ReadFile(systemTranslucencyXML)
	if err != nil {
		return fmt.Errorf("read upstream translucency main.xml: %w", err)
	}
	xmlContent := string(xmlRaw)
	xmlMatches := kcfgGroupCloseRe.FindAllStringIndex(xmlContent, -1)
	if len(xmlMatches) != 1 {
		return fmt.Errorf("expected 1 </group> anchor in upstream main.xml, found %d", len(xmlMatches))
	}
	excludeEntry := "        <entry name=\"ExcludeClasses\" type=\"String\">\n            <default></default>\n        </entry>\n"
	insertXMLAt := xmlMatches[0][0]
	xmlContent = xmlContent[:insertXMLAt] + excludeEntry + xmlContent[insertXMLAt:]

	configDir := filepath.Join(home, userTranslucencyXMLDir)
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(configDir, "main.xml"), []byte(xmlContent), 0o644); err != nil {
		return err
	}

	return reloadTranslucencyEffect(kwinClient)
}

// RemoveTranslucencyPatch deletes the user override so KWin falls back to upstream.
func RemoveTranslucencyPatch(kwinClient *KWinClient) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	overrideDir := filepath.Join(home, ".local/share/kwin/effects/translucency")
	if err := os.RemoveAll(overrideDir); err != nil {
		return err
	}
	return reloadTranslucencyEffect(kwinClient)
}

func reloadTranslucencyEffect(kwinClient *KWinClient) error {
	loaded, err := kwinClient.IsEffectLoaded("translucency")
	if err != nil {
		return err
	}
	if !loaded {
		return nil // Patch is on disk; KWin will pick it up when the user enables translucency.
	}
	if err := kwinClient.UnloadEffect("translucency"); err != nil {
		return err
	}
	ok, err := kwinClient.LoadEffect("translucency")
	if err != nil {
		return fmt.Errorf("loadEffect %q: %w", "translucency", err)
	}
	if !ok {
		return fmt.Errorf("kwin refused to load patched %q effect (check journalctl --user)", "translucency")
	}
	return nil
}
