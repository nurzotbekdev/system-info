package services

import (
	"github.com/shirou/gopsutil/v3/mem"
)

type RAMInfo struct {
	UsedPercent float64
	UsedGB      float64
	TotalGB     float64
}

func GetRAM() RAMInfo {
	v, _ := mem.VirtualMemory()

	return RAMInfo{
		UsedPercent: v.UsedPercent,
		UsedGB:      float64(v.Used) / 1024 / 1024 / 1024,
		TotalGB:     float64(v.Total) / 1024 / 1024 / 1024,
	}
}
