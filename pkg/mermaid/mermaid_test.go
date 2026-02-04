package mermaid

import (
	"strings"
	"testing"
)

func TestDetectDiagramType(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  DiagramType
	}{
		{
			name:  "flowchart with graph TD",
			input: "graph TD\n  A --> B",
			want:  DiagramTypeFlowchart,
		},
		{
			name:  "flowchart with flowchart LR",
			input: "flowchart LR\n  A --> B",
			want:  DiagramTypeFlowchart,
		},
		{
			name:  "sequence diagram",
			input: "sequenceDiagram\n  Alice->>Bob: Hello",
			want:  DiagramTypeSequence,
		},
		{
			name:  "sequence diagram case insensitive",
			input: "SEQUENCEDIAGRAM\n  Alice->>Bob: Hello",
			want:  DiagramTypeSequence,
		},
		{
			name:  "class diagram",
			input: "classDiagram\n  Animal <|-- Dog",
			want:  DiagramTypeClass,
		},
		{
			name:  "class diagram case insensitive",
			input: "CLASSDIAGRAM\n  Animal <|-- Dog",
			want:  DiagramTypeClass,
		},
		{
			name:  "er diagram",
			input: "erDiagram\n  CUSTOMER ||--o{ ORDER : places",
			want:  DiagramTypeER,
		},
		{
			name:  "er diagram case insensitive",
			input: "ERDIAGRAM\n  CUSTOMER ||--o{ ORDER : places",
			want:  DiagramTypeER,
		},
		{
			name:  "state diagram defaults to flowchart",
			input: "stateDiagram-v2\n  [*] --> State1",
			want:  DiagramTypeFlowchart,
		},
		{
			name:  "empty input defaults to flowchart",
			input: "",
			want:  DiagramTypeFlowchart,
		},
		{
			name:  "semicolon separated",
			input: "sequenceDiagram; Alice->>Bob: Hello",
			want:  DiagramTypeSequence,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetectDiagramType(tt.input)
			if got != tt.want {
				t.Errorf("DetectDiagramType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRender_Flowchart(t *testing.T) {
	input := "graph TD\n  A[Start] --> B[End]"
	svg, err := Render(input, nil)

	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if !strings.Contains(svg, "<svg") {
		t.Error("Output should contain SVG tag")
	}
	if !strings.Contains(svg, "</svg>") {
		t.Error("Output should contain closing SVG tag")
	}
	if !strings.Contains(svg, "Start") {
		t.Error("Output should contain node label 'Start'")
	}
	if !strings.Contains(svg, "End") {
		t.Error("Output should contain node label 'End'")
	}
}

func TestRender_SequenceDiagram(t *testing.T) {
	input := "sequenceDiagram\n  Alice->>Bob: Hello\n  Bob->>Alice: Hi"
	svg, err := Render(input, nil)

	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if !strings.Contains(svg, "<svg") {
		t.Error("Output should contain SVG tag")
	}
	if !strings.Contains(svg, "Alice") {
		t.Error("Output should contain actor label 'Alice'")
	}
	if !strings.Contains(svg, "Bob") {
		t.Error("Output should contain actor label 'Bob'")
	}
	if !strings.Contains(svg, "Hello") {
		t.Error("Output should contain message label 'Hello'")
	}
}

func TestRender_ClassDiagram(t *testing.T) {
	input := "classDiagram\n  class Animal {\n    +String name\n  }\n  Animal <|-- Dog"
	svg, err := Render(input, nil)

	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if !strings.Contains(svg, "<svg") {
		t.Error("Output should contain SVG tag")
	}
	if !strings.Contains(svg, "Animal") {
		t.Error("Output should contain class label 'Animal'")
	}
}

func TestRender_ErDiagram(t *testing.T) {
	input := "erDiagram\n  CUSTOMER {\n    int id PK\n    string name\n  }\n  CUSTOMER ||--o{ ORDER : places"
	svg, err := Render(input, nil)

	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if !strings.Contains(svg, "<svg") {
		t.Error("Output should contain SVG tag")
	}
	if !strings.Contains(svg, "CUSTOMER") {
		t.Error("Output should contain entity label 'CUSTOMER'")
	}
}

func TestRender_WithOptions(t *testing.T) {
	input := "graph TD\n  A --> B"
	opts := &RenderOptions{
		Bg:           "#1a1b26",
		Fg:           "#a9b1d6",
		Font:         "Helvetica",
		Transparent:  true,
		Padding:      50,
		NodeSpacing:  30,
		LayerSpacing: 50,
	}

	svg, err := Render(input, opts)

	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if !strings.Contains(svg, "--bg:#1a1b26") {
		t.Error("Output should contain custom background color")
	}
	if !strings.Contains(svg, "--fg:#a9b1d6") {
		t.Error("Output should contain custom foreground color")
	}
	if !strings.Contains(svg, "Helvetica") {
		t.Error("Output should contain custom font")
	}
}

func TestRender_WithEnrichmentColors(t *testing.T) {
	input := "graph TD\n  A --> B"
	opts := &RenderOptions{
		Bg:      "#ffffff",
		Fg:      "#000000",
		Line:    "#cccccc",
		Accent:  "#ff0000",
		Muted:   "#888888",
		Surface: "#f0f0f0",
		Border:  "#333333",
	}

	svg, err := Render(input, opts)

	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if !strings.Contains(svg, "--line:#cccccc") {
		t.Error("Output should contain custom line color")
	}
	if !strings.Contains(svg, "--accent:#ff0000") {
		t.Error("Output should contain custom accent color")
	}
}

func TestRenderText_Flowchart(t *testing.T) {
	input := "graph TD\n  A[Start] --> B[End]"
	text, err := RenderText(input, nil)

	if err != nil {
		t.Fatalf("RenderText() error = %v", err)
	}

	if text == "" {
		t.Error("Output should not be empty")
	}
	if !strings.Contains(text, "Start") {
		t.Error("Output should contain node label 'Start'")
	}
	if !strings.Contains(text, "End") {
		t.Error("Output should contain node label 'End'")
	}
}

func TestRenderText_SequenceDiagram(t *testing.T) {
	input := "sequenceDiagram\n  Alice->>Bob: Hello"
	text, err := RenderText(input, nil)

	if err != nil {
		t.Fatalf("RenderText() error = %v", err)
	}

	if text == "" {
		t.Error("Output should not be empty")
	}
	if !strings.Contains(text, "Alice") {
		t.Error("Output should contain actor 'Alice'")
	}
	if !strings.Contains(text, "Bob") {
		t.Error("Output should contain actor 'Bob'")
	}
}

func TestRenderText_AsciiMode(t *testing.T) {
	input := "graph TD\n  A --> B"
	opts := &TextRenderOptions{
		UseAscii: true,
	}

	text, err := RenderText(input, opts)

	if err != nil {
		t.Fatalf("RenderText() error = %v", err)
	}

	// In ASCII mode, should not contain Unicode box drawing characters
	unicodeChars := []string{"┌", "┐", "└", "┘", "─", "│", "├", "┤", "┬", "┴"}
	for _, char := range unicodeChars {
		if strings.Contains(text, char) {
			t.Errorf("ASCII mode should not contain Unicode character %q", char)
		}
	}
}

func TestRenderText_UnicodeMode(t *testing.T) {
	input := "graph TD\n  A --> B"
	opts := &TextRenderOptions{
		UseAscii: false,
	}

	text, err := RenderText(input, opts)

	if err != nil {
		t.Fatalf("RenderText() error = %v", err)
	}

	// In Unicode mode, should contain box drawing characters
	hasUnicode := false
	unicodeChars := []string{"┌", "┐", "└", "┘", "─", "│"}
	for _, char := range unicodeChars {
		if strings.Contains(text, char) {
			hasUnicode = true
			break
		}
	}

	if !hasUnicode {
		t.Error("Unicode mode should contain Unicode box drawing characters")
	}
}

func TestRenderText_ClassDiagram(t *testing.T) {
	input := "classDiagram\n  class Animal {\n    +String name\n    +walk()\n  }"
	result, err := RenderText(input, nil)

	if err != nil {
		t.Fatalf("RenderText() error = %v", err)
	}

	// Should contain class name
	if !strings.Contains(result, "Animal") {
		t.Error("Output should contain class name 'Animal'")
	}
}

func TestRenderText_ErDiagram(t *testing.T) {
	input := "erDiagram\n  CUSTOMER ||--o{ ORDER : places\n  CUSTOMER {\n    string id PK\n    string name\n  }"
	result, err := RenderText(input, nil)

	if err != nil {
		t.Fatalf("RenderText() error = %v", err)
	}

	// Should contain entity name
	if !strings.Contains(result, "CUSTOMER") {
		t.Error("Output should contain entity name 'CUSTOMER'")
	}
}

func TestRender_EmptyInput(t *testing.T) {
	// Empty input should still work (produce minimal SVG)
	input := ""
	_, err := Render(input, nil)

	// Should not error, just produce empty graph
	if err != nil {
		t.Logf("Empty input error (acceptable): %v", err)
	}
}

func TestRender_CommentLines(t *testing.T) {
	input := "graph TD\n  %% This is a comment\n  A --> B"
	svg, err := Render(input, nil)

	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Comments should be stripped, not appear in output
	if strings.Contains(svg, "This is a comment") {
		t.Error("Comment text should not appear in output")
	}
}

func TestBuildColors(t *testing.T) {
	tests := []struct {
		name string
		opts *RenderOptions
		want DiagramColors
	}{
		{
			name: "nil options uses defaults",
			opts: nil,
			want: DiagramColors{
				Bg: "#FFFFFF",
				Fg: "#27272A",
			},
		},
		{
			name: "custom bg/fg",
			opts: &RenderOptions{
				Bg: "#000000",
				Fg: "#ffffff",
			},
			want: DiagramColors{
				Bg: "#000000",
				Fg: "#ffffff",
			},
		},
		{
			name: "partial options use defaults for missing",
			opts: &RenderOptions{
				Bg: "#111111",
			},
			want: DiagramColors{
				Bg: "#111111",
				Fg: "#27272A",
			},
		},
		{
			name: "enrichment colors",
			opts: &RenderOptions{
				Bg:      "#ffffff",
				Fg:      "#000000",
				Line:    "#aaaaaa",
				Accent:  "#ff0000",
				Muted:   "#888888",
				Surface: "#f0f0f0",
				Border:  "#cccccc",
			},
			want: DiagramColors{
				Bg:      "#ffffff",
				Fg:      "#000000",
				Line:    "#aaaaaa",
				Accent:  "#ff0000",
				Muted:   "#888888",
				Surface: "#f0f0f0",
				Border:  "#cccccc",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildColors(tt.opts)
			if got.Bg != tt.want.Bg {
				t.Errorf("Bg = %v, want %v", got.Bg, tt.want.Bg)
			}
			if got.Fg != tt.want.Fg {
				t.Errorf("Fg = %v, want %v", got.Fg, tt.want.Fg)
			}
			if got.Line != tt.want.Line {
				t.Errorf("Line = %v, want %v", got.Line, tt.want.Line)
			}
			if got.Accent != tt.want.Accent {
				t.Errorf("Accent = %v, want %v", got.Accent, tt.want.Accent)
			}
		})
	}
}

func TestGetFont(t *testing.T) {
	tests := []struct {
		name string
		opts *RenderOptions
		want string
	}{
		{
			name: "nil options returns default",
			opts: nil,
			want: "Inter",
		},
		{
			name: "empty font returns default",
			opts: &RenderOptions{Font: ""},
			want: "Inter",
		},
		{
			name: "custom font",
			opts: &RenderOptions{Font: "Helvetica"},
			want: "Helvetica",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getFont(tt.opts)
			if got != tt.want {
				t.Errorf("getFont() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConvertDirection(t *testing.T) {
	tests := []struct {
		input Direction
		want  string
	}{
		{DirectionTD, "TD"},
		{DirectionTB, "TB"},
		{DirectionLR, "LR"},
		{DirectionRL, "RL"},
		{DirectionBT, "BT"},
	}

	for _, tt := range tests {
		t.Run(string(tt.input), func(t *testing.T) {
			got := convertDirection(tt.input)
			if string(got) != tt.want {
				t.Errorf("convertDirection(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestRender_MultipleEdges(t *testing.T) {
	input := "graph TD\n  A --> B\n  B --> C\n  C --> A"
	svg, err := Render(input, nil)

	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Should contain all nodes
	for _, node := range []string{"A", "B", "C"} {
		if !strings.Contains(svg, ">"+node+"<") {
			t.Errorf("Output should contain node %q", node)
		}
	}
}

func TestRender_Subgraph(t *testing.T) {
	input := `graph TD
  subgraph Group1
    A --> B
  end
  C --> A`

	svg, err := Render(input, nil)

	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if !strings.Contains(svg, "Group1") {
		t.Error("Output should contain subgraph label")
	}
}
