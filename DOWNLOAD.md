# mymo ダウンロードガイド

**Powered by [k1LoW/mo](https://github.com/k1LoW/mo)**

[Ken'ichiro Oyama (k1LoW)](https://github.com/k1LoW) さんと mo のコントリビューターの皆さんに感謝します。mymo の描画・検索・ライブプレビューには mo を、アイコンには [mo のロゴ](LICENSE-mo) を使用しています。mymo は syumai が [MyGo](https://github.com/egoist/mygo) でデスクトップ向けにパッケージした非公式アプリです。

[GitHub Releases を開く](https://github.com/syumai/mymo/releases) · [本家 mo を入手する](https://github.com/k1LoW/mo/releases)

リリースは手動公開です。private リポジトリにアクセスできるアカウントでサインインしてください。

| OS | Intel / AMD 64 ビット | ARM 64 ビット |
| --- | --- | --- |
| macOS | amd64.dmg | arm64.dmg |
| Windows | setup の amd64.exe | setup の arm64.exe |
| Linux | amd64.deb / x86_64.rpm / amd64.tar.gz | arm64.deb / aarch64.rpm / arm64.tar.gz |

- macOS では CPU 名が付いていない Universal DMG も両方の Mac に対応します。DMG を開き mymo.app をアプリケーションにコピーしてください。現在はアドホック署名で Apple の公証は取得していません。
- Windows では WebView2 Runtime を使用します。現時点のインストーラーは未署名です。
- Linux では GTK 3 と WebKitGTK 4.1 を使用します。パッケージ形式が合わない場合は tar.gz を展開し、同梱のファイルを一緒に配置してください。

配布ファイルの検証には同じリリースの SHA256SUMS を使用できます。アプリの Help メニューから mo のバージョンとライセンスを確認できます。
