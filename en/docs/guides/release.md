# Linux builds and GitHub releases

This guide covers building for Linux, publishing releases on GitHub, and replacing release assets. The build environment needs the Go version in [go.mod](https://github.com/Surigoma/SwitchBotExporter/blob/main/go.mod) and Task.

## Distribution formats

Build Linux binaries with the [Taskfile](https://github.com/Surigoma/SwitchBotExporter/blob/main/Taskfile.yml) and [shared build script](https://github.com/Surigoma/SwitchBotExporter/blob/main/scripts/build-linux.sh). Release builds disable CGO and check the CPU, ELF bit width, Go target settings, and shared-library dependencies. The runtime needs BlueZ, system D-Bus, and a working Bluetooth adapter.

| Target | Build command | Binary under `dist/` |
| --- | --- | --- |
| Linux x86-64 | `task build-linux ARCH=amd64` | `switchbot-exporter-linux-amd64` |
| Linux AArch64 (64-bit) | `task build-linux ARCH=arm64` | `switchbot-exporter-linux-arm64` |
| Linux ARMv7 (32-bit) | `task build-linux ARCH=arm ARM_VERSION=7` | `switchbot-exporter-linux-armv7` |
| Linux ARMv6 (such as Pi Zero W) | `task build-armv6` | `switchbot-exporter-linux-armv6` |

For other architectures, find the `linux/<arch>` target with `go tool dist list` and build with `task build-linux ARCH=<arch>`, for example `task build-linux ARCH=riscv64`. For 32-bit ARM, `ARM_VERSION` defaults to `7`. Runtime requirements depend on the distribution's BlueZ and D-Bus configuration.

## CI and dependency updates

- Pull requests and manual runs trigger the [CI workflow](https://github.com/Surigoma/SwitchBotExporter/blob/main/.github/workflows/ci.yml). It runs tests, the race detector, lint, mock BlueZ tests, and four Linux cross-builds. Successful builds are available in the `switchbot-exporter-linux` artifact.
- [Dependabot](https://github.com/Surigoma/SwitchBotExporter/blob/main/.github/dependabot.yml) checks Go modules and GitHub Actions weekly. Its pull requests must pass the usual CI checks.
- For pull requests targeting `main`, verify that `Test and build` passes on the latest revision. See the GitHub [protection rules](https://github.com/Surigoma/SwitchBotExporter/rules/28284595) for force pushes and branch deletion.

## Publish a release

1. After changes merge into `main`, [Release Please](https://github.com/Surigoma/SwitchBotExporter/blob/main/.github/workflows/release.yml) prepares the changelog and next version from Conventional Commits. For squash merges, use a title such as `feat:` or `fix:`.
2. If the release pull request shows **Approve workflows to run**, someone with write access must approve the run. Merge after the required CI passes. See [GitHub's workflow triggering rules](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow#triggering-a-workflow-from-a-workflow).
3. The **Release** workflow creates a tag and draft release. It checks out that tag, builds and verifies each target, and attaches a `.tar.gz` per architecture containing the binary and `LICENSE`, plus a shared `SHA256SUMS`.
4. Check the tag, changelog, four archives, and `SHA256SUMS`, then publish the draft on [Releases](https://github.com/Surigoma/SwitchBotExporter/releases). For the first release, see the [acceptance criteria](../SPEC/validation.md#initial-release-acceptance-criteria) and [GitHub's release management guide](https://docs.github.com/en/repositories/releasing-projects-on-github/managing-releases-in-a-repository).

The [Release Please configuration](https://github.com/Surigoma/SwitchBotExporter/blob/main/release-please-config.json) sets the initial version to `0.1.0`. Later versions use the [manifest](https://github.com/Surigoma/SwitchBotExporter/blob/main/.release-please-manifest.json) and merged Conventional Commits. Release Please uses the repository's standard `GITHUB_TOKEN`.

## Rebuild failed packages

If the tag and draft exist but asset attachment failed, run **Release** manually from `main` and set `release_tag` to the target tag. A tag such as `v0.1.0` rebuilds its contents, verifies them, then reattaches assets with the same names to the existing draft. Leaving the tag blank packages the selected commit into an Actions artifact.

## Publish the documentation site

The [Pages workflow](https://github.com/Surigoma/SwitchBotExporter/blob/main/.github/workflows/pages.yml) uses Jekyll and Just the Docs to build the [Japanese site](https://surigoma.github.io/SwitchBotExporter/) and the [English site](https://surigoma.github.io/SwitchBotExporter/en/). The two builds share the theme, stylesheet settings, and generated changelog.

- Pull requests that change Pages inputs build both languages. Pushes to `main` deploy the site, as does a manual run.
- Place English translations under `en/` at the same relative paths as their Japanese sources so the language links resolve. Set navigation names, parents, and order in `defaults` in `_config.yml` and `en/_config.yml`. Markdown files do not need front matter.
- For initial setup, set **Settings → Pages → Build and deployment → Source** to **GitHub Actions**.
