package main

import (
	"fmt"
	"strings"
)

func scanAPT(cfg *Config) ScanResult {
	result := ScanResult{Category: CatAPT}

	if !commandExists("apt") && !commandExists("dpkg") {
		result.Error = "APT/dpkg not found - not a Debian/Ubuntu system?"
		return result
	}

	// 1. APT cache size
	aptCachePath := "/var/cache/apt/archives"
	if pathExists(aptCachePath) {
		size := dirSizeQuick(aptCachePath)
		if size > 1024*1024 { // only report if > 1MB
			result.Items = append(result.Items, CleanItem{
				Path:        aptCachePath,
				Description: "APT package cache",
				Size:        size,
				Command:     "apt-get",
				Args:        []string{"clean"},
				NeedsSudo:   true,
				Risk:        "safe",
			})
			result.TotalSize += size
		}
	}

	// 2. Autoremove candidates
	out, _, err := runCmd("apt", "list", "--autoremovable")
	if err == nil {
		count := 0
		var pkgs []string
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, "/") && !strings.HasPrefix(line, "Listing") {
				count++
				parts := strings.SplitN(line, "/", 2)
				if len(parts) > 0 {
					pkgs = append(pkgs, parts[0])
				}
			}
		}
		if count > 0 {
			// Estimate size: query dpkg for installed sizes
			var totalSize int64
			for _, pkg := range pkgs {
				sizeOut, _, err := runCmd("dpkg-query", "--showformat=${Installed-Size}", "-W", pkg)
				if err == nil {
					sz, _ := parseKBInt(sizeOut)
					totalSize += sz * 1024 // dpkg reports in KB
				}
			}
			desc := fmt.Sprintf("%d auto-removable packages", count)
			if cfg.Verbose && len(pkgs) <= 10 {
				desc += " (" + strings.Join(pkgs, ", ") + ")"
			}
			result.Items = append(result.Items, CleanItem{
				Description: desc,
				Size:        totalSize,
				Command:     "apt-get",
				Args:        []string{"autoremove", "--purge", "-y"},
				NeedsSudo:   true,
				Risk:        "safe",
			})
			result.TotalSize += totalSize
		}
	}

	// 3. Residual configs from removed packages
	out, _, err = runCmd("dpkg", "--get-selections")
	if err == nil {
		var residualPkgs []string
		for _, line := range strings.Split(out, "\n") {
			fields := strings.Fields(line)
			if len(fields) == 2 && fields[1] == "deinstall" {
				residualPkgs = append(residualPkgs, fields[0])
			}
		}
		if len(residualPkgs) > 0 {
			desc := fmt.Sprintf("%d packages with residual configs", len(residualPkgs))
			if cfg.Verbose && len(residualPkgs) <= 10 {
				desc += " (" + strings.Join(residualPkgs, ", ") + ")"
			}
			result.Items = append(result.Items, CleanItem{
				Description: desc,
				Size:        0, // negligible
				Command:     "dpkg",
				Args:        append([]string{"--purge"}, residualPkgs...),
				NeedsSudo:   true,
				Risk:        "safe",
			})
		}
	}

	// 4. Old kernel packages
	scanOldKernels(cfg, &result)

	return result
}

func scanOldKernels(cfg *Config, result *ScanResult) {
	current := currentKernel() // e.g., "6.8.0-44-generic"
	if current == "" {
		return
	}
	// Extract version part: "6.8.0-44"
	currentVer := extractKernelVersion(current)
	if currentVer == "" {
		return
	}

	out, _, err := runCmd("dpkg", "-l")
	if err != nil {
		return
	}

	var removable []string
	var totalSize int64
	seen := make(map[string]bool)

	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] != "ii" {
			continue
		}
		pkg := fields[1]

		// Match kernel-related packages
		isKernelPkg := false
		for _, prefix := range []string{"linux-image-", "linux-headers-", "linux-modules-", "linux-modules-extra-"} {
			if strings.HasPrefix(pkg, prefix) {
				isKernelPkg = true
				break
			}
		}
		if !isKernelPkg {
			continue
		}

		pkgVer := extractKernelVersion(pkg)
		if pkgVer == "" || pkgVer == currentVer {
			continue
		}

		// Compare versions - only remove older ones
		if compareKernelVersions(pkgVer, currentVer) < 0 {
			if !seen[pkg] {
				seen[pkg] = true
				removable = append(removable, pkg)
				// Get installed size
				sizeOut, _, err := runCmd("dpkg-query", "--showformat=${Installed-Size}", "-W", pkg)
				if err == nil {
					sz, _ := parseKBInt(sizeOut)
					totalSize += sz * 1024
				}
			}
		}
	}

	if len(removable) > 0 {
		desc := fmt.Sprintf("%d old kernel packages (current: %s)", len(removable), currentVer)
		if cfg.Verbose {
			desc += "\n"
			for _, pkg := range removable {
				desc += "      - " + pkg + "\n"
			}
		}
		result.Items = append(result.Items, CleanItem{
			Description: desc,
			Size:        totalSize,
			Command:     "apt-get",
			Args:        append([]string{"purge", "-y"}, removable...),
			NeedsSudo:   true,
			Risk:        "moderate",
		})
		result.TotalSize += totalSize
	}
}

// extractKernelVersion extracts "6.8.0-44" from strings like "linux-headers-6.8.0-44-generic" or "6.8.0-44-generic"
func extractKernelVersion(s string) string {
	// Find a pattern like X.Y.Z-N
	for _, prefix := range []string{
		"linux-image-", "linux-headers-", "linux-modules-extra-", "linux-modules-",
	} {
		s = strings.TrimPrefix(s, prefix)
	}
	// Now s should be like "6.8.0-44-generic" or "6.8.0-44"
	s = strings.TrimSuffix(s, "-generic")
	s = strings.TrimSuffix(s, "-lowlatency")

	// Validate it looks like a version
	parts := strings.SplitN(s, "-", 2)
	if len(parts) < 2 {
		return ""
	}
	dotParts := strings.Split(parts[0], ".")
	if len(dotParts) < 3 {
		return ""
	}
	return s
}

// compareKernelVersions compares "6.8.0-41" vs "6.8.0-44", returns -1, 0, or 1
func compareKernelVersions(a, b string) int {
	partsA := splitVersion(a)
	partsB := splitVersion(b)
	for i := 0; i < len(partsA) && i < len(partsB); i++ {
		if partsA[i] < partsB[i] {
			return -1
		}
		if partsA[i] > partsB[i] {
			return 1
		}
	}
	if len(partsA) < len(partsB) {
		return -1
	}
	if len(partsA) > len(partsB) {
		return 1
	}
	return 0
}

func splitVersion(v string) []int {
	var nums []int
	for _, part := range strings.FieldsFunc(v, func(r rune) bool {
		return r == '.' || r == '-'
	}) {
		n := 0
		fmt.Sscanf(part, "%d", &n)
		nums = append(nums, n)
	}
	return nums
}

func parseKBInt(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	var val int64
	fmt.Sscanf(s, "%d", &val)
	return val, nil
}
