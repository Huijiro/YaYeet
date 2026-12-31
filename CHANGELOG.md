# Changelog

Notable changes to YaYeet are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.8.1] - 2026-12-31

### Fixed

- Launch failures are now shown in a dialog instead of only being written to the log.
- When the configured Wine/Proton runner is no longer installed, YaYeet asks for another one instead of silently keeping it.

## [1.8.0] - 2026-11-11

### Added

- Back up the Wine prefix `SaveGames` folder to `save-backups` in the installation path before switching game versions.

### Changed

- The home screen now defaults to the installed game version, falling back to the latest stable release.
- Build the AppImage on Ubuntu 22.04 so it runs on distributions with older glibc.

### Fixed

- Opening Configuration during an install no longer loses install progress or allows a second install into a half-written folder.

## [1.7.2] - 2026-10-30

### Fixed

- Make Proton launches honor a custom Wine prefix path instead of always using the parent directory's `pfx` folder.

## [1.7.1] - 2026-10-30

### Fixed

- Sort game versions numerically so `0.10` appears above `0.9`.

## [1.7.0] - 2026-10-30

### Added

- An Experimental setting to install a local full-game `.7z` archive and label it with a version name.

## [1.6.0] - 2026-10-24

### Added

- A startup prompt to install the latest ProtonGE when no Wine or Proton runners are found.
- In-app download and install of GE-Proton into Steam's `compatibilitytools.d`, creating the folders if needed.

### Removed

- The placeholder text from the custom launch arguments field.

## [1.5.0] - 2026-10-07

### Added

- A custom launch arguments setting.

### Removed

- The plushie promotion button from the home screen.

## [1.4.1] - 2026-09-05

### Changed

- Disable the Play button and show `Launching the game` until the game process exits or launch fails.

## [1.4.0] - 2026-09-05

### Added

- Background checks for stable YaYeet releases, with confirmation before installing AppImage updates.
- SHA-256 verification for downloaded AppImage updates.
- A disabled-by-default option to hide the launcher while the game is running.

### Changed

- Publish SHA-256 checksum files alongside GitHub release artifacts.

## [1.3.2] - 2026-09-05

### Added

- Debian package builds to tagged GitHub releases.
- Arch User Repository packaging metadata.

## [1.3.1] - 2026-09-02

### Added

- In-launcher patch notes for supported game versions, with fallback to the nearest earlier notes when an exact match is unavailable.
- Links to the game's Discord, Patreon, and Boosty pages.

## [1.3.0] - 2026-09-01

### Added

- Website-inspired Share Tech Mono typography and starfield background.
- Buttons for opening the game and custom-content folders with the desktop file manager.

### Changed

- Restyle buttons, inputs, dropdowns, checkboxes, menus, and scrollbars around the website's square green-accented design.
- Increase the launcher heading and primary action text sizes.
- Show the thin installation progress bar only while an installation is running.

## [1.2.0] - 2026-09-01

### Changed

- Hash installed game archives with the native Go xxHash implementation instead of the external `xxhsum` command.
- Expand the README with installation, configuration, development, and version-filter documentation.

## [1.1.0] - 2026-09-01

### Added

- Configuration filters for unstable, test, and revision releases.
- Tests for revision filtering and display formatting.

### Changed

- Show the home screen immediately while version information loads in the background.
- Keep the Play button disabled until version loading and installed-version detection finish.
- Run configuration saving, installation detection, and game startup without blocking the UI.
- Reorganize the home screen around a 1280 by 720 default size.
- Select the latest stable release by default and list newer versions first.
- Mark stable, unstable, and test releases independently from their latest status.
- Display manifest revisions such as `0.9.0_0015_1` as `0.9.0-15.1`.
- Hide older revisions and their revision numbers unless `Show revisions` is enabled.

## [1.0.0] - 2026-09-01

### Added

- Initial Linux launcher for installing and running Voices of the Void through Wine or Proton.

[1.8.1]: https://github.com/Huijiro/YaYeet/compare/v1.8.0...v1.8.1
[1.8.0]: https://github.com/Huijiro/YaYeet/compare/v1.7.2...v1.8.0
[1.7.2]: https://github.com/Huijiro/YaYeet/compare/v1.7.1...v1.7.2
[1.7.1]: https://github.com/Huijiro/YaYeet/compare/v1.7.0...v1.7.1
[1.7.0]: https://github.com/Huijiro/YaYeet/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/Huijiro/YaYeet/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/Huijiro/YaYeet/compare/v1.4.1...v1.5.0
[1.4.1]: https://github.com/Huijiro/YaYeet/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/Huijiro/YaYeet/compare/v1.3.2...v1.4.0
[1.3.2]: https://github.com/Huijiro/YaYeet/compare/v1.3.1...v1.3.2
[1.3.1]: https://github.com/Huijiro/YaYeet/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/Huijiro/YaYeet/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/Huijiro/YaYeet/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/Huijiro/YaYeet/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/Huijiro/YaYeet/releases/tag/v1.0.0
