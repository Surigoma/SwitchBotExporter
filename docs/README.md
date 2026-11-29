# SwitchBot Exporter のドキュメント

初めて使う場合は [クイックスタート](../README.md) から始めてください。同じ内容は [ドキュメントサイト](https://surigoma.github.io/SwitchBotExporter/) でも閲覧できます。

| 分類 | 内容 | 入口 |
| --- | --- | --- |
| 手順 | 運用、開発、BLE の検証、ビルドとリリース | [手順の一覧](guides/README.md) |
| 仕様 | CLI、BLE 受信、機種別デコード、Prometheus 出力、検証・受入条件 | [上位仕様](../SPEC.md) · [詳細仕様と実装構成](SPEC/README.md) |
| 検証記録 | BLE PoC、Python 版との互換性、常駐受信方式の比較 | [検証記録の一覧](records/README.md) |

バージョンごとの変更は [変更履歴](../CHANGELOG.md) を参照してください。

## 文書の置き場所

| 配置 | 書く内容 |
| --- | --- |
| `README.md` | 導入からメトリクス確認までのクイックスタート |
| `SPEC.md` | 機能要件の要約と詳細仕様への入口 |
| `docs/SPEC/` | 実装と互換性の詳細仕様 |
| `docs/guides/` | 作業手順 |
| `docs/records/` | 実施した検証の結果と判断の根拠 |

文書間のリンクは Markdown ファイルへの相対パスで書きます。ソースコードや設定ファイルなど Markdown 以外へのリンクは、ドキュメントサイトでも辿れるように `https://github.com/Surigoma/SwitchBotExporter/blob/main/...` の絶対 URL で書きます。サイトの構成と公開手順は [ドキュメントサイトの公開](guides/release.md#ドキュメントサイトを公開する) を参照してください。
