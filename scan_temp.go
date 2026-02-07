package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func scanTemp(cfg *Config) ScanResult {
	result := ScanResult{Category: CatTemp}
	cutoff := time.Now().Add(-24 * time.Hour) // files older than 1 day

	// 1. /tmp - scan for old files
	scanTempDir("/tmp", cutoff, false, &result)

	// 2. /var/tmp - scan for old files
	scanTempDir("/var/tmp", cutoff, true, &result)

	// 3. Old systemd private temp dirs in /tmp
	tmpEntries, err := os.ReadDir("/tmp")
	if err == nil {
		for _, entry := range tmpEntries {
			if entry.IsDir() && hasPrefix(entry.Name(), "systemd-private-") {
				fullPath := filepath.Join("/tmp", entry.Name())
				info, err := entry.Info()
				if err != nil {
					continue
				}
				if info.ModTime().Before(cutoff) {
					size := dirSizeQuick(fullPath)
					if size > 0 {
						result.Items = append(result.Items, CleanItem{
							Path:        fullPath,
							Description: "Old systemd private temp directory",
							Size:        size,
							IsDir:       true,
							NeedsSudo:   true,
							Risk:        "safe",
						})
						result.TotalSize += size
					}
				}
			}
		}
	}

	return result
}

func scanTempDir(dir string, cutoff time.Time, needsSudo bool, result *ScanResult) {
	if !pathExists(dir) {
		return
	}

	var totalSize int64
	var fileCount int

	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path == dir {
			return nil
		}
		// Only scan depth 1 for directories
		if d.IsDir() {
			relPath, _ := filepath.Rel(dir, path)
			if len(filepath.SplitList(relPath)) > 1 {
				return filepath.SkipDir
			}
			// Skip systemd-private dirs (handled separately)
			if hasPrefix(d.Name(), "systemd-private-") {
				return filepath.SkipDir
			}
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		if info.ModTime().Before(cutoff) {
			totalSize += info.Size()
			fileCount++
		}
		return nil
	})

	if totalSize > 1024*1024 { // only report if > 1MB
		result.Items = append(result.Items, CleanItem{
			Path:        dir,
			Description: fmt.Sprintf("Old temp files in %s (%d files, >24h old)", dir, fileCount),
			Size:        totalSize,
			Command:     "find",
			Args: []string{dir, "-mindepth", "1", "-mtime", "+0",
				"-not", "-name", "systemd-private-*", "-delete"},
			NeedsSudo: needsSudo,
			Risk:      "safe",
		})
		result.TotalSize += totalSize
	}
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}
