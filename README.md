# mermaigo

A pure Go library and CLI tool for rendering [Mermaid](https://mermaid.js.org/) diagrams to SVG and ASCII/Unicode.

No JavaScript runtime required - parse, layout, and render Mermaid diagrams entirely in Go.

## Features

- **Pure Go implementation** - No Node.js or browser dependencies
- **Multiple diagram types** - Flowcharts, Sequence diagrams, Class diagrams, ER diagrams
- **Multiple output formats** - SVG (with theming) and ASCII/Unicode (terminal-friendly)
- **Built-in themes** - Tokyo Night, Catppuccin, Nord, Dracula, GitHub, Solarized, and more
- **Customizable colors** - Full control over background, foreground, and accent colors
- **Library and CLI** - Use as a Go package or standalone command-line tool

## Installation

### CLI Tool

```bash
go install github.com/yashikota/mermaigo/cmd/mermaigo@latest
```

### Library

```bash
go get github.com/yashikota/mermaigo
```

## Quick Start

### CLI Usage

```bash
# Basic usage - pipe Mermaid text to mermaigo
echo "graph TD; A-->B; B-->C" | mermaigo > diagram.svg

# Read from file
mermaigo -f input.mmd -o output.svg

# Render to ASCII for terminal display
echo "graph TD; A-->B; B-->C" | mermaigo -format text

# Use a theme
echo "graph TD; A-->B" | mermaigo -theme tokyo-night > diagram.svg

# Custom colors
echo "graph TD; A-->B" | mermaigo -bg "#1a1b26" -fg "#a9b1d6" > diagram.svg

# List available themes
mermaigo -list-themes
```

### Library Usage

```go
package main

import (
    "fmt"
    "github.com/yashikota/mermaigo/pkg/mermaid"
)

func main() {
    // Basic SVG rendering
    svg, err := mermaid.Render("graph TD\n  A --> B\n  B --> C", nil)
    if err != nil {
        panic(err)
    }
    fmt.Println(svg)

    // With custom options
    svg, err = mermaid.Render("graph TD\n  A --> B", &mermaid.RenderOptions{
        Bg:   "#1a1b26",
        Fg:   "#a9b1d6",
        Font: "JetBrains Mono",
    })

    // ASCII output for terminal
    ascii, err := mermaid.RenderText("graph TD\n  A --> B", nil)
    if err != nil {
        panic(err)
    }
    fmt.Println(ascii)
}
```

## Supported Diagram Types

### Flowchart / Graph

```mermaid
graph TD
    A[Start] --> B{Decision}
    B -->|Yes| C[Option 1]
    B -->|No| D[Option 2]
    C --> E[End]
    D --> E
```

### Sequence Diagram

```mermaid
sequenceDiagram
    Alice->>Bob: Hello Bob!
    Bob-->>Alice: Hi Alice!
    Alice->>Bob: How are you?
    Bob-->>Alice: I'm fine, thanks!
```

### Class Diagram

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

### ER Diagram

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

## Node Shapes

Flowcharts support various node shapes:

| Syntax | Shape |
|--------|-------|
| `A[text]` | Rectangle |
| `A(text)` | Rounded rectangle |
| `A([text])` | Stadium |
| `A{text}` | Diamond |
| `A((text))` | Circle |
| `A[(text)]` | Cylinder |
| `A{{text}}` | Hexagon |
| `A[[text]]` | Subroutine |
| `A>text]` | Asymmetric |

## Edge Styles

| Syntax | Style |
|--------|-------|
| `A --> B` | Solid line with arrow |
| `A --- B` | Solid line without arrow |
| `A -.-> B` | Dotted line with arrow |
| `A -.- B` | Dotted line without arrow |
| `A ==> B` | Thick line with arrow |
| `A === B` | Thick line without arrow |
| `A --text--> B` | Line with label |

## Built-in Themes

| Theme | Description |
|-------|-------------|
| `tokyo-night` | Tokyo Night dark theme |
| `tokyo-night-storm` | Tokyo Night Storm variant |
| `tokyo-night-light` | Tokyo Night light theme |
| `catppuccin-mocha` | Catppuccin Mocha (dark) |
| `catppuccin-latte` | Catppuccin Latte (light) |
| `nord` | Nord dark theme |
| `nord-light` | Nord light theme |
| `dracula` | Dracula theme |
| `github-light` | GitHub light theme |
| `github-dark` | GitHub dark theme |
| `solarized-light` | Solarized light |
| `solarized-dark` | Solarized dark |
| `one-dark` | Atom One Dark |
| `zinc-dark` | Zinc dark (default dark) |

## CLI Flags

| Flag | Description | Default |
|------|-------------|---------|
| `-f` | Input file path | stdin |
| `-o` | Output file path | stdout |
| `-format` | Output format: `svg`, `text`, `ascii` | `svg` |
| `-theme` | Theme name | (default light) |
| `-bg` | Background color | `#FFFFFF` |
| `-fg` | Foreground color | `#27272A` |
| `-font` | Font family | `Inter` |
| `-transparent` | Transparent background | `false` |
| `-list-themes` | List available themes | - |
| `-version` | Show version | - |

## RenderOptions

| Field | Type | Description | Default |
|-------|------|-------------|---------|
| `Bg` | `string` | Background color (CSS) | `#FFFFFF` |
| `Fg` | `string` | Foreground/text color (CSS) | `#27272A` |
| `Line` | `string` | Edge/connector color | (derived) |
| `Accent` | `string` | Arrow heads, highlights | (derived) |
| `Muted` | `string` | Secondary text color | (derived) |
| `Surface` | `string` | Node fill tint | (derived) |
| `Border` | `string` | Node stroke color | (derived) |
| `Font` | `string` | Font family | `Inter` |
| `Padding` | `float64` | Canvas padding (px) | `40` |
| `NodeSpacing` | `float64` | Horizontal node spacing | `24` |
| `LayerSpacing` | `float64` | Vertical layer spacing | `40` |
| `Transparent` | `bool` | Transparent background | `false` |

## ASCII Output

The library can render diagrams to ASCII/Unicode text for terminal display.

Use `-format text` for Unicode box-drawing characters, or `-format ascii` for pure ASCII.

### Flowchart (Top-Down)

```bash
echo "graph TD
    A[Start] --> B[Process]
    B --> C[End]" | mermaigo -format text
```

```
   ┌───────┐
   │ Start │
   └───│───┘
       │
       │
  ┌────▼────┐
  │ Process │
  └────│────┘
       │
       │
    ┌──▼──┐
    │ End │
    └─────┘
```

### Flowchart (Left-Right)

```bash
echo "graph LR
    A[Input] --> B[Process] --> C[Output]" | mermaigo -format text
```

```
   ┌───────┐┌─────────┐┌────────┐
   │ Input ─▶ Process ─▶ Output │
   └───────┘└─────────┘└────────┘
```

### Sequence Diagram

```bash
echo "sequenceDiagram
    Alice->>Bob: Hello Bob!
    Bob-->>Alice: Hi Alice!
    Alice->>Bob: How are you?
    Bob-->>Alice: Fine thanks!" | mermaigo -format text
```

```
 ┌───────┐          ┌───────┐
 │ Alice │          │  Bob  │
 └───────┘          └───────┘
     │                  │
     │   Hello Bob!     │
     │─────────────────>│
     │                  │
     │   Hi Alice!      │
     │<╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌│
     │                  │
     │  How are you?    │
     │─────────────────>│
     │                  │
     │  Fine thanks!    │
     │<╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌│
```

### Sequence Diagram (3 Actors)

```bash
echo "sequenceDiagram
    Client->>Server: Request
    Server->>Database: Query
    Database-->>Server: Result
    Server-->>Client: Response" | mermaigo -format text
```

```
 ┌────────┐          ┌────────┐          ┌──────────┐
 │ Client │          │ Server │          │ Database │
 └────────┘          └────────┘          └──────────┘
      │                   │                    │
      │      Request      │                    │
      │──────────────────>│                    │
      │                   │                    │
      │                   │       Query        │
      │                   │───────────────────>│
      │                   │                    │
      │                   │      Result        │
      │                   │<╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌│
      │                   │                    │
      │     Response      │                    │
      │<╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌│                    │
```

### Self-Reference Message

```bash
echo "sequenceDiagram
    User->>User: Think
    User->>App: Click
    App-->>User: Response" | mermaigo -format text
```

```
 ┌───────┐          ┌───────┐
 │ User  │          │  App  │
 └───────┘          └───────┘
     │                  │
     │ Think            │
     │──────┐           │
     │      │           │
     │>─────┘           │
     │      Click       │
     │─────────────────>│
     │                  │
     │    Response      │
     │<╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌│
```

### Pure ASCII Mode

For environments that don't support Unicode, use `-format ascii`:

```bash
echo "sequenceDiagram
    Alice->>Bob: Hello
    Bob-->>Alice: Hi" | mermaigo -format ascii
```

```
 +-------+          +-------+
 | Alice |          |  Bob  |
 +-------+          +-------+
     |                  |
     |      Hello       |
     |----------------->|
     |                  |
     |       Hi         |
     |<-----------------|
```

### ASCII Character Reference

| Element | Unicode | ASCII |
|---------|---------|-------|
| Box corners | `┌ ┐ └ ┘` | `+ + + +` |
| Horizontal line | `─` | `-` |
| Vertical line | `│` | `\|` |
| Arrow (right) | `>` | `>` |
| Arrow (left) | `<` | `<` |
| Arrow (down) | `▼` | `v` |
| Dashed line | `╌` | `-` |
| Self-loop corners | `┐ ┘` | `+ +` |
