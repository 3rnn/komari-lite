# Komari Lite v1.0.74

## Updater

- `update-komari.sh` passes the absolute `systemctl` path to the installed safe-upgrade controller, both in the read-only preflight and in the upgrade itself. Controllers compare the automatic recovery unit byte for byte, and units written with `/usr/bin/systemctl` were reported as stale, which blocked versioned upgrades before any service stop.
- The safe-upgrade controller fingerprint `d3d0a308…7cfed`, installed on existing root-run versioned deployments, is accepted (since v1.0.73).

## Public dashboard (Glass, from v1.0.72)

- Realtime throughput keeps a fixed height, and the throughput and Top throughput panels line up with no empty space under the ranking.
- The Reset column shows the date and countdown on one line, for example `Jan 7 in 29d`.
- Hairline borders, 8px corners, sans-serif tabular figures, small uppercase labels, fewer chart grid lines, and a dot-style Live indicator.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.74`. Agents on `1.0.62` through `1.0.73` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
