package system

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Stats represents a snapshot of the system's current health metrics.
type Stats struct {
	CPUUsagePercent    float64 `json:"cpu_usage_percent"` // CPU usage percentage since last sample
	MemoryTotalBytes   uint64  `json:"mem_total_bytes"`   // Total system memory in bytes
	MemoryUsedBytes    uint64  `json:"mem_used_bytes"`    // Memory currently used in bytes
	MemoryUsagePercent float64 `json:"mem_percent"`       // Memory usage percentage
	DiskTotalBytes     uint64  `json:"disk_total_bytes"`  // Total disk size in bytes
	DiskFreeBytes      uint64  `json:"disk_free_bytes"`   // Free disk space in bytes
	DiskUsagePercent   float64 `json:"disk_percent"`      // Disk usage percentage
	SystemUptimeSecs   uint64  `json:"uptime_seconds"`    // System uptime in seconds
	TimestampUnix      int64   `json:"timestamp"`         // Unix timestamp of when this snapshot was taken
}

// Collector maintains system stats and allows background updates.
type Collector struct {
	lastStatsSnapshot Stats        // Stores the last collected stats snapshot
	mutex             sync.RWMutex // Protects lastStatsSnapshot from concurrent access ensures only the function that locks it can modify it
	lastTotalCPUTime  uint64       // Stores last total CPU time for delta calculations
	lastIdleCPUTime   uint64       // Stores last idle CPU time for delta calculations
}

// NewCollector initializes a new Collector instance and returns a pointer.
// Pointer is used so that methods can modify the collector's internal state
// and to avoid copying the struct every time it's passed around.
// to be used as a referance not a value, singlton behaviour
func NewCollector() *Collector {
	return &Collector{}
}

// Start launches a background goroutine that updates the stats every 3 seconds.
// Uses a ticker to periodically call updateStats() without blocking the main thread.
func (collector *Collector) Start() {
	updateTicker := time.NewTicker(time.Second)
	go func() {
		for range updateTicker.C {
			collector.updateStats()
		}
	}()
}

// GetStats returns a snapshot of the most recent stats.
// Uses a read lock to safely allow concurrent readers.
func (collector *Collector) GetStats() Stats {
	collector.mutex.RLock()
	defer collector.mutex.RUnlock()
	return collector.lastStatsSnapshot
}

// updateStats collects all system metrics and updates the lastStatsSnapshot field.
// This is called by Start() periodically.
func (collector *Collector) updateStats() {
	newStatsSnapshot := Stats{
		TimestampUnix: time.Now().Unix(), // capture current time
	}

	// --- 1. CPU Usage ---
	// getCPUUsagePercent calculates CPU usage since last update using delta of total and idle times.
	cpuUsagePercent, totalCPUTime, idleCPUTime := collector.getCPUUsagePercent()
	newStatsSnapshot.CPUUsagePercent = cpuUsagePercent
	collector.lastTotalCPUTime = totalCPUTime
	collector.lastIdleCPUTime = idleCPUTime

	// --- 2. Memory Usage ---
	// getMemoryUsageBytes parses /proc/meminfo for total and available memory.
	memoryTotalBytes, memoryUsedBytes, memoryUsagePercent := collector.getMemoryUsageBytes()
	newStatsSnapshot.MemoryTotalBytes = memoryTotalBytes
	newStatsSnapshot.MemoryUsedBytes = memoryUsedBytes
	newStatsSnapshot.MemoryUsagePercent = memoryUsagePercent

	// --- 3. Disk Usage ---
	// getDiskUsageBytes uses syscall.Statfs to get root partition disk stats.
	diskTotalBytes, diskFreeBytes, diskUsagePercent := collector.getDiskUsageBytes("/")
	newStatsSnapshot.DiskTotalBytes = diskTotalBytes
	newStatsSnapshot.DiskFreeBytes = diskFreeBytes
	newStatsSnapshot.DiskUsagePercent = diskUsagePercent

	// --- 4. Uptime ---
	// getSystemUptimeSecs reads /proc/uptime to get system uptime in seconds.
	newStatsSnapshot.SystemUptimeSecs = collector.getSystemUptimeSecs()

	// Lock while updating shared state
	collector.mutex.Lock()
	collector.lastStatsSnapshot = newStatsSnapshot
	collector.mutex.Unlock()
}

// --- Internal Logic for Linux /proc parsing ---

// getCPUUsagePercent reads /proc/stat and calculates CPU usage as a percentage since last call.
func (collector *Collector) getCPUUsagePercent() (float64, uint64, uint64) {
	procStatFile, err := os.Open("/proc/stat")
	if err != nil {
		return 0, 0, 0 // fallback to zero if unable to read
	}
	defer procStatFile.Close()

	scanner := bufio.NewScanner(procStatFile)
	scanner.Scan()
	firstLine := scanner.Text() // first line is usually "cpu  123 456 789 ..."
	cpuTimeFields := strings.Fields(firstLine)[1:] // skip the "cpu" label

	var totalCPUTime uint64
	for _, cpuTimeStr := range cpuTimeFields {
		value, _ := strconv.ParseUint(cpuTimeStr, 10, 64)
		totalCPUTime += value // sum of all CPU times
	}

	idleCPUTime, _ := strconv.ParseUint(cpuTimeFields[3], 10, 64) // idle time is the 4th field

	if collector.lastTotalCPUTime == 0 {
		// First call, can't compute delta
		return 0, totalCPUTime, idleCPUTime
	}

	// Calculate deltas since last update
	deltaTotalCPUTime := totalCPUTime - collector.lastTotalCPUTime
	deltaIdleCPUTime := idleCPUTime - collector.lastIdleCPUTime

	// CPU usage percentage = (deltaTotalCPUTime - deltaIdleCPUTime) / deltaTotalCPUTime * 100
	cpuUsagePercent := float64(deltaTotalCPUTime-deltaIdleCPUTime) / float64(deltaTotalCPUTime) * 100
	return cpuUsagePercent, totalCPUTime, idleCPUTime
}

// getMemoryUsageBytes reads /proc/meminfo to get total and available memory.
func (collector *Collector) getMemoryUsageBytes() (uint64, uint64, float64) {
	procMemFile, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0, 0
	}
	defer procMemFile.Close()

	var memTotalKB, memAvailableKB uint64
	scanner := bufio.NewScanner(procMemFile)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "MemTotal:") {
			fmt.Sscanf(line, "MemTotal: %d", &memTotalKB) // in KB
		} else if strings.HasPrefix(line, "MemAvailable:") {
			fmt.Sscanf(line, "MemAvailable: %d", &memAvailableKB) // in KB
		}
	}

	memTotalBytes := memTotalKB * 1024
	memUsedBytes := (memTotalKB - memAvailableKB) * 1024
	memUsagePercent := (float64(memUsedBytes) / float64(memTotalBytes)) * 100
	return memTotalBytes, memUsedBytes, memUsagePercent
}

// getDiskUsageBytes uses syscall.Statfs to get total and free space for a given path.
func (collector *Collector) getDiskUsageBytes(path string) (uint64, uint64, float64) {
	var stat syscall.Statfs_t
	err := syscall.Statfs(path, &stat)
	if err != nil {
		return 0, 0, 0
	}

	diskTotalBytes := stat.Blocks * uint64(stat.Bsize)
	diskFreeBytes := stat.Bfree * uint64(stat.Bsize)
	diskUsedBytes := diskTotalBytes - diskFreeBytes
	diskUsagePercent := (float64(diskUsedBytes) / float64(diskTotalBytes)) * 100
	return diskTotalBytes, diskFreeBytes, diskUsagePercent
}

// getSystemUptimeSecs reads /proc/uptime to determine how long the system has been running.
func (collector *Collector) getSystemUptimeSecs() uint64 {
	uptimeData, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(uptimeData))
	if len(fields) > 0 {
		uptimeSecs, _ := strconv.ParseFloat(fields[0], 64) // first field is uptime in seconds
		return uint64(uptimeSecs)
	}
	return 0
}
