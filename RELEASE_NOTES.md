# Komari Lite v1.0.72

## Public dashboard (Glass)

- Realtime throughput keeps a fixed height instead of growing with the page width, and the throughput and Top throughput panels now line up with no empty space under the ranking.
- The Reset column shows the date and countdown on one line, for example `Jan 7 in 29d`.
- A quieter, sharper look: hairline borders, 8px corners, sans-serif tabular figures, small uppercase labels, fewer chart grid lines, and a dot-style Live indicator. Colors and the flat, shadow-free surfaces are unchanged.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.72`. Agents on `1.0.62` through `1.0.71` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
