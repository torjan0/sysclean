package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// safeCaches are known safe-to-clear cache directories under ~/.cache/
var safeCaches = map[string]string{
	"pip":              "Python pip download cache",
	"go-build":         "Go build cache",
	"tracker3":         "GNOME Tracker search index cache",
	"thumbnails":       "Image thumbnail cache",
	"gnome-software":   "GNOME Software app cache",
	"pocl":             "Portable OpenCL cache",
	"vscode-cpptools":  "VSCode C/C++ IntelliSense cache",
	"hashcat":          "Hashcat session cache",
	"mesa_shader_cache": "Mesa GPU shader cache",
	"fontconfig":       "Font configuration cache",
	"flatpak":          "Flatpak data cache",
	"gstreamer-1.0":    "GStreamer plugin cache",
	"matplotlib":       "Matplotlib data cache",
	"Proton":           "Proton (Steam) shader cache",
	"comgr":            "AMD Compiler cache",
	"typescript":       "TypeScript cache",
	"volatility3":      "Volatility memory forensics cache",
	"claude-cli-nodejs": "Claude CLI Node.js cache",
	"ibus":             "IBus input method cache",
	"evolution":        "Evolution mail cache",
	"gnome-desktop-thumbnailer": "GNOME thumbnail generator cache",
}

func scanCache(cfg *Config) ScanResult {
	result := ScanResult{Category: CatCache}
	homeDir := cfg.HomeDir

	// Section 1: ~/.cache/* directories
	cachePath := filepath.Join(homeDir, ".cache")
	if pathExists(cachePath) {
		entries, err := os.ReadDir(cachePath)
		if err == nil {
			for _, entry := range entries {
				if !entry.IsDir() {
					continue
				}
				name := entry.Name()
				fullPath := filepath.Join(cachePath, name)
				size := dirSizeQuick(fullPath)

				if size < 1024*1024 { // skip < 1MB
					continue
				}

				risk := "moderate"
				desc := fmt.Sprintf("Cache: ~/.cache/%s", name)
				if safeDesc, ok := safeCaches[name]; ok {
					risk = "safe"
					desc = safeDesc
				}

				result.Items = append(result.Items, CleanItem{
					Path:        fullPath,
					Description: desc,
					Size:        size,
					IsDir:       true,
					NeedsSudo:   false,
					Risk:        risk,
				})
				result.TotalSize += size
			}
		}
	}

	// Section 2: VSCode caches (~/.config/Code/)
	vscodePath := filepath.Join(homeDir, ".config", "Code")
	if pathExists(vscodePath) {
		cleanableDirs := []struct {
			dir  string
			desc string
		}{
			{"CachedExtensionVSIXs", "VSCode cached extension downloads"},
			{"Cache", "VSCode browser-style cache"},
			{"CachedData", "VSCode V8 compiled data cache"},
			{"Code Cache", "VSCode V8 code cache"},
			{"logs", "VSCode log files"},
			{"GPUCache", "VSCode GPU shader cache"},
			{"DawnGraphiteCache", "VSCode Dawn graphics cache"},
			{"DawnWebGPUCache", "VSCode Dawn WebGPU cache"},
			{"Crashpad", "VSCode crash reports"},
		}

		for _, cd := range cleanableDirs {
			dirPath := filepath.Join(vscodePath, cd.dir)
			if !pathExists(dirPath) {
				continue
			}
			size := dirSizeQuick(dirPath)
			if size < 512*1024 { // skip < 512KB
				continue
			}
			result.Items = append(result.Items, CleanItem{
				Path:        dirPath,
				Description: cd.desc,
				Size:        size,
				IsDir:       true,
				NeedsSudo:   false,
				Risk:        "safe",
			})
			result.TotalSize += size
		}
	}

	// Section 3: Go module cache
	goModCache := filepath.Join(homeDir, "go", "pkg", "mod")
	if pathExists(goModCache) {
		size := dirSizeQuick(goModCache)
		if size > 5*1024*1024 {
			result.Items = append(result.Items, CleanItem{
				Path:        goModCache,
				Description: "Go module cache",
				Size:        size,
				Command:     "go",
				Args:        []string{"clean", "-modcache"},
				NeedsSudo:   false,
				Risk:        "moderate",
			})
			result.TotalSize += size
		}
	}

	// Also check go build cache separately if it wasn't in ~/.cache
	goBuildCache := filepath.Join(homeDir, ".cache", "go-build")
	if !pathExists(goBuildCache) {
		// Check via go env
		out, _, err := runCmd("go", "env", "GOCACHE")
		if err == nil && out != "" && pathExists(out) {
			size := dirSizeQuick(out)
			if size > 5*1024*1024 {
				result.Items = append(result.Items, CleanItem{
					Path:        out,
					Description: "Go build cache",
					Size:        size,
					Command:     "go",
					Args:        []string{"clean", "-cache"},
					NeedsSudo:   false,
					Risk:        "safe",
				})
				result.TotalSize += size
			}
		}
	}

	// Section 4: npm cache
	npmCachePath := filepath.Join(homeDir, ".npm")
	if pathExists(npmCachePath) {
		size := dirSizeQuick(npmCachePath)
		if size > 5*1024*1024 {
			result.Items = append(result.Items, CleanItem{
				Path:        npmCachePath,
				Description: "npm cache",
				Size:        size,
				Command:     "npm",
				Args:        []string{"cache", "clean", "--force"},
				NeedsSudo:   false,
				Risk:        "safe",
			})
			result.TotalSize += size
		}
	}

	// Section 5: Rust/Cargo caches
	cargoRegistry := filepath.Join(homeDir, ".cargo", "registry")
	if pathExists(cargoRegistry) {
		size := dirSizeQuick(cargoRegistry)
		if size > 5*1024*1024 {
			result.Items = append(result.Items, CleanItem{
				Path:        cargoRegistry,
				Description: "Cargo registry cache",
				Size:        size,
				IsDir:       true,
				NeedsSudo:   false,
				Risk:        "moderate",
			})
			result.TotalSize += size
		}
	}

	rustupDownloads := filepath.Join(homeDir, ".rustup", "downloads")
	if pathExists(rustupDownloads) {
		size := dirSizeQuick(rustupDownloads)
		if size > 1024*1024 {
			result.Items = append(result.Items, CleanItem{
				Path:        rustupDownloads,
				Description: "Rustup download cache",
				Size:        size,
				IsDir:       true,
				NeedsSudo:   false,
				Risk:        "safe",
			})
			result.TotalSize += size
		}
	}

	rustupTmp := filepath.Join(homeDir, ".rustup", "tmp")
	if pathExists(rustupTmp) {
		size := dirSizeQuick(rustupTmp)
		if size > 1024*1024 {
			result.Items = append(result.Items, CleanItem{
				Path:        rustupTmp,
				Description: "Rustup temp files",
				Size:        size,
				IsDir:       true,
				NeedsSudo:   false,
				Risk:        "safe",
			})
			result.TotalSize += size
		}
	}

	return result
}
