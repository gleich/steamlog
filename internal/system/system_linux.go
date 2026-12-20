package system

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/host"
)

func osName(info *host.InfoStat) string {
	return fmt.Sprintf("%s %s", info.Platform, info.PlatformVersion)
}
