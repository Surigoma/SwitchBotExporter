# SwitchBot BLE Prometheus Exporter specification

The Go exporter uses a Linux Bluetooth adapter to receive SwitchBot BLE advertisements and provides one-shot scan JSON and Prometheus metrics. It preserves direct reception and Prometheus series from the Python exporter, so it can observe devices without the SwitchBot Cloud API or a Hub.

## Runtime and distribution

- Requires Linux, a working Bluetooth adapter, BlueZ, and system D-Bus. The reference hardware is a Raspberry Pi Zero W Rev 1.1 (ARMv6 / armhf, 512 MB RAM, built-in Bluetooth, Raspbian GNU/Linux 13 Trixie).
- Linux binaries are distributed for amd64, arm64, ARMv7, and ARMv6. They have no shared-library dependencies. The ARMv6 cross-build uses `GOOS=linux`, `GOARCH=arm`, `GOARM=6`, and `CGO_ENABLED=0`.
- The runtime requires no Go, Python, bluepy, pip, or virtual environment. The Taskfile defines `build`, `test`, `lint`, `build-linux`, and `build-armv6`. Linux cross-builds write to `dist/switchbot-exporter-linux-<target>`. See [Builds and releases](docs/guides/release.md).
- The supplied systemd unit runs `/usr/local/bin/switchbot-exporter` with `/usr/local/switchbot/nametable.json`. Install the unit as `/etc/systemd/system/switchbot-exporter.service`. Initial deployment uses the same privileges as the legacy service, and systemd restarts it on failure. See [Linux operations](docs/guides/operations.md).

## CLI and published data

| Command | Behavior |
| --- | --- |
| `switchbot-exporter` | Periodically scans devices in the name table and exposes Prometheus `/metrics`. Defaults to port 8000 on all interfaces. |
| `switchbot-exporter scan` | Scans for 10 seconds by default and returns JSON keyed by MAC address. Use `--raw` to diagnose advertisements. |
| `switchbot-exporter version` | Prints the application version, Git commit, build date, and Go version. |

See [CLI and configuration](docs/SPEC/cli.md) for flags, the name table, output formats, and exit codes. The exporter uses the official Prometheus Go client and preserves the legacy series names, labels, and 0/1 enum output. See [Prometheus output](docs/SPEC/metrics.md) for scan monitoring and the metrics exposed by each model.

## BLE reception and scan control

- Reads adapter state and BLE advertisements from BlueZ D-Bus. It handles Service Data (AD Type `0x16`) and Manufacturer Data (AD Type `0xff`). Reception separates the identifier from the payload and passes only the payload to the decoder.
- In service mode, the default adapter is `hci0`, scans are scheduled every 10 seconds, and each scan listens for 5 seconds. The exporter skips start times that pass during an active scan or retry delay and runs one scan at a time.
- HTTP stays available during BLE failures, and retries use exponential backoff from 1 to 60 seconds. Recovery leaves adapter power unchanged and performs no `hciconfig` reset. On SIGINT or SIGTERM, the exporter stops BLE before shutting down HTTP.

See [BLE reception and scan control](docs/SPEC/ble.md) for the supported identifiers, notification order, and retry behavior.

## Decoding and state retention

The decoder identifies the model by masking the first Service Data byte with `0x7f`. When Manufacturer Data arrives first, the exporter holds it by MAC address and processes it once the model is known. The pending queue is bounded and entries are discarded after use or expiration. The default TTL is 30 seconds. The decoder detects and discards short payloads before indexing into them, then continues processing.

Model detection, temperature conversion, and state strings remain compatible with the legacy exporter. Curtain 3 identifiers `[` and `{` share a decoder. Hub Mini values appear in one-shot scan output. The exporter identifies known models even when they have no decoder.

The decoder is independent of the BLE backend. The Device Store tracks the model, RSSI, update time, and last valid data for each MAC. Published values are retained when a device temporarily goes out of range. See [Decoder and Device Store](docs/SPEC/protocol.md) for payload lengths, byte layouts, and retention rules.

## Architecture and acceptance criteria

[Detailed specification and architecture](docs/SPEC/README.md) covers package responsibilities and differences from the Python version. See [Validation and acceptance](docs/SPEC/validation.md) for initial release criteria and [verification records](docs/records/verification.md) for test results and open checks.
