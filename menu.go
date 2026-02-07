package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func showSummaryTable(results []ScanResult, cfg *Config) {
	fmt.Println()
	printHeader("SCAN RESULTS SUMMARY")
	fmt.Println()

	// Table header
	fmt.Printf("  %s  %-4s  %-22s  %6s  %14s  %s\n",
		colorize(Dim, ""),
		colorize(Bold, "#"),
		colorize(Bold, "CATEGORY"),
		colorize(Bold, "ITEMS"),
		colorize(Bold, "RECLAIMABLE"),
		colorize(Bold, "SUDO?"),
	)
	fmt.Printf("  %s\n", strings.Repeat("─", 70))

	var totalSize int64
	var totalItems int
	idx := 1

	for _, r := range results {
		if r.Category == CatOverview {
			// Print overview info lines
			for _, line := range r.InfoLines {
				fmt.Println(line)
			}
			fmt.Println()
			continue
		}

		itemCount := len(r.Items)
		if itemCount == 0 && r.Error == "" {
			continue
		}

		sudoStr := colorize(Dim, "No")
		info := CategoryInfo[r.Category]
		if info.NeedsSudo {
			sudoStr = colorize(Yellow, "Yes")
		}

		sizeStr := formatSize(r.TotalSize)
		if r.TotalSize > 0 {
			sizeStr = colorize(sizeColor(r.TotalSize), sizeStr)
		} else {
			sizeStr = colorize(Dim, sizeStr)
		}

		errNote := ""
		if r.Error != "" {
			errNote = colorize(Dim, " ("+r.Error+")")
		}

		fmt.Printf("  %-4s  %-22s  %6d  %14s  %-5s%s\n",
			colorize(BoldCyan, fmt.Sprintf("[%d]", idx)),
			info.Name,
			itemCount,
			sizeStr,
			sudoStr,
			errNote,
		)

		totalSize += r.TotalSize
		totalItems += itemCount
		idx++
	}

	fmt.Printf("  %s\n", strings.Repeat("─", 70))
	fmt.Printf("  %-4s  %-22s  %6d  %14s\n",
		"",
		colorize(Bold, "TOTAL"),
		totalItems,
		colorize(sizeColor(totalSize), formatSize(totalSize)),
	)
	fmt.Println()
}

func showInteractiveMenu(results []ScanResult, cfg *Config) []int {
	// Build list of actionable results (skip overview and empty)
	type menuEntry struct {
		index    int // index in original results slice
		selected bool
	}
	var entries []menuEntry
	for i, r := range results {
		if r.Category == CatOverview || (len(r.Items) == 0 && r.Error == "") {
			continue
		}
		if len(r.Items) == 0 {
			continue
		}
		entries = append(entries, menuEntry{index: i, selected: false})
	}

	if len(entries) == 0 {
		fmt.Println(colorize(Green, "  Nothing to clean! Your system is in good shape."))
		return nil
	}

	// Pre-select all "safe" items
	for i, e := range entries {
		allSafe := true
		for _, item := range results[e.index].Items {
			if item.Risk != "safe" {
				allSafe = false
				break
			}
		}
		if allSafe {
			entries[i].selected = true
		}
	}

	for {
		fmt.Println(colorize(Bold, "  Select categories to clean:"))
		fmt.Println()

		for i, e := range entries {
			r := results[e.index]
			info := CategoryInfo[r.Category]

			check := colorize(Dim, "[ ]")
			if e.selected {
				check = colorize(Green, "[*]")
			}

			// Check if all items need sudo and we don't have it
			allNeedSudo := true
			for _, item := range r.Items {
				if !item.NeedsSudo {
					allNeedSudo = false
					break
				}
			}
			unavailable := allNeedSudo && !cfg.IsRoot && !cfg.HasSudo

			sizeStr := colorize(sizeColor(r.TotalSize), formatSize(r.TotalSize))
			nameStr := info.Name
			if unavailable {
				nameStr = colorize(Dim, info.Name+" [needs sudo]")
				sizeStr = colorize(Dim, formatSize(r.TotalSize))
			}

			fmt.Printf("  %s %s. %-25s %s\n",
				check,
				colorize(BoldCyan, fmt.Sprintf("%d", i+1)),
				nameStr,
				sizeStr,
			)
		}

		fmt.Println()
		fmt.Println(colorize(Dim, "  Commands: [1-9] toggle, [a] all, [n] none, [d #] details, [c] confirm, [q] quit"))
		input := readInput(colorize(BoldCyan, "  > "))

		switch strings.ToLower(strings.TrimSpace(input)) {
		case "q", "quit", "exit":
			fmt.Println(colorize(Dim, "  Cancelled."))
			return nil

		case "a", "all":
			for i := range entries {
				entries[i].selected = true
			}
			fmt.Print("\033[2J\033[H") // clear screen
			continue

		case "n", "none":
			for i := range entries {
				entries[i].selected = false
			}
			fmt.Print("\033[2J\033[H")
			continue

		case "c", "confirm":
			var selected []int
			for _, e := range entries {
				if e.selected {
					selected = append(selected, e.index)
				}
			}
			if len(selected) == 0 {
				fmt.Println(colorize(Yellow, "  Nothing selected. Pick categories or press 'q' to quit."))
				continue
			}
			return selected

		default:
			// Check for detail view: "d 2"
			if strings.HasPrefix(input, "d ") || strings.HasPrefix(input, "D ") {
				numStr := strings.TrimSpace(input[2:])
				num, err := strconv.Atoi(numStr)
				if err == nil && num >= 1 && num <= len(entries) {
					showCategoryDetail(results[entries[num-1].index], cfg)
					continue
				}
			}

			// Toggle individual numbers
			for _, part := range strings.Fields(input) {
				num, err := strconv.Atoi(part)
				if err == nil && num >= 1 && num <= len(entries) {
					entries[num-1].selected = !entries[num-1].selected
				}
			}
		}
	}
}

func showCategoryDetail(result ScanResult, cfg *Config) {
	info := CategoryInfo[result.Category]
	fmt.Println()
	printSubHeader(info.Name + " — Detailed Breakdown")
	fmt.Println()

	for i, item := range result.Items {
		riskBadge := colorize(riskColor(item.Risk), "["+strings.ToUpper(item.Risk)+"]")
		sudoBadge := ""
		if item.NeedsSudo {
			sudoBadge = colorize(Yellow, " [sudo]")
		}

		sizeStr := colorize(sizeColor(item.Size), formatSize(item.Size))

		fmt.Printf("  %s %s %s%s\n",
			colorize(Dim, fmt.Sprintf("%2d.", i+1)),
			riskBadge,
			item.Description,
			sudoBadge,
		)
		if item.Path != "" {
			fmt.Printf("     %s %s\n", colorize(Dim, "Path:"), item.Path)
		}
		fmt.Printf("     %s %s\n", colorize(Dim, "Size:"), sizeStr)
		if item.Command != "" {
			cmdStr := item.Command
			if len(item.Args) > 0 {
				cmdStr += " " + strings.Join(item.Args, " ")
			}
			// Truncate very long commands
			if len(cmdStr) > 80 {
				cmdStr = cmdStr[:77] + "..."
			}
			fmt.Printf("     %s %s\n", colorize(Dim, "Cmd:"), colorize(Dim, cmdStr))
		}
		fmt.Println()
	}

	fmt.Printf("  %s %s\n\n",
		colorize(Bold, "Total reclaimable:"),
		colorize(sizeColor(result.TotalSize), formatSize(result.TotalSize)),
	)

	readInput(colorize(Dim, "  Press Enter to return to menu..."))
}

func executeCleanup(results []ScanResult, selectedIndices []int, cfg *Config) {
	fmt.Println()
	printHeader("EXECUTING CLEANUP")
	fmt.Println()

	if cfg.DryRun {
		fmt.Println(colorize(BoldYellow, "  [DRY RUN MODE] — No changes will be made"))
		fmt.Println()
	}

	var totalFreed int64
	var successCount, failCount int

	for _, idx := range selectedIndices {
		r := results[idx]
		info := CategoryInfo[r.Category]

		fmt.Printf("  %s %s\n", colorize(BoldCyan, "►"), colorize(Bold, info.Name))
		fmt.Printf("  %s\n", strings.Repeat("─", len(info.Name)+4))

		for _, item := range r.Items {
			// Skip items that need sudo if we don't have it
			if item.NeedsSudo && !cfg.IsRoot && !cfg.HasSudo {
				fmt.Printf("    %s %s %s\n",
					colorize(Yellow, "⊘"),
					colorize(Dim, "Skipped (needs sudo):"),
					item.Description,
				)
				continue
			}

			sizeStr := ""
			if item.Size > 0 {
				sizeStr = fmt.Sprintf(" (%s)", formatSize(item.Size))
			}
			riskBadge := colorize(riskColor(item.Risk), "["+strings.ToUpper(item.Risk)+"]")

			if cfg.DryRun {
				fmt.Printf("    %s %s Would clean: %s%s\n",
					colorize(Cyan, "○"),
					riskBadge,
					item.Description,
					sizeStr,
				)
				totalFreed += item.Size
				successCount++
				continue
			}

			fmt.Printf("    %s %s Cleaning: %s%s\n",
				colorize(Yellow, "●"),
				riskBadge,
				item.Description,
				sizeStr,
			)

			err := executeSingleItem(item, cfg)
			if err != nil {
				fmt.Printf("    %s Error: %s\n", colorize(Red, "✗"), err.Error())
				failCount++
			} else {
				fmt.Printf("    %s Done\n", colorize(Green, "✓"))
				totalFreed += item.Size
				successCount++
			}
		}
		fmt.Println()
	}

	// Summary
	fmt.Printf("  %s\n", strings.Repeat("═", 50))
	action := "Cleaned"
	if cfg.DryRun {
		action = "Would clean"
	}
	fmt.Printf("  %s: %d items, %s: %d\n",
		colorize(Green, fmt.Sprintf("✓ %s", action)), successCount,
		colorize(Red, "✗ Failed"), failCount,
	)
	fmt.Printf("  %s: %s\n",
		colorize(Bold, "Space freed"),
		colorize(sizeColor(totalFreed), formatSize(totalFreed)),
	)
	fmt.Println()
}

func executeSingleItem(item CleanItem, cfg *Config) error {
	if cfg.DryRun {
		return nil
	}

	if item.Command != "" {
		var err error
		if item.NeedsSudo {
			_, _, err = runCmdSudo(cfg, item.Command, item.Args...)
		} else {
			_, _, err = runCmdLong(item.Command, item.Args...)
		}
		return err
	}

	// Default: remove the path
	if item.Path == "" {
		return fmt.Errorf("no path or command specified")
	}

	if item.IsDir {
		return os.RemoveAll(item.Path)
	}
	return os.Remove(item.Path)
}

func showBeforeAfter(cfg *Config) {
	newUsed, newAvail, newPct, _ := recordDiskUsage()

	fmt.Println()
	printHeader("BEFORE / AFTER")
	fmt.Println()

	// Before
	beforeBar := printBar(float64(cfg.InitialUsed), float64(cfg.InitialUsed+cfg.InitialAvail))
	afterBar := printBar(float64(newUsed), float64(newUsed+newAvail))

	fmt.Printf("  %s  %s  %s used (%s avail) — %.1f%%\n",
		colorize(Bold, "Before:"), beforeBar,
		formatSize(cfg.InitialUsed), formatSize(cfg.InitialAvail),
		cfg.InitialPct,
	)
	fmt.Printf("  %s   %s  %s used (%s avail) — %.1f%%\n",
		colorize(Bold, "After:"), afterBar,
		formatSize(newUsed), formatSize(newAvail),
		newPct,
	)

	freed := cfg.InitialUsed - newUsed
	if freed > 0 {
		fmt.Printf("\n  %s %s\n",
			colorize(BoldGreen, "Total freed:"),
			colorize(BoldGreen, formatSize(freed)),
		)
	}
	fmt.Println()
}
