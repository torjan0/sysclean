package main

import (
	"strconv"
	"strings"
)

func scanDocker(cfg *Config) ScanResult {
	result := ScanResult{Category: CatDocker}

	if !commandExists("docker") {
		result.Error = "Docker not installed"
		return result
	}

	// Check if docker daemon is running
	_, _, err := runCmd("docker", "info")
	if err != nil {
		result.Error = "Docker daemon not running or not accessible"
		return result
	}

	// Parse docker system df
	out, _, err := runCmd("docker", "system", "df")
	if err != nil {
		result.Error = "Failed to get docker disk usage: " + err.Error()
		return result
	}

	// Parse output lines: TYPE  TOTAL  ACTIVE  SIZE  RECLAIMABLE
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		typeName := fields[0]
		if typeName == "TYPE" {
			continue
		}

		// Find the reclaimable size - it's before the percentage in parentheses
		var reclaimStr string
		for i := len(fields) - 1; i >= 0; i-- {
			if strings.HasPrefix(fields[i], "(") {
				if i > 0 {
					reclaimStr = fields[i-1]
				}
				break
			}
			if i == len(fields)-1 && !strings.HasPrefix(fields[i], "(") {
				reclaimStr = fields[i]
			}
		}

		reclaimable := parseDockerSize(reclaimStr)
		if reclaimable <= 0 {
			continue
		}

		var cmd, risk string
		var args []string
		switch typeName {
		case "Images":
			cmd = "docker"
			args = []string{"image", "prune", "-af"}
			risk = "moderate"
		case "Containers":
			cmd = "docker"
			args = []string{"container", "prune", "-f"}
			risk = "safe"
		case "Local":
			cmd = "docker"
			args = []string{"volume", "prune", "-f"}
			risk = "moderate"
		case "Build":
			cmd = "docker"
			args = []string{"builder", "prune", "-af"}
			risk = "safe"
		default:
			continue
		}

		result.Items = append(result.Items, CleanItem{
			Description: "Docker " + strings.ToLower(typeName) + " (reclaimable)",
			Size:        reclaimable,
			Command:     cmd,
			Args:        args,
			NeedsSudo:   false,
			Risk:        risk,
		})
		result.TotalSize += reclaimable
	}

	// If multiple items, offer all-in-one prune instead
	if result.TotalSize > 0 && len(result.Items) > 1 {
		total := result.TotalSize
		result.Items = []CleanItem{{
			Description: "Docker system prune (all unused images, containers, cache)",
			Size:        total,
			Command:     "docker",
			Args:        []string{"system", "prune", "-af", "--volumes"},
			NeedsSudo:   false,
			Risk:        "moderate",
		}}
	}

	return result
}

func parseDockerSize(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "0B" {
		return 0
	}

	// Docker uses decimal units: kB, MB, GB, TB
	multiplier := float64(1)
	numStr := s

	if strings.HasSuffix(s, "TB") {
		multiplier = 1e12
		numStr = strings.TrimSuffix(s, "TB")
	} else if strings.HasSuffix(s, "GB") {
		multiplier = 1e9
		numStr = strings.TrimSuffix(s, "GB")
	} else if strings.HasSuffix(s, "MB") {
		multiplier = 1e6
		numStr = strings.TrimSuffix(s, "MB")
	} else if strings.HasSuffix(s, "kB") {
		multiplier = 1e3
		numStr = strings.TrimSuffix(s, "kB")
	} else if strings.HasSuffix(s, "B") {
		numStr = strings.TrimSuffix(s, "B")
	}

	numStr = strings.TrimSpace(numStr)
	val, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0
	}
	return int64(val * multiplier)
}
