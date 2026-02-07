package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

func scanLargeFiles(cfg *Config) ScanResult {
	result := ScanResult{Category: CatLargeFile}

	homeDir := cfg.HomeDir
	if homeDir == "" {
		result.Error = "Could not determine home directory"
		return result
	}

	// Get the device ID of the home directory to avoid crossing filesystems
	homeDev, err := getDeviceID(homeDir)
	if err != nil {
		result.Error = "Could not stat home directory: " + err.Error()
		return result
	}

	// Skip directories that are common deep trees with no user files
	skipDirs := map[string]bool{
		".local/share/flatpak": true,
		".local/share/Steam":  true,
		".rustup/toolchains":  true,
		".cargo/registry":     true,
		".npm":                true,
		"snap":                true,
		".cache":              true,
		".config":             true,
		".vscode":             true,
		".wine":               true,
		".paradoxlauncher":    true,
		".local/share/waydroid": true,
	}

	type largeFile struct {
		path string
		size int64
		ext  string
	}

	var files []largeFile
	minSize := cfg.MinSize

	filepath.WalkDir(homeDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		// Get relative path for skip check
		relPath, _ := filepath.Rel(homeDir, path)

		// Check excludes
		if isExcluded(path, cfg.Excludes) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			// Skip hidden dirs that are in our skip list
			for skipDir := range skipDirs {
				if relPath == skipDir || strings.HasPrefix(relPath, skipDir+"/") {
					return filepath.SkipDir
				}
			}

			// Check if this directory is on a different filesystem
			var stat syscall.Stat_t
			if err := syscall.Stat(path, &stat); err == nil {
				if stat.Dev != homeDev {
					return filepath.SkipDir
				}
			}
			return nil
		}

		// Regular file
		info, err := d.Info()
		if err != nil {
			return nil
		}

		if info.Size() >= minSize {
			ext := strings.ToLower(filepath.Ext(path))
			files = append(files, largeFile{
				path: path,
				size: info.Size(),
				ext:  ext,
			})
		}
		return nil
	})

	// Sort by size descending
	sort.Slice(files, func(i, j int) bool {
		return files[i].size > files[j].size
	})

	// Limit to top 50
	if len(files) > 50 {
		files = files[:50]
	}

	for _, f := range files {
		risk := classifyFileRisk(f.ext)
		desc := fmt.Sprintf("Large file: %s", f.path)

		item := CleanItem{
			Path:        f.path,
			Description: desc,
			Size:        f.size,
			NeedsSudo:   false,
			Risk:        risk,
		}

		// If backup dir is set, the cleanup action is move instead of delete
		if cfg.BackupDir != "" {
			item.Command = "mv"
			item.Args = []string{f.path, cfg.BackupDir + "/"}
		}

		result.Items = append(result.Items, item)
		result.TotalSize += f.size
	}

	return result
}

func classifyFileRisk(ext string) string {
	switch ext {
	case ".zip", ".tar", ".gz", ".bz2", ".xz", ".7z", ".rar",
		".iso", ".img", ".dmg":
		return "safe" // likely downloads, can re-download
	case ".mp4", ".mkv", ".avi", ".mov", ".wmv", ".flv", ".webm",
		".mp3", ".flac", ".wav", ".ogg":
		return "safe" // media files
	case ".deb", ".rpm", ".snap", ".appimage", ".msi", ".exe":
		return "safe" // installers
	case ".log", ".tmp", ".bak", ".old", ".swp":
		return "safe" // temp/log files
	case ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx",
		".odt", ".ods":
		return "moderate" // documents - might be important
	case ".so", ".o", ".a", ".pyc":
		return "safe" // compiled objects, can rebuild
	case ".pack":
		return "moderate" // git pack files
	default:
		return "caution"
	}
}
