<p align="center">
  <img src="https://raw.githubusercontent.com/ericthebanana0612/bookbasket/main/assets/banner.svg" alt="BookBasket" width="760">
</p>

<h1 align="center">BookBasket</h1>

<p align="center">
  Discover. Collect. Organise.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/version-1.0.0-blue" alt="Version">
  <img src="https://img.shields.io/badge/license-MIT-green" alt="MIT">
  <img src="https://img.shields.io/badge/platform-cross--platform-blue" alt="Cross-platform">
  <img src="https://github.com/ericthebanana0612/bookbasket/actions/workflows/ci.yml/badge.svg" alt="Build status">
</p>

BookBasket is a lightweight, terminal-first ebook discovery and personal library management application.

Built with Go, BookBasket combines an interactive catalogue browser, persistent reading basket and local library management tools in a standalone executable.

## Features

- Interactive ebook catalogue search
- EPUB-only filtering
- Configurable catalogue providers
- Persistent reading basket
- Sequential permitted ebook transfers
- Download history
- Automatic filename cleanup
- Local ebook inventory
- Duplicate detection and integrity auditing
- Library history snapshots
- Reading list export
- Automatic connection recovery
- First-time setup wizard
- Persistent, customisable nickname
- Configurable download directory
- Platform-specific configuration storage
- Non-destructive legacy configuration migration

## Terminal interface

```text
================================
       BOOKBASKET v1.0.0
   Discover. Collect. Organise.
================================

[1]  Search books
[2]  View last search
[3]  Toggle EPUB filter
[4]  Manage providers
[5]  BookBasket
[6]  Settings
[7]  Diagnostics
[8]  Local ebook inventory
[9]  Audit ebook integrity and duplicates
[10] Preview and clean local filenames
[11] Save library history snapshot
[0]  Exit
```

## Supported platforms

| Platform | Architecture | Status |
|----------|--------------|--------|
| Windows | AMD64, ARM64 | Build verified |
| macOS | Intel, Apple Silicon | Build verified |
| Linux | AMD64, ARM64 | Build verified |
| Android / Termux | ARM64 | Runtime tested |

Automated tests pass on Windows, macOS and Linux. Interactive desktop runtime verification is pending. Android has been tested on a physical device.

## Installation

Download the appropriate archive from the
[Releases page](https://github.com/ericthebanana0612/bookbasket/releases).

Extract the archive before launching BookBasket.

### Windows

Open the extracted folder in File Explorer. Right-click an empty area and select Open in Terminal, or type powershell into the address bar. Then run:

```powershell
.\bookbasket.exe
```

### macOS and Linux

```sh
chmod +x bookbasket
./bookbasket
```

### Android (Termux)

Extract the Android ARM64 archive into your Termux home directory.

```sh
termux-setup-storage
chmod +x bookbasket
./bookbasket
```

Android shared storage may require permission.

The precompiled Android release uses the native Android network resolver. Go, the Android NDK and root access are not required to run it.

## First-time setup

On your first interactive terminal launch, BookBasket offers a setup wizard.

You can:

- Accept an automatically generated nickname
- Choose your own nickname
- Accept the recommended download directory
- Select a custom download directory

Your settings are saved automatically.

To change them later, select Settings from the main menu.
Nickname and download directory changes take effect on the next launch.

## Configuration

BookBasket stores its preferences, basket and history in the operating system's configuration directory.

| Platform | Configuration directory |
|----------|-------------------------|
| Windows | %APPDATA%\bookbasket |
| macOS | ~/Library/Application Support/bookbasket |
| Linux | ~/.config/bookbasket |
| Android | ~/.config/bookbasket |

Linux and Android also respect XDG_CONFIG_HOME.

The default download location is Downloads/BookBasket in your home directory.

On Termux, BookBasket prefers the shared Downloads/BookBasket directory when accessible.

Existing legacy configuration files are copied when applicable without overwriting destination files.

## Command-line options

```sh
bookbasket --help
bookbasket --version
bookbasket --name MyNickname
bookbasket --dir "/path/to/books"
```

Command-line nickname and directory overrides apply only to the current session.

## Build from source

Requires Go 1.26.4 or newer.

```sh
git clone https://github.com/ericthebanana0612/bookbasket.git
cd bookbasket
go build -trimpath -o bookbasket ./cmd/bookbasket
```

On Windows:

```powershell
go build -trimpath -o bookbasket.exe ./cmd/bookbasket
```

### Building on Android

When building directly in Termux, use its packaged Go toolchain. Official Android release binaries are built using the Android NDK and native DNS resolution.

## Verification

Download SHA256SUMS.txt alongside your chosen release archive.

Linux:

```sh
sha256sum your-archive.tar.gz
```

macOS:

```sh
shasum -a 256 your-archive.tar.gz
```

Windows PowerShell:

```powershell
Get-FileHash -Algorithm SHA256 .\archive.zip
```

Compare the resulting hash with the corresponding checksum.

## Testing

```sh
go test -count=1 ./...
go vet ./...
go mod verify
```

BookBasket includes tests for catalogue parsing, connection recovery, persistent settings, first-time setup and configuration migration.

## Troubleshooting

| Problem | Suggested action |
|---------|------------------|
| Connection failed or EOF | Check your internet connection and try again later |
| Connection timeout | Check whether your network permits IRC connections |
| Permission denied on Android | Run `termux-setup-storage` and check storage permissions |
| Executable will not launch | Check that you downloaded the correct platform and architecture |
| Settings changes not applied | Restart BookBasket |

## Privacy

Configuration and library information are stored locally.

IRC nicknames, search requests and connection information are transmitted to external IRC services during use. Those services operate independently of BookBasket.

Optional raw IRC logs may contain private information.
Review logs before sharing them publicly.

## Responsible use

BookBasket is intended for lawful ebook discovery and personal library management.

## Credits

BookBasket is maintained by ericthebanana0612.

Derived from OpenBooks by Evan Buss, with inherited improvements from Cullen B. MacDonald and other upstream contributors.

BookBasket is an independent derivative project, not an official OpenBooks release.

See [CREDITS.md](CREDITS.md) and [upstream README](https://github.com/ericthebanana0612/bookbasket/blob/main/README.upstream.md).

## Licence

Released under the [MIT License](LICENSE).

## Connection security

BookBasket supports TLS 1.2 and TLS 1.3.

- Custom IRC servers require standard TLS certificate verification.
- The default IRCHighway hostname has a compatibility exception for self-signed certificates.
- IRCHighway connections are encrypted but the server identity is not verified. This leaves them vulnerable to impersonation and man-in-the-middle attacks.
- BookBasket displays a warning when this compatibility exception is used.
- Failed TLS connections never automatically fall back to plaintext.
- Connection failover uses dynamically resolved DNS endpoints rather than hardcoded server addresses.
- Plaintext connections require an explicit `--tls=false` option.
