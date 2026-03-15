# GitHub Activity — Design Document

**Date:** 2026-03-15
**Status:** Approved

## Overview

A Golang CLI tool that writes custom messages on GitHub's contribution graph by generating strategically backdated commits. The contribution graph is a 53x7 heatmap (weeks x days), and by placing commits on specific dates, the tool renders text as pixel art visible on a user's GitHub profile.

## Goals

- Render user-provided messages as pixel art on the GitHub contribution graph
- Provide both a direct CLI mode and an interactive TUI mode
- Auto-calibrate commit intensity based on a user's existing GitHub activity
- Support message updates, removal, and multi-year spanning
- Deliver polished, production-quality code with comprehensive edge case handling

## Architecture

**Approach:** Single self-contained Go binary that shells out to `git` for commit operations. No go-git dependency — `git` is universally available on target machines.

## CLI Interface

### Commands

```
github-activity [flags] <message>     # Generate commits (default command)
github-activity preview <message>     # Preview only, no commits
github-activity profile <username>    # Fetch & display user's current grid
github-activity update <message>      # Update existing message (force-push)
github-activity clear                 # Remove all generated commits
```

### Interactive TUI Mode

Launched with `github-activity` (no args) or `--interactive`. Guides user through:

1. Message input (text field)
2. Year selection
3. Live ASCII preview as you type
4. Configuration (overflow, output path, author info)
5. Confirmation before generating

Uses Bubble Tea + Lip Gloss for the TUI.

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--year` | current year | Target year for the contribution graph |
| `--output` | `./github-activity-repo` | Path for the generated git repo |
| `--push` | `false` | Auto-push to GitHub |
| `--force` | `false` | Allow force-push (for update/clear) |
| `--remote` | — | GitHub remote URL (required with `--push`) |
| `--overflow` | `truncate` | `truncate`, `error`, or `multi-year` |
| `--preview` | `true` | Show ASCII preview before generating |
| `--email` | git config | Commit author email |
| `--name` | git config | Commit author name |
| `--username` | — | GitHub username for auto-calibration |
| `--align` | `left` | `left`, `center`, or `right` |
| `--padding` | `1` | Column spacing between characters |
| `--start-week` | auto | Manual start week column |
| `--contrast` | `high` | `high`, `medium`, `low` — controls commits per active day |
| `--commits-per-day` | auto | Manual override for commit count per active day |

## Font Rendering & Grid Mapping

### Grid Model

- GitHub contribution graph: 53 columns (weeks) x 7 rows (Sun-Sat)
- Week 1 starts on the first Sunday of the year (or Jan 1 if Sunday)
- Each character: 5 columns wide x 7 rows tall (5x7 pixel font)
- 1 column spacing between characters = 6 columns per character
- Maximum ~8 characters per year (53 / 6)

### Font Data

- Each character stored as `[7][5]bool` (7 rows, 5 columns)
- Supported: uppercase A-Z, digits 0-9, space, `-`, `!`, `.`
- Lowercase input auto-uppercased

### Rendering Pipeline

```
"HELLO" -> per-char bitmap lookup -> [7][30] bool grid -> align/pad in [7][53] grid -> date mapping
```

### Date Mapping

- Column index -> week number from year start
- Row index -> day of week (0=Sun, 6=Sat)
- `date = yearStart + (col * 7 + row) days`

## Auto-Calibration

When `--username` is provided:

1. Fetch contribution graph from `https://github.com/users/<username>/contributions`
2. Parse the SVG to extract per-day contribution counts for the target year
3. Determine max existing contribution count
4. Set commits-per-day to `max_existing + N` to guarantee darkest shade on message pixels
5. Detect conflicts where existing activity overlaps with message pixels — warn user
6. Suggest optimal placement to avoid busy weeks

Fallback: if profile is private or fetch fails, use `--commits-per-day` flag or default to a reasonable number.

## Commit Generation

### Strategy

1. Create/init git repo at output path
2. Configure author name/email
3. For each active cell in the grid:
   - Calculate target date
   - Append a line to `activity.txt`
   - Commit with backdated timestamps via `GIT_AUTHOR_DATE` and `GIT_COMMITTER_DATE`
   - For N commits per day, space timestamps by minutes
4. Optionally add remote and push

### State Tracking

A `.github-activity.json` file in the repo root stores:

```json
{
  "message": "HELLO",
  "year": 2025,
  "commits_per_day": 15,
  "align": "center",
  "created_at": "2026-03-15T12:00:00Z",
  "version": "1.0.0"
}
```

This enables `update` and `clear` commands to know what was previously generated.

### Push Logic

- `--push`: `git remote add origin <url> && git push -u origin main`
- `--force` required for update/clear operations (force-push)
- Remote repo must already exist (or use `gh repo create` if available)

## Message Management

- **Update:** Regenerates the entire repo with new message, force-pushes to replace
- **Clear:** Force-pushes an empty repo or deletes all commits
- Both require `--force` flag for safety; TUI mode double-confirms

## Edge Cases

| Edge Case | Handling |
|-----------|----------|
| Year starts mid-week | Offset grid columns correctly; first column may be partial |
| Leap year (Feb 29) | Date mapping accounts for 366 days |
| Message too long for year | Configurable: truncate (warn), error, or span multi-year |
| User has no git config | Require `--name` and `--email`; error with clear message |
| Output dir exists (not ours) | Detect missing `.github-activity.json`, refuse to overwrite |
| Output dir exists (is ours) | Allow update/regenerate |
| GitHub profile is private | Warn; fall back to manual `--commits-per-day` |
| Rate limiting on scrape | Graceful retry with backoff, then fall back |
| Empty message | Error with helpful message |
| Unsupported characters | Skip with warning, render supported chars only |
| Force push to remote | Require explicit `--force`, double-confirm in TUI |
| No internet | Degrade gracefully, skip auto-calibration |

## Project Structure

```
github-activity/
├── main.go
├── go.mod / go.sum
├── cmd/
│   ├── root.go
│   ├── generate.go
│   ├── preview.go
│   ├── profile.go
│   ├── update.go
│   └── clear.go
├── internal/
│   ├── font/
│   │   ├── font.go
│   │   └── font_test.go
│   ├── grid/
│   │   ├── grid.go
│   │   ├── calendar.go
│   │   └── grid_test.go
│   ├── git/
│   │   ├── git.go
│   │   ├── state.go
│   │   └── git_test.go
│   ├── github/
│   │   ├── contributions.go
│   │   ├── calibrate.go
│   │   └── contributions_test.go
│   ├── preview/
│   │   ├── ascii.go
│   │   └── ascii_test.go
│   └── tui/
│       ├── app.go
│       └── app_test.go
├── docs/
│   └── plans/
└── README.md
```

## Dependencies

- `github.com/spf13/cobra` — CLI framework
- `github.com/charmbracelet/bubbletea` — TUI framework
- `github.com/charmbracelet/lipgloss` — TUI styling

## Quality Standards

- All exported functions documented with Go doc comments
- Table-driven tests for font rendering and date mapping
- Error wrapping with `fmt.Errorf("...: %w", err)` for debuggable error chains
- No panics — all errors returned and handled
- Linting via `golangci-lint` with strict config
- CI-ready Makefile with `build`, `test`, `lint` targets
