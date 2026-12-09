# Komari Lite v1.0.71

## Admin

- Server list columns share the width in proportion: Name and Network no longer leave a large empty gap, and Billing gets the remaining room so tags show in full more often.
- Every row action is now a visible icon button: Edit, Install command, Billing, Traffic calibration, Reset token, and Delete (red, set slightly apart). The More menu is gone. Hover a button for its name.
- The "+N" extra-address button no longer stretches across the Network column.
- On phones the six actions sit in one row at the bottom right of each card.

## Release

Panel, embedded UI, and Agent artifacts are version `1.0.71`. Agents on `1.0.62` through `1.0.70` keep working with this panel.

The release contains Linux panel binaries, platform Agent binaries, installers, `Glass.zip`, safe-controller assets, `update-komari.sh`, manifests, and `SHA256SUMS.txt`. Verify hashes before use. Upgrades preserve databases, credentials, configuration, historical monitoring, and rollback snapshots. Publishing release files alone does not upgrade installed services.
