# BLE PoC results

We compared BlueZ notifications with HCI advertisements on a Raspberry Pi Zero W and chose BlueZ D-Bus for the Go exporter. See [Testing the BLE PoC](../guides/ble-poc.md) to repeat the checks.

## Build and automated tests

The ARMv6 build was ELF32 / ARM with no dynamic interpreter or dynamic section. Go unit tests and mock D-Bus integration tests passed.

## Hardware observations

On 2026-11-28, a regular user ran two 10-second scans on a Raspberry Pi (`armv6l`, Raspbian 13.6, kernel `6.18.60+rpt-rpi-v6`, BlueZ 5.82) while the existing Python exporter remained active.

| Observation | Run 1 | Run 2 |
| --- | ---: | ---: |
| BlueZ notifications | 645 | 615 |
| Notifications containing candidate SwitchBot identifiers | 389 | 396 |
| Devices advertising candidate identifiers | 10 | 10 |
| Of those, devices in the local legacy name table | 9 | 9 |
| Devices with Service Data first | 2 | 9 |
| Devices with Manufacturer Data first | 8 | 1 |

Both runs observed `fd3d` Service Data and `0969` Manufacturer Data from the same 10 devices. We also observed repeated notifications with identical payloads and RSSI updates. After both runs, the existing exporter was still active with the same start time and restart count.

A simultaneous capture recorded 636 BlueZ notifications. The 615 SwitchBot fields matched HCI advertisements by MAC, AD type, identifier, and payload excluding the identifier. All had a match within 250 ms, and the largest gap to the nearest match was 78 ms. The 389 SwitchBot RSSI updates also matched the HCI values for the same MAC. The HCI log contains device identifiers and was compared outside Git.

## Checks still open on hardware

Synthetic inputs verified normalization for `0d00` and `0059`. Neither was observed on hardware. BlueZ restarts and adapter OFF/ON would affect the existing exporter, so fault injection on the device remains pending. A regular user could connect to BlueZ, and only the simultaneous HCI capture needed administrator privileges.
