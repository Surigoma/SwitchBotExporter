# SwitchBot BLE Prometheus Exporter

This Linux exporter receives SwitchBot BLE advertisements through BlueZ and exposes them on Prometheus's `/metrics` endpoint. It requires a Bluetooth adapter, BlueZ, and system D-Bus. It receives advertisements directly without the SwitchBot Cloud API or a Hub.

Read this guide on the [English documentation site](https://surigoma.github.io/SwitchBotExporter/en/).

## Getting started

### 1. Get the binary

Run `uname -m` to check your platform, then download the matching archive and `SHA256SUMS` from [GitHub Releases](https://github.com/Surigoma/SwitchBotExporter/releases).

| Platform | Filename suffix |
| --- | --- |
| `x86_64` | `linux-amd64.tar.gz` |
| `aarch64` (64-bit Linux) | `linux-arm64.tar.gz` |
| `armv7l` (32-bit Linux) | `linux-armv7.tar.gz` |
| `armv6l` (such as Raspberry Pi Zero W) | `linux-armv6.tar.gz` |

This example is for the Raspberry Pi Zero W. Use the corresponding filename for other platforms.

```sh
sha256sum --ignore-missing -c SHA256SUMS
tar -xzf switchbot-exporter-linux-armv6.tar.gz
./switchbot-exporter-linux-armv6 version
```

If there is no published release, build from source. You need Go 1.26.0 or later as specified by `go.mod`, and [Task](https://taskfile.dev/docs/installation).

```sh
task build-linux ARCH=amd64
task build-linux ARCH=arm64
task build-linux ARCH=arm ARM_VERSION=7
task build-armv6
```

Copy `dist/switchbot-exporter-linux-<target>` to the target device. If you build and run on the same Linux host, use `task build` to produce `dist/switchbot-exporter`. See [Distribution formats](docs/guides/release.md#distribution-formats) for other architectures.

### 2. Discover devices

Run a one-shot scan on the Linux host. The default adapter is `hci0` and the scan lasts 10 seconds. The keys in the resulting JSON are device MAC addresses. If the result is `{}`, see [Diagnose advertisements](docs/guides/operations.md#diagnose-advertisements).

```sh
./switchbot-exporter-linux-armv6 scan
```

Add the devices you want to expose to `nametable.json`. Replace the example MAC with the device's address and set its value to the name you want in the Prometheus `name` label.

```json
{
  "00:11:22:33:44:55": "example-meter"
}
```

### 3. Verify metrics

To verify the exporter on the Linux host, start by listening on loopback. If an existing service uses port 8000, use a different port for comparison.

```sh
./switchbot-exporter-linux-armv6 --config ./nametable.json --listen 127.0.0.1:8000
```

After the first scan finishes, run the following command in another terminal.

```sh
curl -fsS http://127.0.0.1:8000/metrics
```

`switchbot_scan_success 1` indicates that the most recent scan succeeded. Device-specific series appear after the exporter receives data from the target devices.

With no `--listen` flag, the exporter listens on port 8000 on all interfaces. Configure Prometheus to scrape `/metrics` at the Linux host address and listening port.

## Further reading

- [Deploy under systemd](docs/guides/operations.md#run-under-systemd) or [migrate from the Python exporter](docs/guides/operations.md#cutover-and-rollback).
- Check command flags, configuration, and JSON formats in the [CLI and configuration specification](docs/SPEC/cli.md).
- Look up supported devices, metric names, and compatibility in the [specification](SPEC.md).
- Find development and release procedures and hardware verification results in the [documentation index](docs/README.md).
