package system

import (
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/shirou/gopsutil/v4/host"
	"go.mattglei.ch/timber"
)

func osName(info *host.InfoStat) string {
	return fmt.Sprintf("macOS %s", info.PlatformVersion)
}

func gpuName() (string, error) {
	out, err := exec.Command("system_profiler", "SPDisplaysDataType", "-json").Output()
	if err != nil {
		return "", fmt.Errorf("running system_profiler: %w", err)
	}

	var profile struct {
		GPUs []struct {
			Model string `json:"sppci_model"`
		} `json:"SPDisplaysDataType"`
	}
	err = json.Unmarshal(out, &profile)
	if err != nil {
		return "", fmt.Errorf("parsing system_profiler json: %w", err)
	}

	if len(profile.GPUs) == 0 {
		timber.Warning("no gpu detected")
		return "", nil
	}
	return profile.GPUs[0].Model, nil
}
