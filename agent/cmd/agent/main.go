package main

import (
	"fmt"
	"time"
	"pocketadmin/agent/internal/system"
	"pocketadmin/agent/internal/utils"
)

func main() {
		// 1. Create a new collector
		collector := system.NewCollector()

		// 2. Start background updates every 3 seconds
		collector.Start()
	
		// 3. Periodically print the latest stats
		for {
			stats := collector.GetStats()
	
			fmt.Printf("Timestamp: %d\n", stats.TimestampUnix)
			fmt.Printf("CPU Usage: %.2f%%\n", stats.CPUUsagePercent)
			fmt.Printf("Memory: %.2f / %.2f MB (%.2f%%)\n", utils.BytesToMB(stats.MemoryUsedBytes), utils.BytesToMB(stats.MemoryTotalBytes), stats.MemoryUsagePercent)
			fmt.Printf("Disk: %.2f free / %.2f total (%.2f%%)\n", utils.BytesToGB(stats.DiskFreeBytes), utils.BytesToGB(stats.DiskTotalBytes), stats.DiskUsagePercent)
			uptimeMins, uptimeSeconds :=  utils.SecondsToMinutes(stats.SystemUptimeSecs)
			fmt.Printf("Uptime: %d Mins and %d Seconds\n", uptimeMins, uptimeSeconds)
			fmt.Println("-------------------------------------------------")
	
			time.Sleep(1 * time.Second) // adjust how often you want to print
		}
}