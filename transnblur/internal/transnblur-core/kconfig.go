package trblcore

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReadKConfigKey returns the value for [group] key=val, or ("", false) if missing.
func ReadKConfigKey(path, group, key string) (string, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", false, nil
		}
		return "", false, err
	}
	defer f.Close()

	targetGroup := "[" + group + "]"
	inGroup := false
	prefix := key + "="

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inGroup = line == targetGroup
			continue
		}
		if inGroup && strings.HasPrefix(line, prefix) {
			return strings.TrimPrefix(line, prefix), true, nil
		}
	}
	return "", false, sc.Err()
}

// WriteKConfigKey atomically sets key=value under [group], preserving all other lines.
func WriteKConfigKey(path, group, key, value string) error {
	var lines []string
	if data, err := os.ReadFile(path); err == nil {
		lines = strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	} else if !os.IsNotExist(err) {
		return err
	}

	targetGroup := "[" + group + "]"
	prefix := key + "="
	inGroup := false
	groupFound := false
	keyWritten := false

	out := make([]string, 0, len(lines)+2)
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			// Insert before leaving the target group if key wasn't found yet.
			if inGroup && !keyWritten {
				out = append(out, prefix+value)
				keyWritten = true
			}
			inGroup = trimmed == targetGroup
			if inGroup {
				groupFound = true
			}
			out = append(out, raw)
			continue
		}
		if inGroup && strings.HasPrefix(trimmed, prefix) {
			out = append(out, prefix+value)
			keyWritten = true
			continue
		}
		out = append(out, raw)
	}

	if !groupFound {
		if len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
		out = append(out, targetGroup, prefix+value)
	} else if !keyWritten {
		out = append(out, prefix+value)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".transnblur-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	content := strings.Join(out, "\n") + "\n"
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

func configPath(filename string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}
	return filepath.Join(home, ".config", filename), nil
}
