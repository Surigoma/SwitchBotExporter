# Compatibility and production cutover

This record covers compatibility tests for the Go port and checks on a Raspberry Pi Zero W. See [Validation and acceptance](../SPEC/validation.md) for the criteria.

## Verified results

- Compared 615 advertisement fields and 389 RSSI updates between BlueZ and HCI on a Raspberry Pi Zero W. See [hardware observations](ble-poc.md#hardware-observations) for simultaneous capture and unobserved identifiers.
- All 90 Go metric series matched the Python synthetic fixtures.
- Ran `version` and one-shot `scan` on the Pi and decoded data from eight devices. On a temporary port, verified two consecutive scans and 41 device series, followed by a clean SIGTERM shutdown.
- With a nonexistent adapter on the Pi, HTTP still responded and the error counter increased. The old Python service stayed running without a restart throughout the checks.

### Raspberry Pi Zero W production cutover

On 2026-11-28, we deployed an ARMv6 binary built from commit `30cccd0` on `main`. We reused the name table, backed up the old unit and name table under `/var/backups/`, then switched `switchbot-exporter.service` to the Go exporter.

| Check | Devices detected | Legacy series matched |
| --- | ---: | ---: |
| Before cutover on a temporary port | 9 | 61 / 61 |
| After starting on the production port | 9 | 61 / 61 |
| After a systemd restart | 8 | 56 / 56 |

No legacy device update was confirmed in the 120 seconds before cutover. We compared the old snapshot with the Go output for devices sharing the same MAC and counted matching series names and label sets.

An independent check after restart confirmed that the unit was `active` and `enabled`. The `/metrics` endpoint on port 8000 reported seven scans, zero errors, and eight devices in the latest scan. The same process updated its scan count and last success timestamp during observation.

## Initial release checklist

Entries with recorded evidence were checked against the initial release acceptance criteria.

- [x] The Go exporter starts on a Raspberry Pi Zero W and receives advertisements through BlueZ.
- [x] An ARMv6 binary builds with CGO disabled and no shared-library dependencies.
- [x] Tests verify decoding for legacy models, either arrival order for Service and Manufacturer Data, and invalid payload handling.
- [x] Synthetic inputs verified the legacy Prometheus series, and `/metrics` and `scan` JSON were checked on hardware.
- [x] The README links to the [migration procedure](../guides/operations.md#cutover-and-rollback).
- [x] Verified cutover, start, restart, and enablement at boot using systemd.
- [ ] Restart BlueZ and cycle adapter power on hardware to verify automatic recovery.
- [ ] Verify rollback with the backed-up unit and configuration in a test environment.
- [ ] Verify existing Grafana displays and PromQL. Record RSS, scan attempts, missed observations, and monitoring values during an initial run of roughly 24 hours.

## Porting plan

1. Define the repository structure and implementation plan.
2. Implement the BLE PoC and report the Pi hardware results for both AD types, identifiers, RSSI, duplicates, and arrival order.
3. Choose a reception strategy based on the PoC. Consider raw HCI if BlueZ cannot provide the required values.
4. Port the decoders and implement the Prometheus exporter.
5. Verify automated tests and ARMv6 builds.
6. Prepare systemd integration and migration instructions. Back up the old service and verify cutover and rollback.

The plan called for recording the environment, test outcomes, and open issues at every stage. Base decoding decisions on the legacy implementation or hardware observations and identify what remains unobserved. Record differences from the legacy exporter and use measurements to guide optimizations.
