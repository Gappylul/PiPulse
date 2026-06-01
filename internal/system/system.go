package system

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
)

type Status struct {
	CPUTemp     string `json:"cpu_temp"`
	LoadAvg     string `json:"load_avg"`
	MemoryUsage string `json:"memory_usage"`
	DiskUsage   string `json:"disk_usage"`
}

func GetStats() (*Status, error) {
	tempRaw, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp")
	if err != nil {
		return nil, fmt.Errorf("failed to read cpu temp: %w", err)
	}
	tempMilliDegrees, _ := strconv.Atoi(strings.TrimSpace(string(tempRaw)))
	celsius := float64(tempMilliDegrees) / 1000

	loadRaw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return nil, fmt.Errorf("failed to read load averages: %w", err)
	}
	loadFields := strings.Fields(string(loadRaw))
	loadString := strings.Join(loadFields[:3], " ")

	memRaw, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return nil, fmt.Errorf("failed to read meminfo: %w", err)
	}

	memTotal, memAvailable := 0, 0
	for _, line := range strings.Split(string(memRaw), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		if fields[0] == "MemTotal:" {
			memTotal, _ = strconv.Atoi(fields[1])
		}
		if fields[0] == "MemAvailable:" {
			memAvailable, _ = strconv.Atoi(fields[1])
		}
	}

	memPercent := 0.0
	if memTotal > 0 {
		memUsed := memTotal - memAvailable
		memPercent = (float64(memUsed) / float64(memTotal)) * 100
	}

	var stat syscall.Statfs_t
	if err = syscall.Statfs("/", &stat); err != nil {
		return nil, fmt.Errorf("failed to read disk stat: %w", err)
	}
	allBytes := stat.Blocks * uint64(stat.Bsize)
	freeBytes := stat.Bavail * uint64(stat.Bsize)

	diskPercent := 0.0
	if allBytes > 0 {
		usedBytes := allBytes - freeBytes
		diskPercent = (float64(usedBytes) / float64(allBytes)) * 100
	}

	return &Status{
		CPUTemp:     fmt.Sprintf("%.1f°C", celsius),
		LoadAvg:     loadString,
		MemoryUsage: fmt.Sprintf("%.1f%% (of %.1f GB)", memPercent, float64(memTotal)/(1024*1024)),
		DiskUsage:   fmt.Sprintf("%.1f%% used", diskPercent),
	}, nil
}