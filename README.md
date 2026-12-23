<p align="center"><img src="assets/banner.svg" alt="BookBasket — Discover. Collect. Organise." width="760"></p>

# BookBasket v1.0.0

Terminal-first ebook discovery and library management. Maintained by ericthebanana0612.

## Features

Persistent reading basket, provider filtering, sequential permitted EPUB transfers, filename cleanup, integrity audits, duplicate detection, download history and library snapshots.

## Installation

Download the archive matching your operating system and architecture from the repository Releases page once published. Extract it and verify the archive against SHA256SUMS.txt. On Linux/macOS use `sha256sum` or `shasum -a 256`; on Windows use `Get-FileHash -Algorithm SHA256` in PowerShell.

On Linux/macOS run `chmod +x bookbasket` then `./bookbasket --help`. On Windows run `.\bookbasket.exe --help` in PowerShell. On Android ARM64 with Termux, extract into your home directory (not shared storage), run `chmod +x bookbasket`, and use `termux-setup-storage` if you want shared storage access.

## Build from source

Requires Go 1.26.4 or newer.

```sh
go build -trimpath -o bookbasket ./cmd/bookbasket
./bookbasket --version
./bookbasket --help
```

On Windows use `go build -o bookbasket.exe ./cmd/bookbasket`. On Termux ARM64 use `CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -o bookbasket ./cmd/bookbasket`.

Run `./bookbasket --dir "$HOME/Downloads/BookBasket"` to open the interactive menu. Use `--dir` to select a different folder. Preferences, basket and history live under `~/.config/bookbasket`; back up this directory before upgrading. Raw IRC logging is optional and logs may contain private information.

## Platform status

Android ARM64: standalone launch and live public-domain ebook transfer tested on Termux. Windows, Linux and macOS (AMD64 and ARM64): cross-compilation succeeded on the preceding source revision; runtime testing pending. Duplicate prevention and failed transfer recovery still require independent testing. The publication revision hides an inherited compatibility flag from standard help; rebuild before release.

## Tests

```sh
go test ./cli -run TestTerminal -count=1
go test ./core -run 'TestCatalogueRegression|TestMalformedCatalogue|TestSpecialCases' -count=1
```

Two inherited parser tests have stale expectations and are retained for review; these targeted checks are not a full-suite pass.

## Credits

MIT licensed derivative of OpenBooks by Evan Buss and the Cullen B. MacDonald fork. See [LICENSE](LICENSE), [CREDITS.md](CREDITS.md) and [upstream README](README.upstream.md).

## Responsible use

BookBasket is intended for lawful ebook discovery and personal library management.
