# BLE reception and scan control

Both one-shot scans and service mode use normalized notifications from BlueZ D-Bus. See [BLE PoC results](../records/ble-poc.md) for why this backend was selected.

## Scan backend contract

```go
type ScanFunc func(context.Context, string, string, time.Duration, func(ble.Observation) error) error

type Advertisement struct {
    MAC        string
    RSSI       *int16
    ReceivedAt time.Time
    Fields     []ADField
}

type ADField struct {
    Type    uint8
    ID      uint16
    Payload []byte
}
```

The string arguments to `ScanFunc` are the adapter name and an optional target MAC. `ble.Observation` holds a normalized `protocol.Advertisement` and UUID or Company ID payloads for `scan --raw`. A scan invokes callbacks serially and passes independent copies of payloads. `RSSI=nil` means RSSI is unavailable. `ReceivedAt` is when the notification was received. BlueZ can deliver fields together or in separate notifications. Events with empty `Fields` can update RSSI. If the callback reports a write error on standard output, the scan stops and the one-shot CLI returns exit code 1.

## BlueZ D-Bus

1. Open a dedicated system bus connection. Watch for disconnection and for `NameOwnerChanged` events for `org.bluez`. Match BlueZ notifications against the current owner and target objects.
2. Subscribe to `ObjectManager.InterfacesAdded`, `InterfacesRemoved`, and `Properties.PropertiesChanged`. The table below defines the `PropertiesChanged` subscription scope. Use `GetManagedObjects` to find the requested `Adapter1`, confirm `Powered=true`, and map its `Device1` objects using `Address` and `Adapter`. Exclude advertisements and RSSI from this initial snapshot.
3. Set the target adapter's `SetDiscoveryFilter` to `Transport="le"` and `DuplicateData=true`, then call `StartDiscovery`. Subscribe before sending the start request. Buffer notifications received from the start request until its response and process them in arrival order on success. Discard them if start fails. Because BlueZ discovery sessions are shared, the app also filters notifications by adapter and target MAC.
4. During the scan, normalize `Device1` values from `InterfacesAdded` and properties actually sent in `PropertiesChanged`. Leave omitted AD fields unset. Resolve unknown paths by fetching `Address` and `Adapter`, and exclude those responses from new payloads. Remove deleted or invalidated properties from the path map and RSSI cache.
5. At the end of the reception window, stop accepting notifications, release the scan's session with `StopDiscovery`, and close the dedicated connection. Closing the connection releases its session even if the start or stop response remains unknown. The next attempt starts again with subscriptions and object discovery. D-Bus connection setup, calls, and cleanup each have a deadline, initially 3 seconds. Cleanup runs with its own bounded context after scan cancellation. Use notification receipt time to enforce the end of the window and discard later notifications.

### `PropertiesChanged` subscription scope

| Condition | Subscription scope |
| --- | --- |
| Name table contains 1–64 entries | The adapter path and device paths for registered MACs, such as `/org/bluez/hci0/dev_00_11_22_33_44_55`. D-Bus filters out `PropertiesChanged` from other devices. |
| No name table or 65+ entries | The adapter and all its devices |

### Notification queue and failure conditions

Notifications enter a FIFO queue with a capacity of 256. A notification arriving at capacity causes a reception error and fails the scan. The scan also fails if the adapter powers off or is removed, the BlueZ owner changes, or the connection closes.

See the API references for [BlueZ Adapter1](https://github.com/bluez/bluez/blob/master/doc/org.bluez.Adapter.rst), [BlueZ Device1](https://github.com/bluez/bluez/blob/master/doc/org.bluez.Device.rst), [D-Bus ObjectManager and Properties](https://dbus.freedesktop.org/doc/dbus-specification.html), and [godbus/dbus/v5](https://pkg.go.dev/github.com/godbus/dbus/v5).

## Payload normalization

| AD type | Leading bytes accepted by Python | Numeric ID | BlueZ dictionary key |
| --- | --- | --- | --- |
| `0x16` | `3d fd` | `0xfd3d` | `0000fd3d-0000-1000-8000-00805f9b34fb` |
| `0x16` | `00 0d` | `0x0d00` | `00000d00-0000-1000-8000-00805f9b34fb` |
| `0xff` | `69 09` | `0x0969` | Company ID `0x0969` |
| `0xff` | `59 00` | `0x0059` | Company ID `0x0059` |

Interpret the two raw AD identifier bytes as a little-endian `ID`. BlueZ uses UUID strings for `ServiceData` keys and uint16 values for `ManufacturerData` keys. Pass the dictionary value directly as `Payload`, including the first six bytes of the Manufacturer Data value. The HCI comparison verified `fd3d` and `0969`. Synthetic inputs verified `0d00` and `0059`. See the [hardware observations](../records/ble-poc.md#hardware-observations).

Process Service Data before Manufacturer Data within a notification. If more than one ID matches the same AD type, follow the table order. Preserve arrival order across notifications.

## Scheduling and recovery

- The exporter starts its first scan after the HTTP listener is ready. The default start interval is 10 seconds and reception lasts 5 seconds after a successful start. Scheduled starts are relative to the first scan. Starts that pass during a scan or backoff are skipped. Attempts remain serial even if start or stop takes longer than expected.
- Disconnection, a missing or powered-off adapter, start or stop failures, and reception queue overflow fail the scan window. The next attempt must satisfy the scan interval and wait 1, 2, 4, 8, 16, 32, or 60 seconds after failure. Later waits stay at 60 seconds. A successful window resets the failure count.
- Discard invalid dictionary values or payloads. Log invalid dictionaries at debug level and log decoding warnings at most once per second during a scan. A scan with zero detections succeeds if start, reception, and stop complete normally.
- After D-Bus disconnects, rebuild the connection, subscriptions, and path map. HTTP remains responsive during reconnect. Retries continue while the adapter stays off. Shutdown cancels new scans and backoff waits and waits for active scan cleanup before stopping HTTP.
