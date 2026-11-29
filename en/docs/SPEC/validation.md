# Validation and acceptance

When verifying changes to the Go exporter, check the relevant items below. See [verification records](../records/verification.md) for completed results and outstanding checks.

## Validation items

| Area | Checks |
| --- | --- |
| Reception and normalization | Supported UUIDs and Company IDs, irrelevant identifiers, different adapters, initial snapshots, RSSI presence, and cached versus new values |
| Decoding | All model types, minimum length and one byte short, unknown IDs, trailing bytes, negative temperatures and Fahrenheit, battery, enums, Contact Sensor extended timestamps, Hub Mini 40-bit values, and both Curtain 3 IDs |
| Store | Both arrival orders, fields in the same notification, duplicates, multiple MACs, TTL boundaries and limits, mixed valid and invalid payloads, model changes, RSSI-only notifications, and timestamp order |
| Compatibility | Compare series names, types, labels, values, 0/1 enums, timestamps, and series counts with Python using identical inputs, a fixed time, and the same name table. Allow numeric tolerance for decimals and test specified behavior changes against their own expectations. |
| Scheduler, HTTP, and CLI | Scan failure and recovery, HTTP availability, no overlap between consecutive scans, retry intervals, clean shutdown, configuration, JSON, and exit codes |
| Distribution and hardware | ELF CPU and bit width, static linking, `version`, `scan`, and `/metrics` on the Pi, systemd, Bluetooth recovery, sustained operation, and existing PromQL |

Distinguish distributable [synthetic fixtures](https://github.com/Surigoma/SwitchBotExporter/blob/main/testdata/advertisements/README.md) from hardware captures. Record the model, signal type, collection method, expected values, and anonymization status for hardware fixtures. Anonymize MAC addresses and measurement logs before sharing. See [Build and verify locally](../guides/ble-poc.md#build-and-verify-locally) for scan and BlueZ integration-test commands.

## Initial release acceptance criteria

The initial release requires all of these checks.

- The Go exporter starts on a Raspberry Pi Zero W and receives advertisements through BlueZ.
- A single ARMv6 binary builds with CGO disabled and no shared-library dependencies.
- Tests verify decoding of legacy models, either arrival order for Service and Manufacturer Data, and invalid payload handling.
- Compare legacy Prometheus series with synthetic inputs and verify `/metrics` and `scan` JSON on hardware.
- The README links to the [migration procedure](../guides/operations.md#cutover-and-rollback).
- Verify cutover, start, restart, and enablement at boot with systemd.
- Restart BlueZ and cycle adapter power on hardware to verify automatic recovery.
- Verify rollback with the backed-up unit and configuration in a test environment.
- Verify existing Grafana displays and PromQL. During an initial run of roughly 24 hours, record process resident memory (RSS), scan attempts, missed observations, and monitoring values.

## BLE reception evaluation criteria

On the Pi, record BlueZ and kernel versions, the adapter, privileges, and capture conditions. Compare BlueZ events with simultaneous HCI observations for MAC, RSSI, both AD types, identifiers, value boundaries, repeated data, independent arrival and ordering, and reception across multiple scan windows. Check RSSI-only notifications and notifications from existing Device1 objects. Ensure stale dictionary values do not advance measurement timestamps. Test Bluetooth service restart, adapter OFF to ON, and shutdown during reconnect. Identify the origin of hardware captures and synthetic packets.

If BlueZ cannot reliably provide the necessary model data or updates, record what is missing and how to reproduce it, then evaluate raw HCI. Track outstanding items in the [verification checklist](../records/verification.md#initial-release-checklist).
