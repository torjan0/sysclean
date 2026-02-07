package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func scanLogs(cfg *Config) ScanResult {
	result := ScanResult{Category: CatLogs}

	// 1. Systemd journal
	out, _, err := runCmd("journalctl", "--disk-usage")
	if err == nil {
		// Output like: "Archived and active journals take up 394.1M in the file system."
		parts := strings.Fields(out)
		for i, p := range parts {
			if (strings.HasSuffix(p, "M") || strings.HasSuffix(p, "G") || strings.HasSuffix(p, "K")) &&
				i > 0 {
				sz, err := parseSize(p)
				if err == nil && sz > 50*1024*1024 {
					result.Items = append(result.Items, CleanItem{
						Path:        "/var/log/journal",
						Description: fmt.Sprintf("Systemd journal logs (%s)", formatSize(sz)),
						Size:        sz,
						Command:     "journalctl",
						Args:        []string{"--vacuum-size=100M"},
						NeedsSudo:   true,
						Risk:        "safe",
					})
					result.TotalSize += sz - 100*1024*1024 // estimate savings (keep 100M)
					if result.TotalSize < 0 {
						result.TotalSize = 0
					}
				}
				break
			}
		}
	}

	// 2. /var/log breakdown - find rotated logs and large log dirs
	varLogPath := "/var/log"
	if !pathExists(varLogPath) {
		return result
	}

	// Scan for rotated log files (*.gz, *.1, *.2, etc.)
	var rotatedSize int64
	var rotatedFiles []string
	filepath.WalkDir(varLogPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		name := d.Name()
		isRotated := strings.HasSuffix(name, ".gz") ||
			strings.HasSuffix(name, ".1") ||
			strings.HasSuffix(name, ".2") ||
			strings.HasSuffix(name, ".3") ||
			strings.HasSuffix(name, ".4") ||
			strings.HasSuffix(name, ".old")

		if isRotated {
			if info, err := d.Info(); err == nil {
				rotatedSize += info.Size()
				rotatedFiles = append(rotatedFiles, path)
			}
		}
		return nil
	})

	if rotatedSize > 5*1024*1024 && len(rotatedFiles) > 0 {
		result.Items = append(result.Items, CleanItem{
			Path:        varLogPath,
			Description: fmt.Sprintf("Rotated log files (%d files)", len(rotatedFiles)),
			Size:        rotatedSize,
			Command:     "find",
			Args: []string{varLogPath, "-type", "f", "(", "-name", "*.gz",
				"-o", "-name", "*.1", "-o", "-name", "*.2",
				"-o", "-name", "*.3", "-o", "-name", "*.4",
				"-o", "-name", "*.old", ")", "-delete"},
			NeedsSudo: true,
			Risk:      "safe",
		})
		result.TotalSize += rotatedSize
	}

	// 3. Scan for large application log directories
	appLogDirs := []struct {
		path string
		name string
	}{
		{"/var/log/gvm", "GVM/OpenVAS logs"},
		{"/var/log/apache2", "Apache logs"},
		{"/var/log/postgresql", "PostgreSQL logs"},
		{"/var/log/mysql", "MySQL logs"},
		{"/var/log/samba", "Samba logs"},
		{"/var/log/libvirt", "Libvirt logs"},
		{"/var/log/cups", "CUPS logs"},
		{"/var/log/snort", "Snort IDS logs"},
		{"/var/log/redis", "Redis logs"},
		{"/var/log/tor", "Tor logs"},
		{"/var/log/mosquitto", "Mosquitto MQTT logs"},
		{"/var/log/mullvad-vpn", "Mullvad VPN logs"},
		{"/var/log/privoxy", "Privoxy logs"},
		{"/var/log/notus-scanner", "Notus scanner logs"},
	}

	for _, appLog := range appLogDirs {
		if !pathExists(appLog.path) {
			continue
		}
		size := dirSizeQuick(appLog.path)
		if size < 10*1024*1024 { // skip < 10MB
			continue
		}
		result.Items = append(result.Items, CleanItem{
			Path:        appLog.path,
			Description: appLog.name,
			Size:        size,
			Command:     "find",
			Args:        []string{appLog.path, "-type", "f", "-name", "*.log.*", "-delete"},
			NeedsSudo:   true,
			Risk:        "moderate",
		})
		result.TotalSize += size / 2 // estimate: can reclaim about half (rotated + old)
	}

	return result
}
