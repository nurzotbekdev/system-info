/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"system_info/services"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	cpu       bool
	ram       bool
	disk      bool
	all       bool
	net       bool
	os_system bool
)

// sysinfoCmd represents the sysinfo command
var sysinfoCmd = &cobra.Command{
	Use:   "sysinfo",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		if all {
			cpuData := services.GetCPU()
			ramData := services.GetRAM()
			diskData := services.GetDisk()
			netData := services.GetNetwork()
			osData := services.GetOS()

			color.Green(fmt.Sprintf("CPU: %.2f%% used", cpuData.Usage))
			color.Cyan(fmt.Sprintf("RAM: %.2f%% used", ramData.UsedPercent))
			color.Yellow(fmt.Sprintf("DISK: %.2f%% used", diskData.UsedPercent))
			color.Magenta(fmt.Sprintf("NETWORK: %s | Interfaces: %d", netData.Hostname, netData.Interfaces))
			color.Cyan(fmt.Sprintf("OS: %s | %s", osData.OS, osData.Platform))
			return
		}

		if cpu {
			cpuData := services.GetCPU()
			color.Green(fmt.Sprintf("CPU: %s | %d cores | %.2f%%",
				cpuData.Model, cpuData.Cores, cpuData.Usage))
		}

		if ram {
			ramData := services.GetRAM()
			color.Cyan(fmt.Sprintf("RAM: %.2f%%", ramData.UsedPercent))
		}

		if disk {
			diskData := services.GetDisk()
			color.Yellow(fmt.Sprintf("DISK: %.2f%%", diskData.UsedPercent))
		}

		if net {
			netData := services.GetNetwork()

			color.Magenta(fmt.Sprintf(
				"NETWORK: Hostname: %s | Interfaces: %d",
				netData.Hostname,
				netData.Interfaces,
			))
		}

		if os_system {
			osData := services.GetOS()
			color.Cyan(fmt.Sprintf("OS: %s | Platform: %s | Kernel: %s",
				osData.OS, osData.Platform, osData.Kernel))
		}
	},
}

func init() {
	sysinfoCmd.Flags().BoolVarP(&cpu, "cpu", "c", false, "Show CPU info")
	sysinfoCmd.Flags().BoolVarP(&ram, "ram", "r", false, "Show RAM info")
	sysinfoCmd.Flags().BoolVarP(&disk, "disk", "d", false, "Show Disk info")
	sysinfoCmd.Flags().BoolVarP(&net, "net", "n", false, "Show Network info")
	sysinfoCmd.Flags().BoolVarP(&os_system, "os", "o", false, "Show Os info")
	sysinfoCmd.Flags().BoolVarP(&all, "all", "a", false, "Show all system info")
	rootCmd.AddCommand(sysinfoCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// sysinfoCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// sysinfoCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
