package utils

func CPUStatus(p float64) (icon string, label string) {
	if p >= 80 {
		return "🔴", "HIGH"
	}
	if p >= 50 {
		return "🟡", "MEDIUM"
	}
	return "🟢", "LOW"
}
