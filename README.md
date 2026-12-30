# 7dtd-stats
An app that shows local stats about a running 7 Days to Die game.

It reads the newest log in `%APPDATA%\7DaysToDie\logs`, loads the current session, and then follows the log live without locking it. It's a single self-contained `.exe` with no install.

## Download

Get `7dtd-stats.exe` from the [latest release](https://github.com/LukeMurphey/7dtd-stats/releases/latest). No install is needed.

## Run

```
7dtd-stats.exe              # live view; Ctrl-C to quit
7dtd-stats.exe --summary    # print one 120x30 snapshot and exit
7dtd-stats.exe --dir PATH   # use a different log folder
```

The terminal must be at least 80x24.

## Build

Requires Go 1.27 or later.

```
go test ./...
go build -trimpath -ldflags "-s -w" -o 7dtd-stats.exe .
```

## Releasing

Push a version tag and GitHub Actions builds the exe and publishes a release:

```r
git tag v1.0.0
git push origin v1.0.0
```r
