package services

import (
	"os"

	"github.com/shirou/gopsutil/v3/net"
)

type NetworkInfo struct {
	Hostname   string
	Interfaces int
}

func GetNetwork() NetworkInfo {
	hostname, _ := os.Hostname()

	interfaces, err := net.Interfaces()
	if err != nil {
		return NetworkInfo{
			Hostname: hostname,
		}
	}

	return NetworkInfo{
		Hostname:   hostname,
		Interfaces: len(interfaces),
	}
}
