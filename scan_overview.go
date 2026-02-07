package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func scanOverview(cfg *Config) ScanResult {
	result := ScanResult{Category: CatOverview}

	// Parse /proc/mounts to know what to skip
	skipFS := map[string]bool{
		"tmpfs": true, "devtmpfs": true, "sysfs": true, "proc": true,
		"devpts": true, "securityfs": true, "cgroup": true, "cgroup2": true,
		"pstore": true, "bpf": true, "tracefs": true, "debugfs": true,
		"hugetlbfs": true, "mqueue": true, "configfs": true, "fusectl": true,
		"efivarfs": true, "ramfs": true, "squashfs": true, "fuse.snapfuse": true,
		"fuse.lxcfs": true, "nsfs": true, "overlay": true,
	}

	out, _, err := runCmd("df", "-B1", "-T")
	if err != nil {
		result.Error = "Failed to run df: " + err.Error()
		return result
	}

	lines := strings.Split(out, "\n")
	if len(lines) < 2 {
		return result
	}

	result.InfoLines = append(result.InfoLines, "")
	result.InfoLines = append(result.InfoLines,
		fmt.Sprintf("  %-30s %8s %8s %8s %6s  %s  %s",
			colorize(Bold, "FILESYSTEM"), colorize(Bold, "SIZE"),
			colorize(Bold, "USED"), colorize(Bold, "AVAIL"),
			colorize(Bold, "USE%"), colorize(Bold, "BAR"), colorize(Bold, "MOUNT")))
	result.InfoLines = append(result.InfoLines, "  "+strings.Repeat("─", 95))

	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}
		fsType := fields[1]
		if skipFS[fsType] {
			continue
		}
		// Also skip snap mounts
		if strings.HasPrefix(fields[6], "/snap/") {
			continue
		}

		device := fields[0]
		totalB, _ := strconv.ParseInt(fields[2], 10, 64)
		usedB, _ := strconv.ParseInt(fields[3], 10, 64)
		availB, _ := strconv.ParseInt(fields[4], 10, 64)
		pctStr := strings.TrimSuffix(fields[5], "%")
		pct, _ := strconv.ParseFloat(pctStr, 64)
		mount := fields[6]

		bar := printBar(float64(usedB), float64(totalB))
		pctColor := usageColor(pct)

		result.InfoLines = append(result.InfoLines,
			fmt.Sprintf("  %-30s %8s %8s %8s %s  %s  %s",
				device,
				formatSize(totalB),
				formatSize(usedB),
				formatSize(availB),
				colorize(pctColor, fmt.Sprintf("%5.1f%%", pct)),
				bar,
				mount,
			))
	}

	// Memory info
	result.InfoLines = append(result.InfoLines, "")
	if memInfo, err := readMemInfo(); err == nil {
		result.InfoLines = append(result.InfoLines,
			fmt.Sprintf("  %s  Total: %s  Used: %s  Available: %s",
				colorize(Bold, "MEMORY"),
				formatSize(memInfo.total),
				formatSize(memInfo.used),
				formatSize(memInfo.avail),
			))
	}

	return result
}

type memInfoData struct {
	total int64
	avail int64
	used  int64
}

func readMemInfo() (memInfoData, error) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return memInfoData{}, err
	}
	defer f.Close()

	var info memInfoData
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		val, _ := strconv.ParseInt(fields[1], 10, 64)
		val *= 1024 // /proc/meminfo reports in KB
		switch fields[0] {
		case "MemTotal:":
			info.total = val
		case "MemAvailable:":
			info.avail = val
		}
	}
	info.used = info.total - info.avail
	return info, nil
}
