/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"system_info/schemas"
	"system_info/services"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

var format string

// exportCmd represents the export command
var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		data := schemas.SystemInfo{
			CPU:     services.GetCPU(),
			RAM:     services.GetRAM(),
			Disk:    services.GetDisk(),
			Network: services.GetNetwork(),
			OS:      services.GetOS(),
		}

		var output []byte
		var err error
		var filename string = "system"

		switch format {
		case "json":
			output, err = json.MarshalIndent(data, "", "  ")
			filename += ".json"

		case "yaml":
			output, err = yaml.Marshal(data)
			filename += ".yml"

		case "xml":
			output, err = xml.MarshalIndent(data, "", "  ")
			filename += ".xml"

		default:
			color.Yellow("Invalid format! Use: json | yaml | xml")
			return
		}

		if err != nil {
			color.Red("Error: %v", err)
			return
		}

		err = os.WriteFile(filename, output, 0644)
		if err != nil {
			color.Red("File write error: %v", err)
			return
		}

		color.Green("Exported successfully: %s", filename)
	},
}

func init() {
	exportCmd.Flags().StringVarP(&format, "format", "f", "json", "Export format (json|yaml|xml)")
	rootCmd.AddCommand(exportCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// exportCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// exportCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
