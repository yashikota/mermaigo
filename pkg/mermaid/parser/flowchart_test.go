package parser

import (
	"testing"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

func TestParseMermaid_Flowchart(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantDir   types.Direction
		wantNodes int
		wantEdges int
	}{
		{
			name:      "simple TD flowchart",
			input:     "graph TD\n  A --> B",
			wantDir:   types.DirectionTD,
			wantNodes: 2,
			wantEdges: 1,
		},
		{
			name:      "LR flowchart with labels",
			input:     "flowchart LR\n  A[Start] --> B[End]",
			wantDir:   types.DirectionLR,
			wantNodes: 2,
			wantEdges: 1,
		},
		{
			name:      "flowchart with multiple edges",
			input:     "graph TD\n  A --> B\n  B --> C\n  A --> C",
			wantDir:   types.DirectionTD,
			wantNodes: 3,
			wantEdges: 3,
		},
		{
			name:      "flowchart with different shapes",
			input:     "graph TD\n  A[rect] --> B(rounded) --> C{diamond}",
			wantDir:   types.DirectionTD,
			wantNodes: 3,
			wantEdges: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			graph, err := ParseMermaid(tt.input)
			if err != nil {
				t.Fatalf("ParseMermaid() error = %v", err)
			}

			if graph.Direction != tt.wantDir {
				t.Errorf("Direction = %v, want %v", graph.Direction, tt.wantDir)
			}

			if len(graph.Nodes) != tt.wantNodes {
				t.Errorf("len(Nodes) = %v, want %v", len(graph.Nodes), tt.wantNodes)
			}

			if len(graph.Edges) != tt.wantEdges {
				t.Errorf("len(Edges) = %v, want %v", len(graph.Edges), tt.wantEdges)
			}
		})
	}
}

func TestParseMermaid_NodeShapes(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		nodeID    string
		wantShape types.NodeShape
		wantLabel string
	}{
		{
			name:      "rectangle",
			input:     "graph TD\n  A[Rectangle]",
			nodeID:    "A",
			wantShape: types.ShapeRectangle,
			wantLabel: "Rectangle",
		},
		{
			name:      "rounded",
			input:     "graph TD\n  A(Rounded)",
			nodeID:    "A",
			wantShape: types.ShapeRounded,
			wantLabel: "Rounded",
		},
		{
			name:      "diamond",
			input:     "graph TD\n  A{Diamond}",
			nodeID:    "A",
			wantShape: types.ShapeDiamond,
			wantLabel: "Diamond",
		},
		{
			name:      "stadium",
			input:     "graph TD\n  A([Stadium])",
			nodeID:    "A",
			wantShape: types.ShapeStadium,
			wantLabel: "Stadium",
		},
		{
			name:      "circle",
			input:     "graph TD\n  A((Circle))",
			nodeID:    "A",
			wantShape: types.ShapeCircle,
			wantLabel: "Circle",
		},
		{
			name:      "hexagon",
			input:     "graph TD\n  A{{Hexagon}}",
			nodeID:    "A",
			wantShape: types.ShapeHexagon,
			wantLabel: "Hexagon",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			graph, err := ParseMermaid(tt.input)
			if err != nil {
				t.Fatalf("ParseMermaid() error = %v", err)
			}

			node, ok := graph.Nodes[tt.nodeID]
			if !ok {
				t.Fatalf("Node %q not found", tt.nodeID)
			}

			if node.Shape != tt.wantShape {
				t.Errorf("Shape = %v, want %v", node.Shape, tt.wantShape)
			}

			if node.Label != tt.wantLabel {
				t.Errorf("Label = %v, want %v", node.Label, tt.wantLabel)
			}
		})
	}
}

func TestParseMermaid_EdgeStyles(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		wantStyle      types.EdgeStyle
		wantArrowEnd   bool
		wantArrowStart bool
	}{
		{
			name:         "solid arrow",
			input:        "graph TD\n  A --> B",
			wantStyle:    types.EdgeStyleSolid,
			wantArrowEnd: true,
		},
		{
			name:         "solid line no arrow",
			input:        "graph TD\n  A --- B",
			wantStyle:    types.EdgeStyleSolid,
			wantArrowEnd: false,
		},
		{
			name:         "dotted arrow",
			input:        "graph TD\n  A -.-> B",
			wantStyle:    types.EdgeStyleDotted,
			wantArrowEnd: true,
		},
		{
			name:         "thick arrow",
			input:        "graph TD\n  A ==> B",
			wantStyle:    types.EdgeStyleThick,
			wantArrowEnd: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			graph, err := ParseMermaid(tt.input)
			if err != nil {
				t.Fatalf("ParseMermaid() error = %v", err)
			}

			if len(graph.Edges) == 0 {
				t.Fatal("No edges parsed")
			}

			edge := graph.Edges[0]

			if edge.Style != tt.wantStyle {
				t.Errorf("Style = %v, want %v", edge.Style, tt.wantStyle)
			}

			if edge.HasArrowEnd != tt.wantArrowEnd {
				t.Errorf("HasArrowEnd = %v, want %v", edge.HasArrowEnd, tt.wantArrowEnd)
			}
		})
	}
}

func TestParseMermaid_Subgraph(t *testing.T) {
	input := `graph TD
  subgraph Group1
    A --> B
  end
  C --> A`

	graph, err := ParseMermaid(input)
	if err != nil {
		t.Fatalf("ParseMermaid() error = %v", err)
	}

	if len(graph.Subgraphs) != 1 {
		t.Errorf("len(Subgraphs) = %v, want 1", len(graph.Subgraphs))
	}

	if len(graph.Subgraphs) > 0 {
		sg := graph.Subgraphs[0]
		if sg.Label != "Group1" {
			t.Errorf("Subgraph.Label = %v, want Group1", sg.Label)
		}
		if len(sg.NodeIDs) != 2 {
			t.Errorf("len(Subgraph.NodeIDs) = %v, want 2", len(sg.NodeIDs))
		}
	}
}

func TestParseMermaid_StateDiagram(t *testing.T) {
	input := `stateDiagram-v2
  [*] --> State1
  State1 --> State2 : transition
  State2 --> [*]`

	graph, err := ParseMermaid(input)
	if err != nil {
		t.Fatalf("ParseMermaid() error = %v", err)
	}

	// Should have start, end, and 2 regular states
	// (start/end may have unique IDs like _start, _end)
	if len(graph.Nodes) < 4 {
		t.Errorf("len(Nodes) = %v, want >= 4", len(graph.Nodes))
	}

	if len(graph.Edges) != 3 {
		t.Errorf("len(Edges) = %v, want 3", len(graph.Edges))
	}
}
