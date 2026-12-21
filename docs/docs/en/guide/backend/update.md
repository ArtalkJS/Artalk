# Upgrades

## Release Notes

Before upgrading, read the release notes and changelog for configuration changes:

- [v2.10.0 Release Notes and Migration Guide](../releases/v2.10.0.md)
- [Full CHANGELOG.md](https://github.com/ArtalkJS/Artalk/blob/master/CHANGELOG.md)

## Upgrade with the CLI

Stop the Artalk server before running the upgrade command.

Run `./artalk upgrade` to download and install the latest release from GitHub Releases.

::: tip
Run `./artalk upgrade -f` to force an upgrade.
:::

## Upgrade with Docker

Follow [Docker Upgrade](./docker.md#upgrade).

## Manual Upgrade

1. Download the latest archive from [GitHub Releases](https://github.com/ArtalkJS/Artalk/releases).
2. Extract the archive and replace the existing `artalk` binary.
3. Restart the Artalk server.
