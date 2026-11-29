# Development guide

Run the commands from the repository root. Builds require the Go version in [go.mod](https://github.com/Surigoma/SwitchBotExporter/blob/main/go.mod) and Task. See [Execution paths and packages](../SPEC/README.md#execution-paths-and-packages) to navigate the code.

## Development commands

```sh
task test
task lint
go test -race ./...
task build
task build-linux ARCH=amd64
```

`task test` runs Go tests. `task lint` checks for `gofmt` changes and runs `go vet`. Run the race detector on a supported development host. See [Builds and releases](release.md) for supported Linux targets and archive formats.

## Profile CPU usage

To profile CPU use on hardware, build with `-tags pprof` and start the exporter with `SWITCHBOT_PPROF=127.0.0.1:6060`. `net/http/pprof` serves profiles on that address. Capture a profile with `curl -o cpu.pb.gz 'http://127.0.0.1:6060/debug/pprof/profile?seconds=120'` and read it locally with `go tool pprof -top -cum cpu.pb.gz`. Release builds omit this feature. See the [load breakdown](../records/stream.md#load-breakdown) for example measurements from the reference hardware.

## Add a device model

1. Put the decoder in `internal/models/<model>/` with any model-specific series conversion. See the [Meter TH implementation](https://github.com/Surigoma/SwitchBotExporter/tree/main/internal/models/meterth/) for an example.
2. Register the model ID, name, required payload length, decoder, and published metric prefix in the [model registry](https://github.com/Surigoma/SwitchBotExporter/blob/main/internal/models/registry.go).
3. Update the [decode specification](../SPEC/protocol.md) and [metrics table](../SPEC/metrics.md), then test minimum lengths, boundary values, and compatibility.

## Verify changes

Check the [validation items](../SPEC/validation.md#validation-items) relevant to your changes. The [synthetic fixtures](https://github.com/Surigoma/SwitchBotExporter/blob/main/testdata/advertisements/README.md) document the inputs and expected values for advertisement compatibility tests. [Testing the BLE PoC](ble-poc.md) covers mock BlueZ tests and capturing data on a Raspberry Pi.
