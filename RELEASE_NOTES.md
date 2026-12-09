# Komari Lite v1.0.69

## Public dashboard

- "Top throughput" is back: the five fastest nodes, fastest first, re-ranked with each live sample and no scroll bar.
- The node list has a Reset column after Traffic. It shows the next traffic reset date (Shanghai time, from each node's reset day) and how many days remain, for example "Jan 7 · in 29d". Clicking the header sorts by the soonest reset. Nodes without a reset day show "—". The column is hidden on phones.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.69`. Agents on `1.0.62` through `1.0.68` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
