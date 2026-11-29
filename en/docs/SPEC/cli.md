# CLI and configuration specification

This page defines command syntax, defaults, the name table, standard output, and exit codes. See [Linux operations](../guides/operations.md) for startup and deployment.

## CLI and configuration

`switchbot-exporter [flags]` runs the service, `switchbot-exporter scan [flags]` runs a one-shot scan, and `switchbot-exporter version` prints build information. Place flags after the command they apply to.

| Flag | Exporter default | `scan` default |
| --- | --- | --- |
| `--config` | `./nametable.json` | Unset. If supplied, filters by registered MACs. |
| `--adapter` | `hci0` | `hci0` |
| `--listen` | `:8000` (all interfaces) | — |
| `--scan-duration` | `5s` | `10s` |
| `--scan-interval` | `10s` | — |
| `--cache-ttl` | `30s` | `30s` |
| `--log-level` | `info` | `info` |
| `--raw` | — | `false` |

Use a port without a host, such as `:8000`, or specify both, such as `127.0.0.1:8000`. Adapter names consist of `hci` and a number, such as `hci0`. Times are positive Go durations such as `5s` or `1m`. Log levels are `debug`, `info`, `warn`, and `error`, with case ignored. See [Scheduling and recovery](ble.md#scheduling-and-recovery) for scan timing and retries in service mode.

`nametable.json` is a JSON object with six-octet, colon-delimited MAC addresses as keys and string display names as values. Use hexadecimal keys. The exporter lowercases them when loading the file. Invalid MAC addresses, `null`, duplicates after normalization, an empty object, trailing JSON, and a missing specified file are errors. The exporter only uses devices registered in the table. See [BlueZ D-Bus](ble.md#bluez-d-bus) for BLE subscription scope.

## Output and exit codes

On success, `scan` emits one JSON object or `{}` if it detected no devices. Keys are lowercase MAC addresses. `update` is in Unix seconds. See [Device Store](protocol.md#device-store) for output when a model or value is unknown.

```json
{
  "00:11:22:33:44:55": {
    "type": 84,
    "typeStr": "SwitchBot MeterTH (WoSensorTH)",
    "rssi": -52,
    "update": 1795364397,
    "data": {
      "battery": 88,
      "temp": 24.5,
      "hum": 50,
      "group": [],
      "alert": {"temp": "no alert", "hum": "no alert"}
    }
  }
}
```

`scan --raw` streams BlueZ observations as JSON Lines. Each line contains `mac`, `rssi` when available, UTC `receivedAt`, and `fields`. A field contains numeric `adType`, `key` as a UUID string or four-digit hexadecimal Company ID, and `payloadHex` as lowercase hexadecimal without the identifier. For Service Data, `adType` is inferred from the shortest width that can represent the BlueZ UUID. Verify packets against an [HCI capture](../guides/ble-poc.md#verify-on-a-raspberry-pi-zero-w). Remove device identifiers before sharing observation logs.

| Exit code | Meaning |
| --- | --- |
| 0 | Success, `--help`, or clean signal-driven shutdown in service mode |
| 1 | Failed or interrupted one-shot scan, HTTP startup or runtime failure, or output error |
| 2 | Argument or configuration error |

Logs and diagnostics go to standard error. A failed one-shot scan produces no normal JSON. Raw observations already written remain on standard output.

`version` prints the application version, Git commit, UTC build timestamp, and Go version. Task builds embed the version, commit, and timestamp. Development builds without embedded metadata default to `dev`, `unknown`, and `unknown`.
