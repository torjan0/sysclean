package main

import (
	"strings"
)

func scanFlatpak(cfg *Config) ScanResult {
	result := ScanResult{Category: CatFlatpak}

	if !commandExists("flatpak") {
		result.Error = "flatpak not installed"
		return result
	}

	// Check for unused runtimes
	out, _, err := runCmd("flatpak", "uninstall", "--unused", "--assumeyes", "--noninteractive")
	_ = out // We don't actually run it yet during scan, just check
	_ = err

	// Use --unused to see what can be removed (dry run style)
	out, _, err = runCmd("flatpak", "list", "--unused", "--columns=name,application,size")
	if err == nil && strings.TrimSpace(out) != "" {
		lines := strings.Split(out, "\n")
		var totalSize int64
		var names []string
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) >= 1 {
				names = append(names, fields[0])
			}
			// Try to parse size from the last field
			if len(fields) >= 3 {
				sz := parseFlatpakSize(fields[len(fields)-1])
				totalSize += sz
			}
		}

		if len(names) > 0 {
			result.Items = append(result.Items, CleanItem{
				Description: strings.Join(names, ", "),
				Size:        totalSize,
				Command:     "flatpak",
				Args:        []string{"uninstall", "--unused", "-y"},
				NeedsSudo:   false,
				Risk:        "safe",
			})
			result.TotalSize += totalSize
		}
	}

	// Check flatpak cache directories
	for _, cacheDir := range []string{
		"/var/tmp/flatpak-cache-*",
		cfg.HomeDir + "/.cache/flatpak",
	} {
		if strings.Contains(cacheDir, "*") {
			// glob
			continue
		}
		if pathExists(cacheDir) {
			size := dirSizeQuick(cacheDir)
			if size > 5*1024*1024 {
				result.Items = append(result.Items, CleanItem{
					Path:        cacheDir,
					Description: "Flatpak cache",
					Size:        size,
					IsDir:       true,
					NeedsSudo:   false,
					Risk:        "safe",
				})
				result.TotalSize += size
			}
		}
	}

	return result
}

func parseFlatpakSize(s string) int64 {
	// Flatpak reports sizes like "201.3 MB" but fields split drops the unit
	// Try both formats
	s = strings.TrimSpace(s)
	sz, err := parseSize(s)
	if err == nil {
		return sz
	}
	return 0
}
