# SwitchBot Exporter documentation

If you are new to the exporter, start with the [quickstart](../README.md). You can also read it on the [English documentation site](https://surigoma.github.io/SwitchBotExporter/en/).

| Section | Topics | Start here |
| --- | --- | --- |
| Guides | Operations, development, BLE testing, builds and releases | [Guides](guides/README.md) |
| Specification | CLI, BLE reception, model decoding, Prometheus output, validation and acceptance | [Overview](../SPEC.md) · [Detailed specification and architecture](SPEC/README.md) |
| Verification records | BLE PoC, Python compatibility, comparison of reception strategies | [Verification records](records/README.md) |

See the [changelog](../CHANGELOG.md) for changes by version.

## Where to put documentation

| Location | Content |
| --- | --- |
| `README.md` | Quickstart from installation to checking metrics |
| `SPEC.md` | Feature overview and links to the detailed specification |
| `docs/SPEC/` | Implementation and compatibility details |
| `docs/guides/` | Procedures |
| `docs/records/` | Verification results and rationale |

Use relative Markdown paths for links between documents. Use absolute URLs such as `https://github.com/Surigoma/SwitchBotExporter/blob/main/...` for source code and configuration files so those links also work on the site. Keep the English files under `en/` at the same relative paths as their Japanese counterparts. See [Publish the documentation site](guides/release.md#publish-the-documentation-site) for site configuration and deployment.
