# Komari Lite v1.0.63

## Removed

- OAuth login (generic OIDC, GitHub, QQ). Sign in with username, password, and optional 2FA. Stored `oidc_providers` rows and `users.sso_*` columns are kept but no longer read.
- AI monitoring (Hermes usage collector). The panel no longer exposes AI pages or RPC methods, and the release no longer ships `hermes_collector.py`. Existing `ai_*` tables are left untouched. Agents started with `--enable-hermes-ai` or `--hermes-ai-spool` still start; the flags are ignored.
- Metrics on MySQL or PostgreSQL. Metrics are stored only in the local SQLite database. A panel configured with an external metrics driver refuses to start with a clear error instead of silently switching storage.

## Interface

- The admin UI and the public Glass dashboard share one light and one dark palette, enforced by a test.
- The admin accent color is fixed; the color picker and its stored account preference are gone. Light, dark, and system appearance remain.
- The install wizard has four steps.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.63`. Releases are built and published by the `release` GitHub Actions workflow.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services. Agents on `1.0.62` keep working with this panel.
