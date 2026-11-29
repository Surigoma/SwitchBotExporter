# Testing the BLE PoC

`cmd/switchbot-ble-poc` starts LE discovery through BlueZ D-Bus `Adapter1` and writes one JSON object per line for `Device1` notifications. By default it scans on `hci0` for 10 seconds. It writes the number of notifications received or any error to standard error. Each run opens a dedicated D-Bus connection and releases its own discovery session before exiting.

## Build and verify locally

```sh
go test ./...
go vet ./...
mkdir -p dist
GOOS=linux GOARCH=arm GOARM=6 CGO_ENABLED=0 go build -trimpath \
  -o dist/switchbot-ble-poc-linux-armv6 ./cmd/switchbot-ble-poc
readelf -h -l -d dist/switchbot-ble-poc-linux-armv6
```

The D-Bus integration test uses an isolated bus and mock BlueZ on Linux. On Debian or Ubuntu it requires `dbus-run-session`, Python 3, `python3-dbus`, and `python3-gi`.

```sh
go build -o dist/switchbot-ble-poc ./cmd/switchbot-ble-poc
dbus-run-session -- /usr/bin/python3 internal/ble/testdata/bluez_mock.py dist/switchbot-ble-poc
```

The integration test covers the LE filter, start and stop, Manufacturer Data arriving first, repeat Service Data, stale values in the initial object list, adapter power-off and absence, and signal handling.

## Verify on a Raspberry Pi Zero W

Copy the ARMv6 binary to the Pi, replace the example MAC with the target device's address, and run it. Omit `--mac` to observe all devices.

```sh
uname -m
bluetoothctl --version
./switchbot-ble-poc-linux-armv6 --adapter hci0 --duration 10s --mac 00:11:22:33:44:55 > bluez.jsonl
```

| Key | Meaning |
| --- | --- |
| `receivedAt` | UTC time at which the notification arrived |
| `source` | `interfacesAdded` or `propertiesChanged` |
| `mac` | Lowercase MAC address |
| `rssi`, `rssiChanged` | Last RSSI in the same window, and whether the notification carried RSSI. The output omits `rssi` if no value has been received. |
| `serviceData` | BlueZ values keyed by UUID. The original bytes are encoded as lowercase hexadecimal. |
| `manufacturerData` | BlueZ values keyed by Company ID as four hex digits. Values use the same encoding as Service Data. |
| `switchbotFields` | Data matching a supported identifier. `adType` is numeric, `id` uses four hex digits, and `payloadHex` encodes the bytes after the identifier. See [Payload normalization](../SPEC/ble.md#payload-normalization). |

Capture HCI traffic on the Pi with `btmon` at the same time. For each MAC, compare both AD types, identifiers, payloads, RSSI, and repeated data. Run consecutive scans and confirm that existing `Device1` objects also emit notifications. Test adapter power-off and BlueZ restarts on a test device. Remove device identifiers before sharing the resulting JSON Lines or HCI logs.

See [BLE reception evaluation criteria](../SPEC/validation.md#ble-reception-evaluation-criteria) and [BLE PoC results](../records/ble-poc.md) for the hardware comparison.
