# mermaigo

[Mermaid](https://mermaid.js.org/) ダイアグラムをSVGおよびASCII/Unicodeにレンダリングする、純粋なGoライブラリ＆CLIツールです。

JavaScriptランタイム不要 - Goだけで Mermaid ダイアグラムの解析、レイアウト、レンダリングを行います。

## 特徴

- **純粋なGo実装** - Node.jsやブラウザ依存なし
- **複数のダイアグラム形式** - フローチャート、シーケンス図、クラス図、ER図
- **複数の出力形式** - SVG（テーマ対応）、ASCII/Unicode（ターミナル向け）
- **組み込みテーマ** - Tokyo Night、Catppuccin、Nord、Dracula、GitHub、Solarizedなど
- **カスタマイズ可能な配色** - 背景色、前景色、アクセントカラーを完全にコントロール
- **ライブラリとCLI** - Goパッケージとしても、コマンドラインツールとしても使用可能

## インストール

### CLIツール

```bash
go install github.com/yashikota/mermaigo/cmd/mermaigo@latest
```

### ライブラリ

```bash
go get github.com/yashikota/mermaigo
```

## クイックスタート

### CLIでの使用方法

```bash
# 基本的な使い方 - Mermaidテキストをパイプで渡す
echo "graph TD; A-->B; B-->C" | mermaigo > diagram.svg

# ファイルから読み込み
mermaigo -f input.mmd -o output.svg

# ターミナル表示用にASCIIでレンダリング
echo "graph TD; A-->B; B-->C" | mermaigo -format text

# テーマを適用
echo "graph TD; A-->B" | mermaigo -theme tokyo-night > diagram.svg

# カスタムカラーを指定
echo "graph TD; A-->B" | mermaigo -bg "#1a1b26" -fg "#a9b1d6" > diagram.svg

# 利用可能なテーマ一覧を表示
mermaigo -list-themes
```

### ライブラリとしての使用方法

```go
package main

import (
    "fmt"
    "github.com/yashikota/mermaigo/pkg/mermaid"
)

func main() {
    // 基本的なSVGレンダリング
    svg, err := mermaid.Render("graph TD\n  A --> B\n  B --> C", nil)
    if err != nil {
        panic(err)
    }
    fmt.Println(svg)

    // オプションを指定
    svg, err = mermaid.Render("graph TD\n  A --> B", &mermaid.RenderOptions{
        Bg:   "#1a1b26",
        Fg:   "#a9b1d6",
        Font: "JetBrains Mono",
    })

    // ターミナル用ASCII出力
    ascii, err := mermaid.RenderText("graph TD\n  A --> B", nil)
    if err != nil {
        panic(err)
    }
    fmt.Println(ascii)
}
```

## 対応ダイアグラム形式

### フローチャート / グラフ

```mermaid
graph TD
    A[開始] --> B{判定}
    B -->|はい| C[選択肢1]
    B -->|いいえ| D[選択肢2]
    C --> E[終了]
    D --> E
```

### シーケンス図

```mermaid
sequenceDiagram
    Alice->>Bob: こんにちは、Bob！
    Bob-->>Alice: やあ、Alice！
    Alice->>Bob: 元気？
    Bob-->>Alice: 元気だよ、ありがとう！
```

### クラス図

```mermaid
classDiagram
    Animal <|-- Duck
    Animal <|-- Fish
    Animal : +int age
    Animal : +String gender
    Animal : +isMammal()
    Duck : +String beakColor
    Duck : +swim()
    Duck : +quack()
```

### ER図

```mermaid
erDiagram
    CUSTOMER ||--o{ ORDER : places
    ORDER ||--|{ LINE-ITEM : contains
    CUSTOMER {
        string name
        string address
    }
    ORDER {
        int orderNumber
        date orderDate
    }
```

## ノードの形状

フローチャートでは様々なノード形状がサポートされています：

| 構文 | 形状 |
|------|------|
| `A[text]` | 四角形 |
| `A(text)` | 角丸四角形 |
| `A([text])` | スタジアム型 |
| `A{text}` | ひし形 |
| `A((text))` | 円形 |
| `A[(text)]` | 円柱 |
| `A{{text}}` | 六角形 |
| `A[[text]]` | サブルーチン |
| `A>text]` | 非対称 |

## エッジのスタイル

| 構文 | スタイル |
|------|----------|
| `A --> B` | 矢印付き実線 |
| `A --- B` | 矢印なし実線 |
| `A -.-> B` | 矢印付き点線 |
| `A -.- B` | 矢印なし点線 |
| `A ==> B` | 矢印付き太線 |
| `A === B` | 矢印なし太線 |
| `A --text--> B` | ラベル付き線 |

## 組み込みテーマ

| テーマ名 | 説明 |
|----------|------|
| `tokyo-night` | Tokyo Night ダークテーマ |
| `tokyo-night-storm` | Tokyo Night Storm バリアント |
| `tokyo-night-light` | Tokyo Night ライトテーマ |
| `catppuccin-mocha` | Catppuccin Mocha（ダーク） |
| `catppuccin-latte` | Catppuccin Latte（ライト） |
| `nord` | Nord ダークテーマ |
| `nord-light` | Nord ライトテーマ |
| `dracula` | Dracula テーマ |
| `github-light` | GitHub ライトテーマ |
| `github-dark` | GitHub ダークテーマ |
| `solarized-light` | Solarized ライト |
| `solarized-dark` | Solarized ダーク |
| `one-dark` | Atom One Dark |
| `zinc-dark` | Zinc ダーク（デフォルトダーク） |

## CLIフラグ

| フラグ | 説明 | デフォルト |
|--------|------|------------|
| `-f` | 入力ファイルパス | stdin |
| `-o` | 出力ファイルパス | stdout |
| `-format` | 出力形式: `svg`, `text`, `ascii` | `svg` |
| `-theme` | テーマ名 | （デフォルトライト） |
| `-bg` | 背景色 | `#FFFFFF` |
| `-fg` | 前景色 | `#27272A` |
| `-font` | フォントファミリー | `Inter` |
| `-transparent` | 背景を透明に | `false` |
| `-list-themes` | 利用可能なテーマ一覧 | - |
| `-version` | バージョン表示 | - |

## RenderOptions

| フィールド | 型 | 説明 | デフォルト |
|------------|------|------|------------|
| `Bg` | `string` | 背景色（CSS形式） | `#FFFFFF` |
| `Fg` | `string` | 前景/テキスト色（CSS形式） | `#27272A` |
| `Line` | `string` | エッジ/コネクタ色 | （自動導出） |
| `Accent` | `string` | 矢印、ハイライト色 | （自動導出） |
| `Muted` | `string` | セカンダリテキスト色 | （自動導出） |
| `Surface` | `string` | ノード塗りつぶし色 | （自動導出） |
| `Border` | `string` | ノードの枠線色 | （自動導出） |
| `Font` | `string` | フォントファミリー | `Inter` |
| `Padding` | `float64` | キャンバスパディング（px） | `40` |
| `NodeSpacing` | `float64` | ノード間の水平間隔 | `24` |
| `LayerSpacing` | `float64` | レイヤー間の垂直間隔 | `40` |
| `Transparent` | `bool` | 背景を透明に | `false` |

## ASCII出力

ライブラリはターミナル表示用にダイアグラムをASCII/Unicodeテキストでレンダリングできます：

```
┌───────┐
│ Start │
└───┬───┘
    │
    ▼
┌───────────┐
│ Decision  │
└───────────┘
```

Unicode罫線文字には `-format text`、純粋なASCIIには `-format ascii` を使用します：

```
+-------+
| Start |
+---+---+
    |
    v
+-----------+
| Decision  |
+-----------+
```
