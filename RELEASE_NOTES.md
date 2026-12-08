# Komari Lite v1.0.64

## Fixed

- An admin tab left open across an upgrade no longer breaks when it opens a page whose code changed in the new release. The tab reloads once and continues on the new version.

## Interface

- The error page uses the shared panel style in light and dark mode and offers Reload and Home.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.64`. Agents on `1.0.62` and `1.0.63` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
