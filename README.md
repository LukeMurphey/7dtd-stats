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

Releases are built and published by the GitHub Actions workflow in `.github/workflows/release.yml`.

### What runs automatically

| Event | What happens |
|---|---|
| Push to `main` or a pull request | Runs the tests on Windows and builds `7dtd-stats.exe`. The exe is attached to the workflow run as an artifact for testing; no release is made. |
| Push a tag starting with `v` (for example `v1.2.0`) | Does the same build, then creates a GitHub release named after the tag with `7dtd-stats.exe` attached and release notes generated from the commits since the previous release. |

No secrets are needed; the workflow uses the repository's built-in `GITHUB_TOKEN`.

### Publishing a new release

1. Make sure `main` builds and the tests pass locally (`go test ./...`), and that the latest Actions run on `main` is green.
2. Pick the next version using [semantic versioning](https://semver.org/): bump the patch for fixes (`v1.0.1`), the minor for new features (`v1.1.0`), and the major for breaking changes (`v2.0.0`).
3. Tag the commit on `main` and push the tag:

   ```
   git checkout main
   git pull
   git tag v1.1.0
   git push origin v1.1.0
   ```

4. Watch the run on the [Actions page](https://github.com/LukeMurphey/7dtd-stats/actions). When it finishes, the release appears on the [Releases page](https://github.com/LukeMurphey/7dtd-stats/releases).

### Fixing a failed or bad release

If the build fails, or you need to rebuild the same version, delete the release and the tag, then tag again:

```
git push --delete origin v1.1.0
git tag -d v1.1.0
```

Also delete the release on the Releases page if it was created. Then fix the problem on `main` and repeat the steps above. If people may already have downloaded the release, publish a new version instead of reusing the tag.