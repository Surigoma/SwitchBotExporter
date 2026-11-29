# Detailed specification and architecture

See the [specification overview](../../SPEC.md) for the Go exporter's feature requirements. Compatibility is based on the Python implementation. The [synthetic fixtures](https://github.com/Surigoma/SwitchBotExporter/blob/main/testdata/advertisements/README.md) provide inputs and expected values for compatibility tests.

| Document | Topics |
| --- | --- |
| [CLI and configuration](cli.md) | Flags, name table, standard output, and exit codes |
| [BLE reception and scan control](ble.md) | BlueZ D-Bus, normalization, scan timing, and recovery |
| [Decoder and Device Store](protocol.md) | Model IDs, byte layouts, joining data, and state retention |
| [Prometheus output](metrics.md) | Series names, labels, enums, and monitoring metrics |
| [Validation and acceptance](validation.md) | Test coverage areas, initial release criteria, and BLE reception evaluation |

## Execution paths and packages

```text
cmd/switchbot-exporter
  ├─ config: validate startup flags and nametable.json
  └─ app: manage scan and HTTP lifecycles
       ├─ ble: normalize BlueZ notifications into advertisements
       ├─ device: invoke models per MAC and update received state
       │    ├─ models: registry, decoding, and metric conversion per model
       │    └─ protocol: normalized data types and shared byte operations
       └─ metrics: publish snapshots to /metrics
```

| Path | Responsibilities |
| --- | --- |
| `cmd/switchbot-exporter/main.go` | Command dispatch, exit codes, signals, and build information |
| `internal/config/config.go` | Flags, MAC normalization, and configuration validation |
| `internal/ble/{bluez,advertisement}.go` | BlueZ backend and advertisement normalization |
| `internal/protocol/{advertisement,decoder}.go` | Input types, typed model readings, and shared byte operations |
| `internal/models/registry.go` and `internal/models/<model>/` | Model and minimum-length registry, decoding, and metric conversion |
| `internal/device/store.go` | State per MAC, pending Manufacturer Data, and snapshots |
| `internal/metrics/` | Collector, common series, and scan monitoring |
| `internal/app/` | Scan backend contract and control for service mode and one-shot scans |

The `ble` and `device` packages share `protocol` input types. `protocol` depends only on the standard library. See [Add a device model](../guides/development.md#add-a-device-model) for model additions. `metrics` reads published state, so the HTTP handler does not wait for Bluetooth. A single goroutine owns scanning. A one-shot scan uses the same reception and decoding path and emits JSON once at the end.

The exporter uses `github.com/godbus/dbus/v5` for BlueZ D-Bus and `github.com/prometheus/client_golang` for Prometheus. Device state lives in process memory and is rebuilt from incoming advertisements after restart.

## Differences from the legacy implementation

| Area | Go behavior |
| --- | --- |
| Scan control | Starts scanning at startup, schedules starts every 10 seconds, and allows one scan at a time. Recovery rebuilds the connection and leaves adapter power unchanged. |
| Arrival order and input errors | Manufacturer Data that arrives first is cached with expiration and size limits. Short or unknown input leaves existing valid values intact. |
| Metrics publication | Exposes each series as soon as its required values are available. Partial inputs retain previously observed values and avoid the missing-key errors possible in Python. |
| CLI output | Lowercases MAC addresses to match Python output. |
| Operational monitoring | Adds five scan metrics. During migration, check for consumers of Python runtime series. |

The Python implementation used `switchbot.py` for reception and decoding, `switchbot_scanner.py` for one-shot JSON, and `switchbot_exporter.py` for periodic scans and metric publication. The Go implementation combines these into one command.
