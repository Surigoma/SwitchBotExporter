# Linux ビルドと GitHub リリース

Linux 版のビルドと、GitHub での公開・再添付の手順です。ビルド環境には [go.mod](https://github.com/Surigoma/SwitchBotExporter/blob/main/go.mod) が指定する Go と Task が必要です。

## 配布形式

[Taskfile](https://github.com/Surigoma/SwitchBotExporter/blob/main/Taskfile.yml) と [共通ビルドスクリプト](https://github.com/Surigoma/SwitchBotExporter/blob/main/scripts/build-linux.sh) で Linux 版をビルドする。配布バイナリは CGO を無効にし、CPU と ELF のビット幅、Go のターゲット設定、共有ライブラリ依存の有無を検証する。実行時には BlueZ、system D-Bus、利用できる Bluetooth アダプターが必要。

| 配布対象 | ビルドコマンド | `dist/` 以下のバイナリ |
| --- | --- | --- |
| Linux x86-64 | `task build-linux ARCH=amd64` | `switchbot-exporter-linux-amd64` |
| Linux AArch64（64 ビット） | `task build-linux ARCH=arm64` | `switchbot-exporter-linux-arm64` |
| Linux ARMv7（32 ビット） | `task build-linux ARCH=arm ARM_VERSION=7` | `switchbot-exporter-linux-armv7` |
| Linux ARMv6（Pi Zero W など） | `task build-armv6` | `switchbot-exporter-linux-armv6` |

それ以外のアーキテクチャは `go tool dist list` で対象の `linux/<arch>` を調べ、`task build-linux ARCH=<arch>` でソースからビルドする。例えば `task build-linux ARCH=riscv64`。32 ビット ARM の `ARM_VERSION` の既定値は `7`。ビルド後の実行条件はディストリビューションの BlueZ と D-Bus 設定に依存する。

## CI と更新 PR

- Pull Request または手動実行で CI が起動します。テスト、race detector、lint、模擬 BlueZ、配布対象 4 種類の Linux クロスビルドが実行され、成功時は `switchbot-exporter-linux` アーティファクトからバイナリを取得できます。[CI ワークフロー](https://github.com/Surigoma/SwitchBotExporter/blob/main/.github/workflows/ci.yml)
- [Dependabot](https://github.com/Surigoma/SwitchBotExporter/blob/main/.github/dependabot.yml) は Go モジュールと GitHub Actions を毎週確認する。更新 PR は通常の必須 CI を通す。
- `main` 向けの PR では最新の変更に対する `Test and build` の成功を確認してください。force push とブランチ削除については GitHub の保護ルールを参照してください。[保護ルール](https://github.com/Surigoma/SwitchBotExporter/rules/28284595)

## リリースを公開する

1. `main` に変更を取り込むと、[Release Please](https://github.com/Surigoma/SwitchBotExporter/blob/main/.github/workflows/release.yml) が Conventional Commits から変更履歴と次の版をまとめる。Squash merge で取り込む場合は、対象の PR タイトルを `feat:`、`fix:` などの形式にする。
2. リリース PR に **Approve workflows to run** が表示されたら、書き込み権限のある利用者が実行を承認する。リリース PR の必須 CI が成功してからマージする。[GitHub のワークフローの起動条件](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow#triggering-a-workflow-from-a-workflow)
3. **Release** ワークフローがタグとドラフト Release を作成する。タグをチェックアウトして配布対象それぞれをビルド・検証し、アーキテクチャごとの `.tar.gz`（バイナリと `LICENSE`）と共通の `SHA256SUMS` を添付する。
4. タグ、変更履歴、アーカイブ 4 件、`SHA256SUMS` を確認して公開する。初回の公開条件は [検証・受入条件](../SPEC/validation.md#初期リリースの受入条件) を参照する。[Releases](https://github.com/Surigoma/SwitchBotExporter/releases) · [GitHub のリリース管理](https://docs.github.com/en/repositories/releasing-projects-on-github/managing-releases-in-a-repository)

初回バージョンは [Release Please 設定](https://github.com/Surigoma/SwitchBotExporter/blob/main/release-please-config.json) の `0.1.0`。以降は [マニフェスト](https://github.com/Surigoma/SwitchBotExporter/blob/main/.release-please-manifest.json) とマージ済みの Conventional Commits を使って次の版を算出する。Release Please はリポジトリの標準 `GITHUB_TOKEN` を使用する。

## 失敗したパッケージを作り直す

タグとドラフトは作成されたが添付に失敗した場合は、Actions の **Release** を `main` から手動実行して、対象タグを `release_tag` に指定する。`v0.1.0` のようなタグを指定すると、そのタグの内容で再ビルドし、検証後に同名の配布ファイルを既存ドラフトへ再添付する。空欄では選択したコミットをパッケージし、Actions アーティファクトに保存する。

## ドキュメントサイトを公開する

[Pages ワークフロー](https://github.com/Surigoma/SwitchBotExporter/blob/main/.github/workflows/pages.yml) は Jekyll と Just the Docs で [日本語版](https://surigoma.github.io/SwitchBotExporter/) と [英語版](https://surigoma.github.io/SwitchBotExporter/en/) をビルドする。テーマ・配色設定と `CHANGELOG.md` は両言語で共有する。

- Pull Request では対象ファイルの変更時に両言語をビルドし、`main` への push または手動実行で公開する。
- 言語切り替えが対応ページに移動できるように、英訳は `en/` 配下の同じ相対パスに置く。ナビゲーションの表示名・親ページ・順序は `_config.yml` と `en/_config.yml` の `defaults` に設定する。Markdown に Front Matter は不要。
- 初回だけ、リポジトリの **Settings → Pages → Build and deployment → Source** を **GitHub Actions** にする。
