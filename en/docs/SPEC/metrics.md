# Prometheus output

The exporter publishes device series and scan monitoring series on `/metrics`. By default, `promhttp.HandlerFor` serves `/metrics` on port 8000. The device collector and scan monitoring use a dedicated Registry. Device series keep the legacy HELP value `Switch Bot`.

## Series and labels

| Metric | Labels | Value |
| --- | --- | --- |
| `switchbot_batt` | `key, mac, name` | `battery`. A missing value leaves the series absent or unchanged. |
| `switchbot_rssi` | `key, mac, name` | Observed RSSI in dBm. A missing value leaves the series absent or unchanged. |
| `switchbot_update` | `key, mac, name` | Observed `UpdatedAt.Unix()` in seconds. Samples carry no explicit timestamp. |

`key` is the exact prefix in the next table. MAC addresses are lowercase and colon-delimited. `name` comes from the configuration file. Model-specific gauges use `mac, name` and enums add a state label with the same name as the metric. Join the prefix and suffix to get the metric name. `G` is a gauge and `E` is a group of enum-style gauges.

| ID | Prefix (common series `key`) | Suffix → value |
| --- | --- | --- |
| `H` | `switchbot_bot` | Common series only |
| `b` | `switchbot_button` | Common series only |
| `T` | `switchbot_meter_th` | `_temp` → temp (G)、`_humid` → hum (G) |
| `d` | `switchbot_contact_sensor` | `_state_PIR` → state.PIR (E)、`_state_HAL` → state.HAL (E)、`_light_level` → light_level (E)、`_act_entrances` → act_counter.entrances (G)、`_act_go_out` → act_counter.go_out (G)、`_act_button_push` → act_counter.button_push (G) |
| `w` | `switchbot_meter_outdoor` | `_temp` → temp (G)、`_humid` → hum (G) |
| `o` | `switchbot_smartlock` | `_sequence` → sequence_num (G)、`_lock` → lock_info.status.lock (E) |
| `y` | `switchbot_keypad_touch` | Common series only |
| `c` | `switchbot_curtain` | `_position` → position (G)、`_light_level` → light_level (G)、`_movement` → movement (E) |
| `[`、`{` | `switchbot_curtain3` | `_position` → position (G)、`_light_level` → light_level (G)、`_movement` → movement (E) |
| `q` | `switchbot_ceiling_light` | `_sequence` → sequence_num (G)、`_level` → level (G)、`_status` → status (G)、`_small_status` → small_status (G)、`_color_temp` → color_temp (G) |
| `s` | `switchbot_motion_sensor` | `_latest` → latest (G)、`_led_status` → LED_state (G)、`_iot_status` → IOT_state (G)、`_PIR` → PIR (E)、`_light_intensity` → light_intensity (E) |
| `v` | `switchbot_hub_2` | `_sequence` → sequence_num (G)、`_light_level` → light_level (G)、`_temp` → temp (G)、`_humid` → hum (G) |
| `i`、`I` | `switchbot_meter_plus` | `_temp` → temp (G)、`_humid` → hum (G) |
| `4`、`0x14` | `switchbot_meter_pro` | `_temp` → temp (G)、`_humid` → hum (G) |
| `5`、`0x15` | `switchbot_meter_pro_co2` | `_temp` → temp (G)、`_humid` → hum (G)、`_co2` → co2 (G) |
| `e`, `E` | `switchbot_humidifier` | `_on` → on (G), `_mode` → mode (E), `_target_humid` → target_humidity (G, updated only in `target` mode) |
| `u`、`U` | `switchbot_color_bulb` | `_sequence` → sequence_num (G)、`_on` → on (G)、`_level` → level (G)、`_light_state` → light_state (E) |
| `r`、`R` | `switchbot_led_strip` | `_sequence` → sequence_num (G)、`_on` → on (G)、`_level` → level (G)、`_mode` → mode (E) |
| `g`、`G`、`j`、`J` | `switchbot_plug_mini` | `_sequence` → sequence_num (G)、`_on` → on (G)、`_overload` → overload (G)、`_wifi_rssi` → wifi_rssi (G)、`_power` → power (G) |
| `$`、`0x04` | `switchbot_lock_pro` | `_sequence` → sequence_num (G)、`_door_open` → door_open (G)、`_charging` → charging (G)、`_lock` → lock (E) |
| `x`、`X` | `switchbot_blind_tilt` | `_tilt` → tilt (G)、`_light_level` → light_level (G)、`_movement` → movement (E) |

Hub Mini, unsupported models, and identification-only models do not publish common series. Boolean true is 1 and false is 0. Decoder fields omitted from the table are available in CLI output.

## Enum states

| Field | States (preserve capitalization and spaces) |
| --- | --- |
| PIR on Contact Sensor and Motion Sensor | `No one moves`, `Someone is moving` |
| Contact Sensor HAL | `door close`, `door open`, `timeout not close`, `undefined` |
| Contact Sensor Light | `dark`, `light` |
| Smart Lock Lock (bit values 0–7) | `Locked`, `Unlocked`, `Locking`, `Unlocking`, `LockingStop(Stuck)`, `UnlockingStop(Stuck)`, `Not fully locked(only for EU Lock Type)`, `Undefined` |
| Curtain and Curtain 3 Movement | `stationary`, `movement` |
| Motion Sensor Light Intensity | `Reserve`, `dark`, `bright` |
| Lock Pro Lock (bit values 0–7, 8 and above are `Undefined`) | Same as Smart Lock for 0–6, then `Half locked(only for Lock Ultra EU)`, then `Undefined` for 8 and above |
| Humidifier Mode | `auto`, `low`, `medium`, `high`, `target`, `Undefined` |
| Color Bulb Light State | `Undefined`, `white`, `color`, `dynamic` |
| LED Strip Light Mode | `Undefined`, `color`, `scene`, `music`, `controller` |
| Blind Tilt Movement | `stationary`, `movement` |

Each observed enum exposes all defined states, with 1 for the current state and 0 for the others. A stationary Curtain 3, for example, exposes these two series.

```text
switchbot_curtain3_movement{mac="00:11:22:33:44:55",name="example",switchbot_curtain3_movement="movement"} 0
switchbot_curtain3_movement{mac="00:11:22:33:44:55",name="example",switchbot_curtain3_movement="stationary"} 1
```

The initial implementation targets compatibility with the Prometheus text format, where the Python client also emits enum series as gauges. Before migration, check whether any scrape relies on Python's OpenMetrics `stateset` type. OpenMetrics is disabled by default in the Go exporter. See the [Prometheus exposition formats](https://prometheus.io/docs/instrumenting/exposition_formats/) and [Python client conversion](https://github.com/prometheus/client_python/blob/master/prometheus_client/exposition.py).

## Publication timing

- After a successful window, convert available Device Store values and replace any published series with the same metric name and full set of labels. Previously published series remain if a device stops being detected. If a model change yields a different metric name or `key`, the process also retains the old series. After restart, series appear when measurements are accepted.
- The collector uses fixed descriptors and swaps in an immutable snapshot atomically. Each scrape reads one snapshot and emits values as with `MustNewConstMetric`. This keeps enum values consistent throughout a scrape.
- The Go registry exposes SwitchBot series. During migration, check dashboards and alerts for dependencies on Python client `process_*` and `python_*` series.

## Scan monitoring

| Series | Update rule |
| --- | --- |
| `switchbot_scan_success` | Starts at 0. Set to 1 if the last completed window succeeded or 0 if it failed. |
| `switchbot_scan_errors_total` | Increment once per failed attempt, excluding graceful cancellation and individual malformed advertisements. |
| `switchbot_scan_duration_seconds` | Observe elapsed seconds from connection setup through cleanup once per success or failure, excluding interruption during normal shutdown. Initial buckets are 0.5, 1, 2.5, 5, 7.5, 10, 15, and 30 seconds. |
| `switchbot_devices_seen` | Number of distinct allowed MACs recognized in the last successful window. Count a MAC on valid Service Data identifying a known model or valid Manufacturer Data after the model is identified. Includes identification-only models. Keep the last successful value on failure and set it to 0 on a successful empty scan. |
| `switchbot_last_success_timestamp` | Completion time of the last successful window in Unix seconds. Starts at 0. |

Monitoring series have no device labels. When diagnosing issues, use `switchbot_scan_success` and `switchbot_last_success_timestamp` for overall scan health and `switchbot_update` for per-device freshness.
