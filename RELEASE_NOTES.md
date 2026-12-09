# Komari Lite v1.0.68

## Admin

- The server list uses color only where something needs attention. Billing reads as plain text ("$6 / Monthly · 29 days left"); the expiry turns amber within 15 days and red within 7. Tags are gray outlines.
- The Agent column shows the version in gray. An Agent older than the panel gets a small amber dot. A successfully applied config shows nothing; saved, sent and failed configs show a short status with a colored dot.
- Tag help no longer describes per-tag colors.

## Public dashboard

- The realtime throughput chart fills its panel, matching the height of the per-node list.
- CPU, memory, disk and traffic bars sit under their values and start at the same position in every row.
- Node names use the interface font; the decorative cut corners on panels and cards are gone.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.68`. Agents on `1.0.62` through `1.0.67` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
