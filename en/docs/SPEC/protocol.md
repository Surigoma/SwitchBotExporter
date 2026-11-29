# Decoder and Device Store

This page defines model IDs, payload decoding, and state retention per MAC. The [synthetic fixtures](https://github.com/Surigoma/SwitchBotExporter/blob/main/testdata/advertisements/README.md) provide inputs and expected values for comparison with Python.

## Model IDs and payload lengths

`p` is the payload after the identifier. Indices start at zero and slice ends are exclusive. The ASCII model ID in Service Data (S) is `p[0] & 0x7f`. A dash means the field has no value decoder. All S fields require at least one byte to identify the model. Validate the whole required field length before decoding and ignore trailing bytes.

| ID | `typeStr` | Minimum S length | Minimum Manufacturer Data (M) length |
| --- | --- | ---: | ---: |
| `H` | SwitchBot Bot (WoHand) | 3 | — |
| `B` | WoButton [Add Mode] | — | — |
| `b` | WoButton | 3 | — |
| `L` | SwitchBot Hub (WoLink) [Add Mode] | — | — |
| `l` | SwitchBot Hub (WoLink) | — | — |
| `P` | SwitchBot Hub Plus (WoLink Plus) [Add Mode] | — | — |
| `p` | SwitchBot Hub Plus (WoLink Plus) | — | — |
| `F` | SwitchBot Fan (WoFan) [Add Mode] | — | — |
| `f` | SwitchBot Fan (WoFan) | — | — |
| `t` | SwitchBot MeterTH (WoSensorTH) [Add Mode] | — | — |
| `T` | SwitchBot MeterTH (WoSensorTH) | 6 | — |
| `M` | SwitchBot Mini (HubMini) [Add Mode] | — | — |
| `m` | SwitchBot Mini (HubMini) | — | 13 |
| `D` | SwitchBot Contact Sensor [Add Mode] | — | — |
| `d` | SwitchBot Contact Sensor | 9 | — |
| `W` | SwitchBot Outdoor Meter [Add Mode] | — | — |
| `w` | SwitchBot Outdoor Meter | 3 | 11 |
| `o` | SwitchBot Smart Lock | 3 | 9 |
| `y` | SwitchBot Keypad touch | 3 | — |
| `C` | SwitchBot Curtain [Add Mode] | — | — |
| `c` | SwitchBot Curtain | 5 | — |
| `[` | SwitchBot Curtain 3 [Const Adv] | 5 | — |
| `{` | SwitchBot Curtain 3 [Pair] | 5 | — |
| `q` | SwitchBot Ceiling light | — | 11 |
| `s` | SwitchBot Motion Sensor | 6 | — |
| `v` | SwitchBot Hub 2 | — | 16 |
| `i`、`I` | SwitchBot Meter Plus | 6 | — |
| `4`、`0x14` | SwitchBot Meter Pro | 3 | 11 |
| `5`、`0x15` | SwitchBot Meter Pro CO2 | 3 | 15 |
| `e`、`E` | SwitchBot Humidifier | 5 | — |
| `u`、`U` | SwitchBot Color Bulb | — | 11 |
| `r`、`R` | SwitchBot LED Strip Light | — | 9 |
| `g`、`G` | SwitchBot Plug Mini (US) | — | 12 |
| `j`、`J` | SwitchBot Plug Mini (JP) | — | 12 |
| `$`、`0x04` | SwitchBot Lock Pro | — | 12 |
| `x`、`X` | SwitchBot Blind Tilt | 3 | 10 |

Newer models with two listed IDs use one decoder and represent one model, as with Curtain 3. For models without a published advertisement format, the exporter identifies the model only. See [SwitchBotAPI-BLE](https://github.com/OpenWonderLabs/SwitchBotAPI-BLE).

| ID | Identification-only model |
| --- | --- |
| `n`/`N` | Ceiling Light Pro |
| `#`/`0x03` | Evaporative Humidifier |
| `&`/`0x06` | Water Leak Detector |
| `<`/`0x1c` | Relay Switch 1PM |
| `;`/`0x1b` | Relay Switch 1 |
| `=`/`0x1d` | Relay Switch 2PM |
| `'`/`0x07` | Universal Remote |
| `,`/`0x0c` | Roller Shade |
| `%`/`0x05` | Hub Mini Matter |
| `~`/`^` | Circulator Fan |
| `.`/`0x0f` | Robot Vacuum K20+ Pro |
| `z`/`Z` | Floor Cleaning Robot S10 |
| `3`/`0x13` | Robot Vacuum K10+ Pro Combo |
| `}`/`]` | Mini Robot Vacuum K10+ |
| `(`/`0x08` | Mini Robot Vacuum K10+ Pro |
| `*`/`0x0a`, `+`/`0x0b` | Air Purifier (US/JP) |
| `7`/`0x17`, `8`/`0x18` | Air Purifier Table (US/JP) |
| `-`/`0x0d` | Lock Lite |
| `>`/`0x1e` | Garage Door Opener |
| `?`/`0x1f` | Plug Mini (EU) |

The exporter also recognizes `Q`, `O`, `Y`, `S`, and `V` as Add Mode for existing models. New products that can only be identified by Product ID are outside the scope.

For `m`, Python reads whichever bytes of `p[8:13]` exist when the payload is at least 7 bytes long and returns 0 when they are absent. Go uses the value only when all five bytes are available. If a valid hardware variant shorter than 13 bytes is observed, check its field boundaries and revisit this provisional rule.

## Byte layout

`b(i,n)` is bit n of `p[i]`, starting with the least significant bit at 0. `be(a:b)` is the big-endian unsigned integer in `p[a:b]`. Slash-separated states correspond to bit values 0 and 1 in order. Arrays are zero-indexed. For models with a battery, `battery = p[2] & 0x7f`. For temperature, bit 7 of the integer byte indicates positive at 1 and negative at 0. The magnitude is `float64(integerByte & 0x7f) + float64(fractionByte & 0x0f)/10`. If bit 7 of the humidity byte is set, convert temperature to Celsius with `(temp - 32) / 1.8`. Humidity is `hum = humidityByte & 0x7f`.

### Bot / Button S

- `enc` is `2*b(0,7)+b(1,4)`, corresponding in order to `no encryption`, `encryption algorithm 1 (the same as the Bot)`, `encryption algorithm 2`, and `encryption algorithm 3`. Both models have `battery`.

### Additional Bot S fields

- `mode` uses `b(1,7)`: `one state mode` / `on/off state mode`.
- `state` uses `b(1,6)`: `on` / `off`.
- `commit_flag` uses `b(1,4)`: `service data no data update` / `service data has data update`.
- `group` lists enabled groups `A,B,C,D` in order, corresponding to bits 0–3 of `p[1]`.
- `sync_utc` uses `b(2,7)`: `no need to synchronize` / `the Device has passed a time synchronization cycle (10 days by default) and requires a time synchronization`.

### Meter TH S

- `group` is the same as Bot.
- `battery` uses the common formula.
- `alert.temp` uses `(p[3]>>6)&3`: `no alert`, `low temp alert`, `high temp alert`, and `temp alert`.
- `alert.hum` uses `(p[3]>>4)&3`: `no alert`, `low humidity alert`, `high humidity alert`, and `humidity alert`. Temperature fraction, temperature integer, and humidity bytes are `p[3], p[4], p[5]`.

### Outdoor Meter S / M

- S carries `battery`. M carries `sequence_num=p[6]`, with temperature fraction, temperature integer, and humidity in `p[8], p[9], p[10]`.

### Contact Sensor S

- `enc` uses `b(0,7)`: `No encryption` / `With encryption, encryption method 1`.
- `scope_tested` and `state.PIR` both use `b(1,7)`. The former is `Not tested` / `Tested`, and the latter is `No one moves` / `Someone is moving`.
- `state.HAL` uses `(p[3]>>1)&3`: `door close`, `door open`, `timeout not close`, and `undefined`.
- `latest_trigger.PIR=be(4:6)+65536*b(3,7)` and `latest_trigger.HAL=be(6:8)+65536*b(3,6)`. Convert `0x1ffff` to `-1` for either value.
- `battery` uses the common formula.
- `light_level` uses `b(3,0)`: `dark` / `light`.
- `act_counter.entrances=p[8]>>6`、`act_counter.go_out=(p[8]>>3)&3`、`act_counter.button_push=p[8]&7`。

### Smart Lock S / M

- S carries `battery`. In M, `sequence_num=p[6]`, `lock_info.calibrated` is boolean `b(7,7)`, `lock_info.update_source` uses `b(7,3)` for `primary_lock` / `secondary_lock`, and `lock_info.status.lock` uses `(p[7]>>4)&7` with the [enum states](metrics.md#enum-states).
- `lock_info.status.door` uses `b(7,2)`: `closed` / `opened`.
- `config.double_lock_mode` and `config.unclosed_door_timeout_alarm` are boolean `b(8,7)` and `b(8,6)`. `config.pause_automatic_locking` uses `b(8,1)`: `inactived` / `activated`.

### Keypad Touch S

- `battery` uses the common formula.

### Curtain / Curtain 3 S

- Curtain `allow_connection` is boolean `b(1,7)`. Curtain 3 uses that bit for `direction`: `left` / `right`. Both use `b(1,6)` for `calibration`: `not calibrated` / `calibrated`.
- `battery` uses the common formula.
- `movement` uses `b(3,7)`: `stationary` / `movement`.
- `position=p[3]&0x7f`、`light_level=p[4]>>4`、`device_chain=p[4]&0x0f`。

### Ceiling Light M

- `sequence_num=p[6]`, `level=p[7]&0x7f`, `color_temp=be(8:10)`, and `channel=1+b(10,0)`. `status` and `small_status` are boolean `b(10,7)` and `b(10,6)`.

### Motion Sensor S

- `scope_test` uses `b(1,7)`: `Not tested` / `Tested`. `PIR` uses **`b(1,6)`**: `No one moves` / `Someone is moving`.
- `battery` uses the common formula.
- `latest=be(3:5)+65536*b(5,7)`。
- `LED_state` and `IOT_state` are boolean `b(5,5)` and `b(5,4)`.
- `sensing_distance` uses `(p[5]>>2)&3`: `Long`, `Middle`, `Short`, and `Reserve`.
- `light_intensity` uses `p[5]&3`: `Reserve`, `dark`, `bright`, and `Reserve`.

### Hub Mini M

- Store `latest_time=be(8:13)` as `uint64`.

### Hub 2 M

- `sequence_num=p[11]` and `light_level=p[12]&0x0f`. Temperature fraction, temperature integer, and humidity bytes are `p[13], p[14], p[15]`.

### Meter Plus S

- Uses the same fields as Meter TH S.

### Meter Pro / Meter Pro CO2 S / M

- S carries `battery`. In M, temperature fraction, temperature integer, and humidity bytes are `p[8], p[9], p[10]`. CO2 is `co2=be(13:15)` in ppm.

### Humidifier S

- `on` is true when `p[1] != 0`.
- `mode` is `auto` for `0x80` or `0xe4` in `p[4]`, `low`, `medium`, or `high` for 101–103, `target` for 1–100, and `Undefined` otherwise.
- `target_humidity` is `p[4]` in `target` mode and 0 otherwise. This model has no battery.

### Color Bulb M

- `sequence_num=p[6]`, `on=b(7,7)`, `level=p[7]&0x7f`, and `delay=b(8,7)`. `network` maps `(p[8]>>4)&7` to `wifi connecting`, `iot connecting`, `iot connected`, or `Undefined` for other values. `preset=b(8,3)`. `light_state` maps `p[8]&7` values 1–3 to `white`, `color`, and `dynamic`, with `Undefined` for other values. `bad_rssi=b(9,7)`, `dynamic_rate=p[9]&0x7f`, and `loop_index=p[10]>>2`.

### LED Strip Light M

- `sequence_num`, `on`, `level`, `delay`, and `network` use the same fields as Color Bulb.
- `mode` maps `p[8]&0x0f` values 2–5 to `color`, `scene`, `music`, and `controller`, with `Undefined` for other values. The decoder omits color slots and fault codes.

### Plug Mini (US / JP) M

- `sequence_num=p[6]`, `on` is true when `p[7] == 0x80`, `delay=b(8,0)`, `timer=b(8,1)`, `synced_utc=b(8,2)`, `wifi_rssi=-p[9]`, `overload=b(10,7)`, and `power=(be(10:12)&0x7fff)/10`. The specification gives no units, so the RSSI sign and power conversion to watts provisionally follow pySwitchbot.

### Lock Pro M

- `sequence_num=p[6]`, `calibrated=b(7,7)`, `lock` uses `(p[7]>>3)&0x0f` with the [enum states](metrics.md#enum-states), `door_open=b(8,4)`, `auto_lock_paused=b(8,3)`, `battery=p[9]&0x7f`, `charging=b(9,7)`, `double_lock_mode=b(10,7)`, `unclosed_door_alarm=b(11,7)`, and `unlocked_alarm=b(11,6)`.

### Blind Tilt S / M

- S carries `battery`. In M, `sequence_num=p[6]`, `calibrated=b(7,0)`, and `movement` uses `b(8,7)`: `stationary` / `movement`. `tilt=p[8]&0x7f` (0 closed down, 50 open, 100 closed up) and `light_level=p[9]>>4`.

Added models from Meter Plus onward follow the published specification and have yet to be verified against hardware advertisements. For M, byte 0 is the byte immediately after the Company ID.

Each model uses a typed struct. Where M and S supply separate values, the struct tracks which parts have been received. Absence is represented by nil or an explicit presence flag. Zero and false are valid values. JSON includes available values. A present but empty `group` is `[]`. The decoder returns a result before the Store applies it, so invalid inputs leave no partial writes. Sequence numbers are stored as values without influencing deduplication or timestamps.

## Device Store

- The exporter checks a normalized MAC against `nametable.json` before processing. A one-shot `scan` does not require registration by default. A notification with a supported AD type and ID creates MAC state. JSON for an undetermined model uses `type=0`, `typeStr="Undefined"`, and `data={}`. When RSSI or update time is missing, the CLI outputs `-999` or `-1`, respectively.
- A valid S field with a known ID establishes the model regardless of whether it has a decoder. An initial unknown ID can appear as its numeric value and `Undefined` in CLI output. Unknown or short inputs leave an established model unchanged. Switching to a different known model clears old decoded readings. Curtain 3 IDs `[` and `{` count as one model.
- If M arrives first, buffer it by MAC in arrival order. When valid S establishes the model, apply unexpired M entries in order and remove processed entries. In a single notification, process S and buffered M before the new M field. Release the cache if the model has no decoder. Validate M length once the model is known.
- The default M cache TTL is 30 seconds. Entries expire at `now >= receivedAt + TTL` and are evicted during advertisement processing and by the one-second application timer. Initial limits are eight entries per MAC, 256 overall, and 255 bytes per payload. Evict oldest entries when adding beyond the limit and rate-limit eviction logs. The Store serializes updates from the timer and reception events. Decoded data does not expire under this TTL.
- Accepted fields advance `UpdatedAt` using their original reception time. Replaying the cache never moves it backward. Identification-only S fields such as Hub 2, RSSI alone, and unhandled M fields leave measurement time unchanged. This intentionally differs from Python, which updated the time even in no-op decode branches.
- Keep the latest measured RSSI for the target MAC during a scan. The backend can supply RSSI seen in the same window before a supported AD field arrives. Python mainly updated RSSI while processing S. Go can also update it on M or RSSI-only notifications. Notifications without RSSI leave the last value intact.
- The Store retains working state across scans within the process. A successful scan window publishes a copy of the values. A failed window keeps the previous snapshot. Valid values received before failure can be published at the next success with their original timestamps. Missing devices and disconnections do not remove recorded values.
