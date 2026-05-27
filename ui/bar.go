package ui

import "strings"

func Bar(percent float64) string {
	total := 20
	filled := int(percent / 5)

	return "[" +
		strings.Repeat("█", filled) +
		strings.Repeat("░", total-filled) +
		"]"
}
