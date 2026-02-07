package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// Known snap app cache locations and what's safe to clean
var snapAppCaches = []struct {
	snapName    string
	displayName string
	cachePaths  []string // relative to ~/snap/<name>/common/
}{
	{
		"spotify",
		"Spotify",
		[]string{".cache/spotify/Data"},
	},
	{
		"firefox",
		"Firefox",
		[]string{
			".cache/mozilla/firefox",
			".mozilla/firefox/*/storage/default/*/cache",
		},
	},
	{
		"chromium",
		"Chromium",
		[]string{
			"chromium/Default/Cache",
			"chromium/Default/Code Cache",
			"chromium/Default/GPUCache",
			"chromium/Default/Service Worker/CacheStorage",
		},
	},
	{
		"brave",
		"Brave Browser",
		[]string{
			".config/BraveSoftware/Brave-Browser/Default/Cache",
			".config/BraveSoftware/Brave-Browser/Default/Code Cache",
			".config/BraveSoftware/Brave-Browser/Default/GPUCache",
		},
	},
	{
		"discord",
		"Discord",
		[]string{
			".config/discord/Cache",
			".config/discord/Code Cache",
			".config/discord/GPUCache",
		},
	},
	{
		"telegram-desktop",
		"Telegram",
		[]string{".local/share/TelegramDesktop/tdata/user_data/cache"},
	},
	{
		"signal-desktop",
		"Signal",
		[]string{
			".config/Signal/Cache",
			".config/Signal/Code Cache",
			".config/Signal/GPUCache",
		},
	},
}

func scanBrowser(cfg *Config) ScanResult {
	result := ScanResult{Category: CatBrowser}
	snapDir := filepath.Join(cfg.HomeDir, "snap")

	if !pathExists(snapDir) {
		result.Error = "No ~/snap directory found"
		return result
	}

	// Scan known snap app caches
	for _, app := range snapAppCaches {
		appBase := filepath.Join(snapDir, app.snapName)
		if !pathExists(appBase) {
			continue
		}

		for _, relCache := range app.cachePaths {
			// Try under common/ first
			cachePath := filepath.Join(appBase, "common", relCache)

			// Handle glob patterns in paths (e.g., firefox profiles)
			if containsGlob(relCache) {
				matches, _ := filepath.Glob(cachePath)
				for _, match := range matches {
					addBrowserCacheItem(match, app.displayName, &result)
				}
				continue
			}

			addBrowserCacheItem(cachePath, app.displayName, &result)
		}

		// Also scan numbered revision directories
		entries, err := os.ReadDir(appBase)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() || entry.Name() == "common" {
				continue
			}
			for _, relCache := range app.cachePaths {
				cachePath := filepath.Join(appBase, entry.Name(), relCache)
				if containsGlob(relCache) {
					matches, _ := filepath.Glob(cachePath)
					for _, match := range matches {
						addBrowserCacheItem(match, app.displayName, &result)
					}
					continue
				}
				addBrowserCacheItem(cachePath, app.displayName, &result)
			}
		}
	}

	// Scan for any other snap apps with .cache directories we haven't covered
	knownSnaps := make(map[string]bool)
	for _, app := range snapAppCaches {
		knownSnaps[app.snapName] = true
	}

	snapEntries, err := os.ReadDir(snapDir)
	if err == nil {
		for _, entry := range snapEntries {
			if !entry.IsDir() || knownSnaps[entry.Name()] {
				continue
			}
			// Check common/.cache
			cachePath := filepath.Join(snapDir, entry.Name(), "common", ".cache")
			if pathExists(cachePath) {
				size := dirSizeQuick(cachePath)
				if size > 5*1024*1024 {
					result.Items = append(result.Items, CleanItem{
						Path:        cachePath,
						Description: fmt.Sprintf("Snap %s cache", entry.Name()),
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

	return result
}

func addBrowserCacheItem(path, appName string, result *ScanResult) {
	if !pathExists(path) {
		return
	}
	size := dirSizeQuick(path)
	if size < 5*1024*1024 { // skip < 5MB
		return
	}
	result.Items = append(result.Items, CleanItem{
		Path:        path,
		Description: fmt.Sprintf("%s cache", appName),
		Size:        size,
		IsDir:       true,
		NeedsSudo:   false,
		Risk:        "safe",
	})
	result.TotalSize += size
}

func containsGlob(s string) bool {
	for _, c := range s {
		if c == '*' || c == '?' || c == '[' {
			return true
		}
	}
	return false
}
