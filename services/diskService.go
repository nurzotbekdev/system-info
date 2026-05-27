package services

import (
	"github.com/shirou/gopsutil/v3/disk"
)

type DiskInfo struct {
	UsedPercent float64
	UsedGB      float64
	TotalGB     float64
}

func GetDisk() DiskInfo {
	usage, _ := disk.Usage("/")

	return DiskInfo{
		UsedPercent: usage.UsedPercent,
		UsedGB:      float64(usage.Used) / 1024 / 1024 / 1024,
		TotalGB:     float64(usage.Total) / 1024 / 1024 / 1024,
	}
}
