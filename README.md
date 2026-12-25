<img src="resources/icon.png" width="92" alt="mymo">

# mymo

**[k1LoW/mo](https://github.com/k1LoW/mo) をデスクトップで使うための非公式 Markdown ビュワーです。**

Markdown の描画、検索、目次、ファイルの監視とライブプレビューは、[Ken'ichiro Oyama (k1LoW)](https://github.com/k1LoW) さんとコントリビューターの皆さんが開発した **mo** をそのまま利用しています。素晴らしいビュワーと、再利用できる形で公開されているコードとロゴに感謝します。

mymo は [MyGo](https://github.com/egoist/mygo) でウィンドウ、ファイル選択、OS の関連付けと配布パッケージを追加します。mo の公式配布物ではありません。ブラウザや CLI で使う場合は [本家 mo の README](https://github.com/k1LoW/mo#readme) をご覧ください。

[ダウンロードガイド](DOWNLOAD.md) · [GitHub Releases](https://github.com/syumai/mymo/releases) · [本家 mo](https://github.com/k1LoW/mo)

![mymo で Markdown を表示した様子](docs/preview.png)

## 使い方

- ファイルをウィンドウにドロップするか、⌘O（Windows・Linux は Ctrl+O）で複数のファイルを選べます。
- 外部エディタで保存すると表示が更新されます。ファイルを閉じる操作で元のファイルは削除されません。
- Help メニューから mo のバージョン、本家リポジトリ、同梱ライセンスを確認できます。

閲覧に mo、Go、Node.js のインストールは不要です。mo のハンドラーをアプリ内の専用 URL から呼び出し、TCP ポートを開きません。mo と同様に、文書中のリモート画像を読み込む場合があり、相対リンクからローカルファイルを開けます。信頼できる文書で使用してください。

## 開発

Go 1.27.3 以上、Node.js 24 以降、pnpm 10、make を用意してください。初回ビルドにはネットワーク接続が必要です。

```sh
make prepare
go run . docs/reading.md
make test
make smoke
```

`make smoke` は実際の WebView を開き、一時ファイルの表示、相対リンク、保存時の自動更新を検証します。Linux では GTK 3 と WebKitGTK 4.1 が必要です。Windows で make を使わない場合は `node scripts/prepare.mjs` のあとに `go run .` を実行してください。

## mo への追従

- バージョンとチェックサムはルートの `go.mod` と `go.sum` で管理します。Dependabot が mo を毎日確認し、単独の PR で更新します。他の Go モジュールは通常の更新に 7 日の待機期間を設け、GitHub Actions は週次で確認します。
- `make prepare` が Go のモジュールキャッシュから `.build/mo` にコピーし、ビルド用の `go.work` を生成します。mo のフロントエンドは本家の pnpm ロックファイルを固定してビルドします。
- `upstream/` は mo の internal パッケージを利用するためのローカル専用アダプターと、起動画面、ファイル選択ボタン、ドロップ処理の差し替えだけを含みます。本家へのパッチ適用やソースの同期は不要です。内部 API やファイル構成が変わった場合はこの境界を見直します。
- 更新後は `make test smoke` を実行します。ロゴが変更された場合は macOS で `make icon` を実行し、アイコンと [原著作権表示](LICENSE-mo) を確認してください。

## パッケージと手動リリース

macOS で `make package` を実行すると Universal DMG ができます。全 OS をまとめてビルドする場合は NSIS（`brew install makensis`）を用意し、`make packages` を実行します。`dist/assets/` に 11 個の配布ファイルと SHA256SUMS をまとめます。配布ページは `dist/index.html` から開けます。

GitHub Actions の設定は `automation/` に用意しています。CI を有効にするには、ワークフローを変更できる権限でこの 2 ファイルを `.github/workflows/` に移動してください。Test は main と PR で 3 OS の動作と全ターゲットのビルドを確認します。

リリースはメンテナーがバージョンを決めて開始します。通常の依存更新や main へのマージではリリースしません。リリース対象のコミットに `vX.Y.Z` 形式のタグを付け、タグを push すると、Release ワークフローがテストと全ビルドを実行し、GoReleaser で GitHub Release の下書きを作ります。内容と署名を確認してから手動で公開してください。ローカルから下書きを作る場合は、そのタグ上で GoReleaser v2 と GITHUB_TOKEN を用意し、ワークフローとの重複を避けて `make release` を実行します。

## ライセンス

mymo は [MIT](LICENSE) です。アイコンは [mo のオリジナルロゴ](https://github.com/k1LoW/mo/blob/main/images/logo.svg) の形と色を保ち、デスクトップ用の背景を加えています。mo のコードとロゴは [MIT](LICENSE-mo) です。Copyright © 2026 Ken'ichiro Oyama. MyGo とその他の依存ライブラリのライセンスは配布物の notices ディレクトリに同梱します。
