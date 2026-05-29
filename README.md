# go_PureClipImg

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platform](https://img.shields.io/badge/Platform-Windows-0078D6?logo=windows&logoColor=white)](#動作環境)
[![Release](https://img.shields.io/github/v/release/kznagamori/go_pureclipimg?sort=semver)](https://github.com/kznagamori/go_pureclipimg/releases)

Google Chrome の「画像をコピー」でクリップボードに入る URL や HTML などの非画像形式を取り除き、画像形式だけを残す Windows 用 CLI ツールです。

## 概要

Google Chrome で画像を右クリックして「画像をコピー」すると、クリップボードには画像データだけでなく、画像 URL・HTML・プレーンテキストなど複数の形式が同時に保存されます。貼り付け先のアプリケーションによっては画像ではなく URL やテキストを優先して貼り付けてしまうため、意図した画像が貼り付けられないことがあります。

`go_PureClipImg` はクリップボードの内容を **画像形式のみ** に正規化し、非画像形式を取り除くことで、貼り付け先に画像を確実に貼り付けられるようにします。常駐せず、実行した瞬間に処理を行って終了するワンショットツールです。

## 特長

- クリップボードから URL・HTML・テキストなどの非画像形式を削除し、画像形式だけを残します。
- `CF_DIB` / `CF_DIBV5` / 登録済みフォーマット `PNG` に対応し、貼り付け互換性を高めます。
- 常駐しないワンショット実行のため、ショートカットキー・ランチャー・スクリプトなどから手軽に呼び出せます。
- 画像が存在しない場合はクリップボードを変更しません。

## 動作環境

- Windows 10 / Windows 11
- Google Chrome の「画像をコピー」で作成されるクリップボード形式に対応

> [!NOTE]
> 初期版では Windows ネイティブのクリップボード API を直接利用しています。Linux / macOS は対象外です。

## インストール

[Releases](https://github.com/kznagamori/go_pureclipimg/releases) ページから最新の ZIP をダウンロードし、`go_PureClipImg.exe` を任意のフォルダーに展開してください。

ソースからビルドする場合は [ビルド](#ビルド) を参照してください。

## 使い方

1. Google Chrome で Web ページ上の画像を右クリックします。
2. 「画像をコピー」を選択します。
3. `go_PureClipImg.exe` を実行します。
4. 画像貼り付けに対応したアプリへ貼り付けます。

```powershell
go_PureClipImg.exe
```

### 出力メッセージ

| 状態 | 出力先 | メッセージ | 終了コード |
| --- | --- | --- | --- |
| 画像のみへ正規化した | stdout | `clipboard image data normalized` | `0` |
| 画像が存在しなかった | stdout | `no image data found` | `0` |
| クリップボードアクセスなどに失敗した | stderr | エラー理由 | `1` |

## ビルド

```powershell
go test ./...
go build -trimpath -ldflags="-s -w" -o go_PureClipImg.exe .
```

## ドキュメント

詳細な仕様は [docs/spec.md](docs/spec.md) を参照してください。

## ライセンス

このプロジェクトは [MIT License](LICENSE) の下で公開されています。
