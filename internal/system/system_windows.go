package system

import (
	"strings"

	"github.com/shirou/gopsutil/v4/host"
)

func osName(info *host.InfoStat) string {
	return strings.TrimSpace(
		strings.TrimPrefix(strings.TrimSuffix(info.Platform, "Home"), "Microsoft"),
	)
}
