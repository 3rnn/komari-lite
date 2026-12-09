# Komari Lite v1.0.73

## Updater

- `update-komari.sh` now accepts the safe-upgrade controller fingerprint `d3d0a308…7cfed` installed on existing root-run, versioned deployments, so those hosts can upgrade without overriding the controller allowlist. The controller's full read-only preflight, snapshots, health check and rollback still run unchanged.

## Public dashboard (Glass, from v1.0.72)

- Realtime throughput keeps a fixed height, and the throughput and Top throughput panels line up with no empty space under the ranking.
- The Reset column shows the date and countdown on one line, for example `Jan 7 in 29d`.
- Hairline borders, 8px corners, sans-serif tabular figures, small uppercase labels, fewer chart grid lines, and a dot-style Live indicator.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.73`. Agents on `1.0.62` through `1.0.72` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
