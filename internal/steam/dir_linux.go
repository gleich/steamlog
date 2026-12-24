package steam

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("finding home directory: %w", err)
	}

	candidates := []string{
		".steam/steam",
		".local/share/Steam",
		".var/app/com.valvesoftware.Steam/.local/share/Steam",
		"snap/steam/common/.local/share/Steam",
	}
	for _, candidate := range candidates {
		path := filepath.Join(home, candidate)
		_, err := os.Stat(path)
		if err == nil {
			return path, nil
		}
	}
	return "", errors.New("no steam installation found")
}
