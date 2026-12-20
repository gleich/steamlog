package system

import "github.com/shirou/gopsutil/v4/host"

func osName(info *host.InfoStat) string {
	return info.Platform
}
