//go:build linux || windows

package system

import (
	"fmt"

	"github.com/jaypipes/ghw"
)

func gpuName() (string, error) {
	gpu, err := ghw.GPU()
	if err != nil {
		return "", fmt.Errorf("fetching gpu via ghw: %w", err)
	}

	if len(gpu.GraphicsCards) == 0 || gpu.GraphicsCards[0].DeviceInfo == nil {
		return "", nil
	}
	return gpu.GraphicsCards[0].DeviceInfo.Product.Name, nil
}
