package services

import (
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
)

type CPUInfo struct {
	Model string
	Cores int
	Usage float64
}

func GetCPU() CPUInfo {

	models, _ := cpu.Info()
	percent, _ := cpu.Percent(time.Second, false)

	cpuModel := "Unknown"
	if len(models) > 0 {
		cpuModel = models[0].ModelName
	}

	cores := len(models)

	usage := 0.0
	if len(percent) > 0 {
		usage = percent[0]
	}

	return CPUInfo{
		Model: cpuModel,
		Cores: cores,
		Usage: usage,
	}
}
