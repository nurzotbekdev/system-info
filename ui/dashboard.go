package ui

import (
	"fmt"
	"strings"
	"system_info/services"
	"system_info/utils"
)

func bar(percent float64) string {
	total := 20
	filled := int(percent / 5)

	return "[" +
		strings.Repeat("█", filled) +
		strings.Repeat("░", total-filled) +
		"]"
}

func RenderCPU(c services.CPUInfo) string {
	icon, label := utils.CPUStatus(c.Usage)

	return fmt.Sprintf(
		"CPU   %.2f%% %s %s (%s)",
		c.Usage,
		bar(c.Usage),
		icon,
		label,
	)
}

func RenderRAM(r services.RAMInfo) string {
	icon, label := utils.CPUStatus(r.UsedPercent)

	return fmt.Sprintf(
		"RAM   %.2f%% %s %s (%s)",
		r.UsedPercent,
		bar(r.UsedPercent),
		icon,
		label,
	)
}

func RenderDisk(d services.DiskInfo) string {
	icon, label := utils.CPUStatus(d.UsedPercent)

	return fmt.Sprintf(
		"DISK  %.2f%% %s %s (%s)",
		d.UsedPercent,
		bar(d.UsedPercent),
		icon,
		label,
	)
}

func RenderDashboard() string {

	cpu := services.GetCPU()
	ram := services.GetRAM()
	disk := services.GetDisk()

	return fmt.Sprintf(`[CPU]  %.2f%% %s
[RAM]  %.2f%% %s
[DISK] %.2f%% %s`,
		cpu.Usage, Bar(cpu.Usage),
		ram.UsedPercent, Bar(ram.UsedPercent),
		disk.UsedPercent, Bar(disk.UsedPercent),
	)
}
