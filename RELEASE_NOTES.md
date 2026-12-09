# Komari Lite v1.0.65

## Interface

- The public node cards use the same colors as the node list: blue for healthy meters, latency, and packet loss, amber only for latency above 200 ms, high loss, or high usage. The green, olive, and brown accents inherited from the upstream theme are gone in light and dark mode.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.65`. Agents on `1.0.62` through `1.0.64` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
