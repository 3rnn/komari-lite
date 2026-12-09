# Komari Lite v1.0.70

## Admin

- The server list is redesigned so every row has the same two-line height and the whole fleet fits on one screen.
  - Server: flag, name and group on the first line; online state and remark on the second. The separate Group and Remark columns are gone.
  - Network: IPv4 on the first line, IPv6 below in a smaller muted size. Copy buttons appear when you hover a row; extra addresses are a compact "+N" button.
  - Agent: left-aligned like the other columns.
  - Billing: price and cycle on the first line; days left and tags on the second, truncated instead of wrapping.
  - Edit and More actions sit at the right edge without a column heading.
- On phones each server is a card with compact address rows and the actions at the bottom right, without an "Action" label.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.70`. Agents on `1.0.62` through `1.0.69` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
