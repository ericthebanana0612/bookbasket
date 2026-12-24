# Changelog

## 1.0.0 - Initial BookBasket release

### Connection reliability and security

- Automatic failover across resolved IPv4 and IPv6 endpoints.
- Recovery from TCP connection and TLS handshake failures.
- Detailed DNS, TCP and TLS connection diagnostics.
- Bounded connection and disconnection timeouts.
- Improved socket lifecycle and connection state management.
- Standard TLS certificate verification for custom servers.
- Explicit TLS 1.2 minimum with TLS 1.3 support.
- Visible warning for IRCHighway's unauthenticated TLS compatibility exception.
- Dedicated connection, failover and certificate regression tests.
- Linux race detection integrated into GitHub Actions.


### Application

- Standalone terminal-first application.
- BookBasket branding and dedicated executable.
- Persistent reading basket and provider filtering.
- Sequential permitted EPUB transfers.
- Download history and reading list export.
- Filename cleanup and local library inventory.
- Duplicate detection and integrity auditing.
- Library history snapshots.
- Automatic connection recovery.

### Settings

- First-time setup wizard.
- Automatically generated persistent nickname.
- Customisable nickname and download directory.
- Platform-specific configuration directories.
- Android shared storage detection.
- Session-specific command-line overrides.
- Non-destructive legacy configuration migration.

### Quality and distribution

- Automated settings and migration regression tests.
- Updated parser tests documenting existing behaviour.
- Full regression suite passed locally.
- Cross-compilation verified for seven platform targets.
- Expanded GitHub Actions test workflow.
- Release archive and checksum generation.

### Attribution

- Preserved original MIT licence and upstream credits.
- Independent BookBasket project identity.

### Known limitations

- Desktop runtime verification is pending.
- Duplicate prevention and failed transfer recovery require
  further independent runtime testing.
