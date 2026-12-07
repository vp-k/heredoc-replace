# heredoc-replace

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Português (Brasil)](README.pt-BR.md)

**Codex や Claude Code が heredoc でファイルを書き込む場面に使える編集 CLI です。** UTF-8 のリクエストをファイルまたは標準入力で渡し、シェルの特殊文字をそのまま扱えます。元の行と完全に一致する箇所だけを変更できます。Windows、macOS、Linux で単一の実行ファイルとして動作します。

[インストール](#インストール) · [実行できるデモ](examples/demo/) · [エージェント連携](#エージェントとの連携) · [不具合報告](https://github.com/vp-k/heredoc-replace/issues/new?template=bug.yml)

<img src="docs/assets/demo-en.png" alt="heredoc-replace: write, patch, undo" width="960">

| 操作 | 内容 |
| --- | --- |
| `write` | 新規ファイルを作成します。`--overwrite` で内容全体を置き換えます。 |
| `patch` | 元の行と完全に一致した箇所を置き換えます。 |
| `undo` | 同じファイルへの直前の書き込みを取り消します。 |

300 行以上のファイルで 1〜2 行を変更する 24 件の試験では、公開 BPE で数えた `patch` のリクエストとレスポンスのトークン数は、同じ結果を得る heredoc の全体書き換えに対して最大 **14.47%** でした。 [測定方法と結果](tools/tokens/)

## インストール

**Homebrew（macOS・Linux）**

```sh
brew install vp-k/tap/heredoc-replace
```

**Scoop（Windows）**

```powershell
scoop bucket add heredoc-replace https://github.com/vp-k/heredoc-replace
scoop install heredoc-replace/heredoc-replace
```

**npm（Node.js 18 以降）**

```sh
npm install -g heredoc-replace
```

手動でインストールする場合は、OS と CPU に合うアーカイブと `SHA256SUMS` を取得します。ハッシュを照合してから展開し、実行ファイルを PATH に追加します。`heredoc-replace --version` で確認できます。ソースからビルドする場合は Go 1.25.5 を使用します。 [GitHub Releases](https://github.com/vp-k/heredoc-replace/releases) · [ソースからのビルド手順](README.md#build-from-source)

## 初めての編集

`settings.txt` に `timeout=30` が二つある場合も、`[worker]` をアンカーに含めればそのセクションだけを変更できます。UTF-8 で `patch.request` に保存し、対象ファイルのあるプロジェクト内で実行します。

```text
@@@ OLD 2a0f91c8
[worker]
timeout=30
@@@ NEW 2a0f91c8
[worker]
timeout=60
@@@ DONE 2a0f91c8
@@@ END 2a0f91c8 ✓
```

```text
heredoc-replace patch settings.txt --input patch.request --agent
heredoc-replace undo settings.txt --agent
```

デモでは一時プロジェクトで `write → patch → undo` を確認できます。 [Bash・PowerShell のデモ](examples/demo/) · [入力形式](docs/02_input_format_v1.md)

## エージェントとの連携

`--agent` は書き込みの有無、構文チェック、次の操作を JSON 1 行で返します。`OLD` には空白とタブを含めて元の行をそのまま記載します。`next_action=inspect-file` または応答なしの場合は、操作を判断する前に対象を読み直します。`undo` は書き込み時と同じルート、ユーザー、状態ディレクトリで実行します。

```json
{"status":"ok","command":"patch","path":"settings.txt","written":"yes","change":"modified","removed":1,"added":1,"check":"skipped","exit_code":0,"next_action":"done"}
```

[エージェント連携ガイド](docs/06_agent_integration_v1.md)

## 互換性と検証

UTF-8 テキストの BOM と改行を保持します。ファイルと状態ディレクトリには、ローカル NTFS、ローカル APFS・HFS+、ext2〜4・XFS・Btrfs・tmpfs のうち OS に対応するボリュームを使用します。

Windows、Linux、macOS で基本テストと長時間テストを通過しました。Windows AMD64 の確認済み最小環境は、ローカル NTFS を使う Windows 10 22H2 ビルド 19045 です。Codex と Claude Code はそれぞれ 4 件の CLI 編集課題を完了しました。 [環境別の検証結果](docs/10_release_verification_2026-12-05.md) · [Codex・Claude Code の評価](docs/08_agent_evaluation_2026-12-05.md)

## ライセンス

[MIT](LICENSE) · [golang.org/x/sys のライセンス](third_party/x-sys-LICENSE)
