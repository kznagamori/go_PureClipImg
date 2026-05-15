# go_PureClipImg

Google Chrome の「画像をコピー」でクリップボードに入る URL や HTML などの非画像形式を取り除き、画像形式だけを残す Windows 用 CLI ツールです。

## 使い方

1. Google Chrome で Web ページ上の画像を右クリックします。
2. 「画像をコピー」を選択します。
3. `go_PureClipImg.exe` を実行します。
4. 画像貼り付けに対応したアプリへ貼り付けます。

成功時は標準出力に `clipboard image data normalized` を出力します。クリップボードに画像がない場合は内容を変更せず、`no image data found` を出力します。

## ビルド

```powershell
go test ./...
go build -trimpath -ldflags="-s -w" -o go_PureClipImg.exe .
```
