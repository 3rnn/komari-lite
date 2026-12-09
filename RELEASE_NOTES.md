# Komari Lite v1.0.67

## Admin

- The admin always formats dates, relative times and numbers in English. Accounts that once chose Simplified Chinese no longer see relative times such as "22 days ago" in Chinese; their stored preference now resolves to English.

Everything from v1.0.66 is included: sortable Glass node list, stable throughput list, working flags, 24-hour detail charts, the admin row "More actions" menu, neutral tags, amber outdated Agents, and the threshold-based latency card.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.67`. Agents on `1.0.62` through `1.0.66` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
