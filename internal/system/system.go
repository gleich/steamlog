package system

import (
	"fmt"
	"math"
	"os"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

type Device struct {
	CPU       string `json:"cpu"`
	OS        string `json:"os"`
	GPU       string `json:"gpu"`
	MemoryGB  int    `json:"memory_gb"`
	StorageGB int    `json:"storage_gb"`
}

func Load() (Device, error) {
	sys, err := host.Info()
	if err != nil {
		return Device{}, fmt.Errorf("fetching host info: %w", err)
	}

	cpu, err := cpu.Info()
	if err != nil {
		return Device{}, fmt.Errorf("fetching cpu info: %w", err)
	}

	gpu, err := gpuName()
	if err != nil {
		return Device{}, fmt.Errorf("fetching gpu info: %w", err)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return Device{}, fmt.Errorf("finding home directory: %w", err)
	}
	storage, err := disk.Usage(home)
	if err != nil {
		return Device{}, fmt.Errorf("fetching storage info: %w", err)
	}

	ram, err := mem.VirtualMemory()
	if err != nil {
		return Device{}, fmt.Errorf("fetching ram info: %w", err)
	}

	// the total amount of virtual memory reported by psutil can sometimes unreported so this will
	// round it up to the actual marketed ram size
	ramSize := int(math.Round(float64(ram.Total) / (1 << 30)))
	ramSizesGB := []int{2, 4, 6, 8, 12, 16, 24, 32, 48, 64, 96, 128, 192, 256}
	for _, size := range ramSizesGB {
		if ramSize <= size {
			ramSize = size
			break
		}
	}

	return Device{
		OS:        osName(sys),
		CPU:       cpu[0].ModelName,
		GPU:       gpu,
		MemoryGB:  ramSize,
		StorageGB: int(math.Ceil(float64(storage.Total)/1e9/100) * 100),
	}, nil
}
