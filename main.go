package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

const version = "1.0.0"

func main() {
	cfg := parseFlags()

	// Detect privileges
	cfg.IsRoot, cfg.HasSudo, cfg.Username, cfg.HomeDir = detectPrivileges()

	// Set global color setting
	globalNoColor = cfg.NoColor

	// Auto-disable color and enable scan-only if not a terminal
	if !isTerminal() {
		globalNoColor = true
		if !cfg.JSON {
			cfg.ScanOnly = true
		}
	}

	// Record initial disk state for before/after
	cfg.InitialUsed, cfg.InitialAvail, cfg.InitialPct, cfg.RootDevice = recordDiskUsage()

	// Banner
	if !cfg.JSON {
		printBanner(cfg)
	}

	// Determine categories to scan
	categories := AllCategories
	if cfg.Category != "" {
		cat := Category(strings.ToLower(cfg.Category))
		found := false
		for _, c := range AllCategories {
			if c == cat {
				found = true
				break
			}
		}
		if !found {
			fmt.Fprintf(os.Stderr, "Unknown category: %s\n", cfg.Category)
			fmt.Fprintf(os.Stderr, "Available: %s\n", strings.Join(categoryNames(), ", "))
			os.Exit(1)
		}
		categories = []Category{cat}
	}

	// Run scanners
	var results []ScanResult
	if !cfg.JSON {
		fmt.Println()
		printSubHeader("Scanning system")
		fmt.Println()
	}

	for _, cat := range categories {
		info := CategoryInfo[cat]
		if !cfg.JSON {
			printScanStart(info.Name)
		}
		result := runScanner(cat, cfg)
		if !cfg.JSON {
			printScanDone(info.Name, result)
		}
		results = append(results, result)
	}

	// Output
	if cfg.JSON {
		outputJSON(results, cfg)
		return
	}

	showSummaryTable(results, cfg)

	if cfg.ScanOnly {
		return
	}

	// Interactive cleanup
	selected := showInteractiveMenu(results, cfg)
	if len(selected) > 0 {
		if cfg.DryRun || confirm(colorize(BoldYellow, "  Proceed with cleanup?")) {
			executeCleanup(results, selected, cfg)
			if !cfg.DryRun {
				showBeforeAfter(cfg)
			}
		} else {
			fmt.Println(colorize(Dim, "  Cancelled."))
		}
	}
}

func parseFlags() *Config {
	cfg := &Config{}
	flag.BoolVar(&cfg.ScanOnly, "scan-only", false, "Report findings without offering cleanup")
	flag.BoolVar(&cfg.DryRun, "dry-run", false, "Show what would be cleaned without executing")
	flag.BoolVar(&cfg.JSON, "json", false, "Output results in JSON format")
	flag.BoolVar(&cfg.Verbose, "verbose", false, "Show detailed output")
	flag.BoolVar(&cfg.NoColor, "no-color", false, "Disable colored output")
	flag.StringVar(&cfg.BackupDir, "backup-dir", "", "Directory to move large files to instead of deleting")
	minSizeStr := flag.String("min-size", "50M", "Minimum file size for large file finder")
	excludeList := flag.String("exclude", "", "Comma-separated paths to exclude from scanning")
	flag.StringVar(&cfg.Category, "category", "", "Only scan a specific category")
	showVersion := flag.Bool("version", false, "Show version and exit")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "sysclean - Linux System Disk Cleanup Tool v%s\n\n", version)
		fmt.Fprintf(os.Stderr, "Usage: sysclean [flags]\n\nFlags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nCategories:\n")
		for _, cat := range AllCategories {
			info := CategoryInfo[cat]
			fmt.Fprintf(os.Stderr, "  %-12s %s\n", string(cat), info.Description)
		}
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  sysclean                          Full interactive scan and cleanup\n")
		fmt.Fprintf(os.Stderr, "  sysclean --scan-only              Just report, don't offer cleanup\n")
		fmt.Fprintf(os.Stderr, "  sysclean --dry-run                Show what would be cleaned\n")
		fmt.Fprintf(os.Stderr, "  sysclean --category cache         Only scan user caches\n")
		fmt.Fprintf(os.Stderr, "  sysclean --json --scan-only       JSON output for scripting\n")
		fmt.Fprintf(os.Stderr, "  sudo sysclean                     Full access (all categories)\n")
		fmt.Fprintf(os.Stderr, "  sysclean --backup-dir /mnt/bak    Move large files instead of deleting\n")
	}

	flag.Parse()

	if *showVersion {
		fmt.Printf("sysclean v%s\n", version)
		os.Exit(0)
	}

	var err error
	cfg.MinSize, err = parseSize(*minSizeStr)
	if err != nil || cfg.MinSize == 0 {
		cfg.MinSize = 50 * 1024 * 1024
	}

	if *excludeList != "" {
		cfg.Excludes = strings.Split(*excludeList, ",")
		for i, ex := range cfg.Excludes {
			cfg.Excludes[i] = strings.TrimSpace(ex)
		}
	}

	return cfg
}

func runScanner(cat Category, cfg *Config) ScanResult {
	start := time.Now()
	var result ScanResult

	switch cat {
	case CatOverview:
		result = scanOverview(cfg)
	case CatAPT:
		result = scanAPT(cfg)
	case CatSnap:
		result = scanSnap(cfg)
	case CatFlatpak:
		result = scanFlatpak(cfg)
	case CatDocker:
		result = scanDocker(cfg)
	case CatCache:
		result = scanCache(cfg)
	case CatLogs:
		result = scanLogs(cfg)
	case CatLargeFile:
		result = scanLargeFiles(cfg)
	case CatTemp:
		result = scanTemp(cfg)
	case CatBrowser:
		result = scanBrowser(cfg)
	}

	result.Category = cat
	result.ScanTime = time.Since(start)
	return result
}

func printBanner(cfg *Config) {
	fmt.Println(colorize(BoldCyan, `
   ____            ____ _
  / ___| _   _ ___/ ___| | ___  __ _ _ __
  \___ \| | | / __| |   | |/ _ \/ _`+"`"+` | '_ \
   ___) | |_| \__ \ |___| |  __/ (_| | | | |
  |____/ \__, |___/\____|_|\___|\__,_|_| |_|
         |___/`))
	fmt.Printf("  %s v%s — Linux System Disk Cleanup Tool\n", colorize(Bold, "SysClean"), version)
	fmt.Println()

	// Privilege status
	if cfg.IsRoot {
		fmt.Printf("  %s Running as root — full cleanup available\n", colorize(BoldGreen, "[ROOT]"))
	} else if cfg.HasSudo {
		fmt.Printf("  %s Running as %s (passwordless sudo available)\n",
			colorize(BoldYellow, "[USER+SUDO]"), cfg.Username)
	} else {
		fmt.Printf("  %s Running as %s — some cleanups will be unavailable\n",
			colorize(BoldRed, "[USER]"), cfg.Username)
	}

	// Current disk state
	pctColor := usageColor(cfg.InitialPct)
	bar := printBar(float64(cfg.InitialUsed), float64(cfg.InitialUsed+cfg.InitialAvail))
	fmt.Printf("  %s %s  %s  %.1f%% used (%s free)\n",
		colorize(Bold, "Root FS:"),
		cfg.RootDevice,
		bar,
		cfg.InitialPct,
		colorize(pctColor, formatSize(cfg.InitialAvail)),
	)

	if cfg.DryRun {
		fmt.Printf("  %s\n", colorize(BoldYellow, "  DRY RUN MODE — no changes will be made"))
	}
}

func outputJSON(results []ScanResult, cfg *Config) {
	hostname, _ := os.Hostname()

	output := JSONOutput{
		Timestamp: time.Now().Format(time.RFC3339),
		Hostname:  hostname,
		IsRoot:    cfg.IsRoot,
		DryRun:    cfg.DryRun,
	}

	var totalSize int64
	for _, r := range results {
		if r.Category == CatOverview {
			continue
		}
		jr := JSONScanResult{
			Category:   string(r.Category),
			Name:       CategoryInfo[r.Category].Name,
			TotalSize:  r.TotalSize,
			TotalHuman: formatSize(r.TotalSize),
			Error:      r.Error,
			Items:      []JSONCleanItem{}, // ensure non-nil for JSON
		}
		for _, item := range r.Items {
			jr.Items = append(jr.Items, JSONCleanItem{
				Path:        item.Path,
				Description: item.Description,
				Size:        item.Size,
				SizeHuman:   formatSize(item.Size),
				NeedsSudo:   item.NeedsSudo,
				Risk:        item.Risk,
			})
		}
		output.Results = append(output.Results, jr)
		totalSize += r.TotalSize
	}
	output.TotalSize = totalSize
	output.TotalHuman = formatSize(totalSize)

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(output)
}

func categoryNames() []string {
	names := make([]string, len(AllCategories))
	for i, cat := range AllCategories {
		names[i] = string(cat)
	}
	return names
}
