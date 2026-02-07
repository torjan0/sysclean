package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func scanSnap(cfg *Config) ScanResult {
	result := ScanResult{Category: CatSnap}

	if !commandExists("snap") {
		result.Error = "snap not installed"
		return result
	}

	// 1. Find disabled (old) snap revisions
	out, _, err := runCmd("snap", "list", "--all")
	if err != nil {
		result.Error = "Failed to list snaps: " + err.Error()
		return result
	}

	var disabledSnaps []struct {
		name string
		rev  string
		size int64
	}

	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "disabled") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				name := fields[0]
				rev := fields[2]
				// Try to get snap file size
				snapPath := fmt.Sprintf("/var/lib/snapd/snaps/%s_%s.snap", name, rev)
				size := fileSize(snapPath)
				disabledSnaps = append(disabledSnaps, struct {
					name string
					rev  string
					size int64
				}{name, rev, size})
			}
		}
	}

	if len(disabledSnaps) > 0 {
		var totalSize int64
		for _, s := range disabledSnaps {
			totalSize += s.size
			result.Items = append(result.Items, CleanItem{
				Path:        fmt.Sprintf("/var/lib/snapd/snaps/%s_%s.snap", s.name, s.rev),
				Description: fmt.Sprintf("Old snap revision: %s (rev %s)", s.name, s.rev),
				Size:        s.size,
				Command:     "snap",
				Args:        []string{"remove", s.name, "--revision=" + s.rev},
				NeedsSudo:   true,
				Risk:        "safe",
			})
		}
		result.TotalSize += totalSize
	}

	// 2. Scan ~/snap/*/common/.cache/ and ~/snap/*/common/.local/
	snapDir := filepath.Join(cfg.HomeDir, "snap")
	if !pathExists(snapDir) {
		return result
	}

	entries, err := os.ReadDir(snapDir)
	if err != nil {
		return result
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		snapName := entry.Name()

		// Check common/.cache
		cachePath := filepath.Join(snapDir, snapName, "common", ".cache")
		if pathExists(cachePath) {
			size := dirSizeQuick(cachePath)
			if size > 5*1024*1024 { // only report if > 5MB
				result.Items = append(result.Items, CleanItem{
					Path:        cachePath,
					Description: fmt.Sprintf("Snap cache: %s", snapName),
					Size:        size,
					IsDir:       true,
					NeedsSudo:   false,
					Risk:        "safe",
				})
				result.TotalSize += size
			}
		}

		// Check for app-specific cache patterns
		// Discord stores modules in config dir within snap
		// Spotify stores music data cache
		scanSnapAppData(cfg, snapName, &result)
	}

	// 3. Snap download cache (/var/lib/snapd/cache)
	snapCachePath := "/var/lib/snapd/cache"
	if pathExists(snapCachePath) {
		size := dirSizeQuick(snapCachePath)
		if size > 10*1024*1024 {
			result.Items = append(result.Items, CleanItem{
				Path:        snapCachePath,
				Description: "Snap download cache",
				Size:        size,
				IsDir:       true,
				NeedsSudo:   true,
				Risk:        "safe",
			})
			result.TotalSize += size
		}
	}

	return result
}

func scanSnapAppData(cfg *Config, snapName string, result *ScanResult) {
	snapDir := filepath.Join(cfg.HomeDir, "snap", snapName)

	// Look for current/<app-specific-cache> patterns
	// Each snap revision has its own numbered directory
	entries, err := os.ReadDir(snapDir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "common" {
			continue
		}
		revDir := filepath.Join(snapDir, entry.Name())

		// Browser-like patterns: .config/<app>/Cache, .cache/
		configCache := filepath.Join(revDir, ".config")
		if pathExists(configCache) {
			subEntries, err := os.ReadDir(configCache)
			if err != nil {
				continue
			}
			for _, sub := range subEntries {
				if !sub.IsDir() {
					continue
				}
				cacheDir := filepath.Join(configCache, sub.Name(), "Cache")
				if pathExists(cacheDir) {
					size := dirSizeQuick(cacheDir)
					if size > 5*1024*1024 {
						result.Items = append(result.Items, CleanItem{
							Path:        cacheDir,
							Description: fmt.Sprintf("Snap %s/%s app cache", snapName, sub.Name()),
							Size:        size,
							IsDir:       true,
							NeedsSudo:   false,
							Risk:        "safe",
						})
						result.TotalSize += size
					}
				}
			}
		}
	}
}
