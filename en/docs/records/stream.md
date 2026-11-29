# Continuous reception comparison

On a Raspberry Pi Zero W, continuous discovery increased CPU use and caused missing device values. We kept periodic scanning and [changed D-Bus subscriptions and notification handling](#adopted-improvements). See [BLE reception and scan control](../SPEC/ble.md) for current behavior.

## Approach tested

The service keeps one discovery session open and processes advertisements in arrival order. In service mode it sets `DuplicateData=false` so BlueZ can suppress repeats and avoid their processing cost. It reopens discovery after three idle minutes or at the ten-minute limit and builds device series at scrape time.

## Results

On 2026-11-28, we measured the production unit for five minutes on the reference hardware (Raspberry Pi Zero W, ARMv6, one core, Raspbian 13). The windowed baseline was measured for ten minutes on the same hardware.

| Process | Windowed scans | Continuous session |
| --- | --- | --- |
| exporter | 10.4% | 14.7% |
| bluetoothd | 6.2% | 10.9% |
| dbus-daemon | 9.5% | 17.5% |
| mpris-proxy | 4.1% | 5.9% |
| Entire core | 42.8% | 69.5% |

CPU use increased across all processes. In addition, seven of the nine devices in the name table never appeared after restart, and the other two stopped updating.

## Cause

With `DuplicateData=false`, BlueZ only emits `PropertiesChanged` when a value differs from its cached value. Its device objects and cached values persist across exporter restarts and discovery sessions, so unchanged devices stop sending notifications. The exporter excludes values read during initial enumeration to avoid reporting stale measurements as fresh.

A windowed client running in parallel concealed the missing data. BlueZ merged the clients' filters and used `DuplicateData=true`. During that time, `Discovering` became `false` for about four seconds each time the filters were merged again.

The likely cause of higher load was the absence of downtime between discovery windows. We did not measure counts by notification type.

## Load breakdown

We profiled the windowed exporter with `net/http/pprof` for 120 seconds. The percentages are cumulative.

| Operation | Share |
| --- | --- |
| godbus reception and decoding (`unixTransport.ReadMessage`) | 62% |
| Notification handling (`tracker.handle`), including 11% for `dbus.Store` | 15% |
| Scheduler | 7% |
| Normalization, Device Store, and decoders | 3–4% |
| GC | About 1% |

In the same conditions, 1,419 advertisements arrived over 30 seconds (47 per second from 40 devices). The nine named devices contributed 45%, and the 31 unnamed ones contributed 55%. Receiving and decoding D-Bus messages accounted for most of the CPU time.

## Adopted improvements

- When the name table contains 1–64 entries, limit `PropertiesChanged` subscriptions to the adapter and registered device paths. See [BlueZ D-Bus](../SPEC/ble.md#bluez-d-bus).
- Use the types decoded by godbus directly instead of converting message bodies with `dbus.Store`.

We kept windowed scanning and measured the exporter for 120 seconds before and after the changes under the same conditions. Both ran alongside the production exporter, which also used windowed scanning.

| Version | Exporter CPU | Age in seconds of `switchbot_update` for nine devices |
| --- | --- | --- |
| Before | 15.0% | 8–18 |
| After | 7.5% | 6–8 |

godbus reception and decoding remained about 63% of exporter CPU. The overall load halved because fewer messages were delivered. CPU load for bluetoothd and dbus-daemon barely changed. Reducing their load would require a lower scanning duty cycle, at the cost of less frequent device updates.

## Verification scope

- Long-running behavior of the improved version in the production unit remains unverified.
- The reference hardware did not have `python3-dbus`, so the mock D-Bus integration tests ran in CI.
