package utils

func BytesToMB(bytes uint64) float64 {
	// KB * MB
	return float64(bytes) / (1024 * 1024) 
}

func BytesToGB(bytes uint64) float64 {
	// KB * MB * GB
	return float64(bytes) / (1024 * 1024 * 1024) 
}

func SecondsToMinutes(seconds uint64) (uint64, uint64) {
	return seconds / 60, seconds % 60
}