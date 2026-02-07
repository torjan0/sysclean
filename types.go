package main

import "time"

// Category identifies a scan category
type Category string

const (
	CatOverview  Category = "overview"
	CatAPT       Category = "apt"
	CatSnap      Category = "snap"
	CatFlatpak   Category = "flatpak"
	CatDocker    Category = "docker"
	CatCache     Category = "cache"
	CatLogs      Category = "logs"
	CatLargeFile Category = "largefile"
	CatTemp      Category = "temp"
	CatBrowser   Category = "browser"
)

// AllCategories in scan order
var AllCategories = []Category{
	CatOverview, CatAPT, CatSnap, CatFlatpak, CatDocker,
	CatCache, CatLogs, CatLargeFile, CatTemp, CatBrowser,
}

// CatInfo provides display metadata for a category
type CatInfo struct {
	Name        string
	Description string
	NeedsSudo   bool
}

// CategoryInfo maps categories to their display info
var CategoryInfo = map[Category]CatInfo{
	CatOverview:  {"System Overview", "Filesystem usage and mount points", false},
	CatAPT:       {"APT Packages", "APT cache, orphaned packages, residual configs, old kernels", true},
	CatSnap:      {"Snap Packages", "Old revisions and per-app snap caches", true},
	CatFlatpak:   {"Flatpak", "Unused runtimes and app data", true},
	CatDocker:    {"Docker", "Unused images, stopped containers, build cache", false},
	CatCache:     {"User Caches", "~/.cache, IDE caches, language tool caches", false},
	CatLogs:      {"Log Files", "System journal, /var/log, application logs", true},
	CatLargeFile: {"Large Files", "Files exceeding size threshold in home directory", false},
	CatTemp:      {"Temporary Files", "/tmp and /var/tmp cleanup", true},
	CatBrowser:   {"Browser Caches", "Snap-based browser and app caches", false},
}

// CleanItem represents a single thing that can be cleaned
type CleanItem struct {
	Path        string
	Description string
	Size        int64
	Command     string
	Args        []string
	IsDir       bool
	NeedsSudo   bool
	Risk        string // "safe", "moderate", "caution"
}

// ScanResult holds the output of scanning one category
type ScanResult struct {
	Category  Category
	Items     []CleanItem
	TotalSize int64
	ScanTime  time.Duration
	Error     string
	InfoLines []string
}

// Config holds all runtime configuration
type Config struct {
	ScanOnly  bool
	DryRun    bool
	JSON      bool
	Verbose   bool
	NoColor   bool
	BackupDir string
	MinSize   int64
	Excludes  []string
	Category  string
	HomeDir   string
	IsRoot    bool
	HasSudo   bool
	Username  string

	// recorded before cleanup for before/after comparison
	InitialUsed  int64
	InitialAvail int64
	InitialPct   float64
	RootDevice   string
}

// JSON output structures
type JSONOutput struct {
	Timestamp  string           `json:"timestamp"`
	Hostname   string           `json:"hostname"`
	IsRoot     bool             `json:"is_root"`
	DryRun     bool             `json:"dry_run"`
	Results    []JSONScanResult `json:"results"`
	TotalSize  int64            `json:"total_reclaimable_bytes"`
	TotalHuman string           `json:"total_reclaimable_human"`
}

type JSONScanResult struct {
	Category   string          `json:"category"`
	Name       string          `json:"name"`
	TotalSize  int64           `json:"total_bytes"`
	TotalHuman string          `json:"total_human"`
	Items      []JSONCleanItem `json:"items"`
	Error      string          `json:"error,omitempty"`
}

type JSONCleanItem struct {
	Path        string `json:"path"`
	Description string `json:"description"`
	Size        int64  `json:"size_bytes"`
	SizeHuman   string `json:"size_human"`
	NeedsSudo   bool   `json:"needs_sudo"`
	Risk        string `json:"risk"`
}
