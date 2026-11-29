# Linux operations guide

For a first installation, follow the [quickstart](../../README.md) to verify scanning and the `/metrics` response. See [CLI and configuration](../SPEC/cli.md) for commands and `nametable.json`.

## Diagnose advertisements

If a device does not appear in a normal `scan`, use `--raw` to inspect advertisements from BlueZ. This example observes traffic for 10 seconds and writes standard output to a file. Replace `hci0` if you use another adapter.

```sh
./switchbot-exporter scan --adapter hci0 --raw > advertisements.jsonl
```

Look for the target device in `mac` and `fields` and compare the UUID or Company ID with [Payload normalization](../SPEC/ble.md#payload-normalization). Remove device identifiers before sharing logs. See [Verify on a Raspberry Pi Zero W](ble-poc.md#verify-on-a-raspberry-pi-zero-w) to compare the output with HCI packets.

## Run under systemd

Get the Linux binary for your architecture and the [systemd unit](https://github.com/Surigoma/SwitchBotExporter/blob/main/systemd/switchbot-exporter.service) from the repository. Run these commands from the repository root after setting `binary` to the path to your binary. If the Python version is running, follow [Cutover and rollback](#cutover-and-rollback) first.

```sh
binary=./dist/switchbot-exporter-linux-armv6
sudo install -d -m 0755 /usr/local/switchbot
sudo install -m 0755 "$binary" /usr/local/bin/switchbot-exporter
sudo install -m 0644 systemd/switchbot-exporter.service /etc/systemd/system/switchbot-exporter.service
```

For a new installation, use `sudo install -m 0600 ./nametable.json /usr/local/switchbot/nametable.json` to install the name table. If one already exists, inspect it and keep using it. The unit runs the exporter as root after BlueZ starts and sets `/usr/local/switchbot` as its working directory.

Reload systemd, enable the unit at boot, and start the service.

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now switchbot-exporter.service
systemctl status switchbot-exporter.service
sudo journalctl -u switchbot-exporter.service -n 30 --no-pager
```

After an abnormal exit, systemd restarts the service after 5 seconds. On SIGINT or SIGTERM, the exporter cancels the scan, cleans up, then allows up to 5 seconds for HTTP shutdown. The unit's stop timeout is 15 seconds. HTTP stays available during temporary BLE failures, which are reflected in [scan monitoring](../SPEC/metrics.md#scan-monitoring). See the [systemctl reference](https://www.freedesktop.org/software/systemd/man/latest/systemctl.html).

### Check after starting

- Confirm that `curl -fsS http://127.0.0.1:8000/metrics` receives an HTTP response.
- After the first scan completes, confirm that `switchbot_scan_success` is 1 and `switchbot_last_success_timestamp` updates.
- If target devices are nearby, check `switchbot_devices_seen` and each device's `switchbot_update`. HTTP can respond even if scanning fails or detects no devices.

### Common symptoms

| Symptom | What to check |
| --- | --- |
| Exits immediately | Check the configuration path in the logs, JSON format, duplicate MAC addresses, and whether the listening port is in use. |
| `switchbot_scan_success` stays at 0 | Check that BlueZ is running, inspect the adapter and power state with `bluetoothctl list` or `bluetoothctl show`, and verify that the service user can connect to D-Bus. |
| Scan succeeds with no device series | Match the MAC from `scan` to the name table, check range, and review the [supported metric series](../SPEC/metrics.md#series-and-labels). |
| Values appear but are stale | Check `switchbot_update` for the last decoded measurement and `switchbot_last_success_timestamp` for the last successful scan. |

## Cutover and rollback

1. Inspect the legacy service configuration with `systemctl show switchbot-exporter.service -p FragmentPath -p DropInPaths -p WorkingDirectory`. Back up the old unit, drop-ins, Python scripts, name table, and any binary you will replace. Check the old unit's working directory for the name table and reuse it in the Go exporter. Record the backup location and when you collected the legacy `/metrics` snapshot.
2. If both exporters need the same adapter, stop the old service before starting the Go exporter on a temporary port such as `127.0.0.1:18000`. If you can use a second adapter, compare them in parallel. For an exact series comparison, run the [compatibility tests](../SPEC/validation.md#validation-items), which replay the same input.
3. Stop the temporary Go exporter and any legacy service still running in parallel. [Deploy the Go binary and systemd unit](#run-under-systemd), reload the unit, and start the service. Verify `active` and `enabled` status, a response on port 8000, at least two successful scans, and device series. If the legacy `switchbot_update` is stale, compare series names and labels for devices present in both snapshots and record how many matched.
4. Restart with `sudo systemctl restart switchbot-exporter.service`. Verify that the PID changes and the last successful scan time and device series begin updating again. Use the [initial release acceptance criteria](../SPEC/validation.md#initial-release-acceptance-criteria) to record Grafana and PromQL checks, BLE recovery, and long-running behavior.
5. If the Go exporter fails to start, omits key series, or fails to recover, stop it and restore the old unit, drop-ins, and executables to their original paths. Restore the old name table if you changed it. Run `sudo systemctl daemon-reload` and `sudo systemctl start switchbot-exporter.service`, then verify that the old `/metrics` updates. The existing name table and Prometheus time series need no format conversion.

See the [production cutover record](../records/verification.md#raspberry-pi-zero-w-production-cutover) for measurements from the Pi Zero W cutover and restart.
