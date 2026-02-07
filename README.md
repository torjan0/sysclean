# SysClean

Interactive Linux disk cleanup tool for Debian/Ubuntu. Single static binary, zero dependencies.

Scans 10 categories of space hogs, shows exactly what's clogging your system, and lets you pick what to clean.

## Install

```bash
git clone https://github.com/torjan0/sysclean.git
cd sysclean
CGO_ENABLED=0 go build -ldflags="-s -w" -o sysclean .
```

Produces a ~2.2MB static binary. Copy it anywhere and run it.

## Usage

```bash
./sysclean                          # Interactive scan + cleanup
./sysclean --scan-only              # Report only
./sysclean --dry-run                # Preview what would be cleaned
./sysclean --category cache         # Scan one category
./sysclean --json --scan-only       # JSON output for scripting
sudo ./sysclean                     # Full access (APT, kernels, logs)
./sysclean --backup-dir /mnt/bak    # Move large files instead of deleting
```

## What It Scans

| Category | What It Finds |
|----------|---------------|
| **APT Packages** | Package cache, orphans, residual configs, old kernels |
| **Snap Packages** | Old revisions, per-app caches (Spotify, browsers, etc.) |
| **Flatpak** | Unused runtimes |
| **Docker** | Unused images, stopped containers, build cache |
| **User Caches** | `~/.cache/*`, VSCode, Go, npm, Cargo/Rust |
| **Log Files** | Systemd journal, rotated logs, app logs |
| **Large Files** | Files over size threshold in home directory |
| **Temp Files** | Old `/tmp` and `/var/tmp` files |
| **Browser Caches** | Snap browser/app caches |

## Flags

| Flag | Description |
|------|-------------|
| `--scan-only` | Report only, no cleanup |
| `--dry-run` | Show what would be cleaned |
| `--json` | JSON output |
| `--verbose` | Detailed output |
| `--no-color` | Disable colors |
| `--backup-dir` | Move large files here instead of deleting |
| `--min-size` | Large file threshold (default `50M`) |
| `--exclude` | Comma-separated paths to exclude |
| `--category` | Scan single category |

## Privileges

- **`sudo ./sysclean`** -- Full access, all categories
- **`./sysclean`** -- User-space only; sudo items shown but marked unavailable

## Requirements

- Go 1.22+ (build only)
- Debian or Ubuntu
- No runtime dependencies

## License

MIT
