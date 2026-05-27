package services

import (
	"github.com/shirou/gopsutil/v3/host"
)

type OSInfo struct {
	OS       string
	Platform string
	Family   string
	Kernel   string
	Uptime   uint64
}

func GetOS() OSInfo {
	h, err := host.Info()
	if err != nil {
		return OSInfo{}
	}

	return OSInfo{
		OS:       h.OS,
		Platform: h.Platform,
		Family:   h.PlatformFamily,
		Kernel:   h.KernelVersion,
		Uptime:   h.Uptime,
	}
}
