# Komari Lite v1.0.66

## Public dashboard

- All text is English. A CI check now rejects Chinese text anywhere in the source.
- On phones the node list comes first, then the throughput panels.
- The per-node throughput list keeps a stable alphabetical order and no longer has its own scroll bar.
- Node list columns sort when you click a header (▲/▼). The choice survives a reload, and offline nodes stay at the bottom.
- Nodes without a traffic cap show "no cap" in place of an empty meter.
- The fleet value line now reads "Fleet value", "Remaining value" and the number of billed nodes.
- Country flags load again. The OS icons, whose files never existed, are removed.
- The node detail page opens on the 1-hour range, shows load before hardware, uses a 24-hour clock, and draws its charts in the dashboard's two colors.

## Admin

- Headings, the sidebar and table headers use normal case instead of ALL CAPS.
- Each server row has an Edit button and a "More actions" menu (install command, billing, traffic calibration, reset token, and delete last in red), in place of six icon buttons.
- Tags without an explicit color are gray instead of a rotating color.
- An Agent older than the panel release shows its version in amber.
- The dashboard latency card shows the number of targets above the alert threshold and the slowest node, in place of a fleet-wide average. Traffic cards say which period they cover.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.66`. Agents on `1.0.62` through `1.0.65` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
