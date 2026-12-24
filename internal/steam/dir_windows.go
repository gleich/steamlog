package steam

import (
	"fmt"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

func dir() (string, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Valve\Steam`, registry.QUERY_VALUE)
	if err != nil {
		return "", fmt.Errorf("opening steam registry key: %w", err)
	}
	defer key.Close()

	path, _, err := key.GetStringValue("SteamPath")
	if err != nil {
		return "", fmt.Errorf("reading SteamPath from registry: %w", err)
	}
	return filepath.FromSlash(path), nil
}
