package layout

import (
	"math"
	"testing"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

func TestDefaultLayoutOptions(t *testing.T) {
	opts := DefaultLayoutOptions()

	if opts.Padding != 40 {
		t.Errorf("Padding = %v, want 40", opts.Padding)
	}
	if opts.NodeSpacing != 24 {
		t.Errorf("NodeSpacing = %v, want 24", opts.NodeSpacing)
	}
	if opts.LayerSpacing != 40 {
		t.Errorf("LayerSpacing = %v, want 40", opts.LayerSpacing)
	}
}

func TestEstimateNodeSize(t *testing.T) {
	tests := []struct {
		name     string
		label    string
		shape    types.NodeShape
		minWidth float64
		minHeight float64
	}{
		{
			name:      "rectangle with short label",
			label:     "A",
			shape:     types.ShapeRectangle,
			minWidth:  60, // Minimum width
			minHeight: 36, // Minimum height
		},
		{
			name:      "rectangle with long label",
			label:     "This is a very long label",
			shape:     types.ShapeRectangle,
			minWidth:  100, // Should be larger than minimum
			minHeight: 36,
		},
		{
			name:      "diamond shape",
			label:     "Decision",
			shape:     types.ShapeDiamond,
			minWidth:  60,
			minHeight: 60, // Diamond needs equal width and height
		},
		{
			name:      "circle shape",
			label:     "Node",
			shape:     types.ShapeCircle,
			minWidth:  60,
			minHeight: 60, // Circle needs equal width and height
		},
		{
			name:      "state start",
			label:     "",
			shape:     types.ShapeStateStart,
			minWidth:  28, // Fixed size for state pseudostates (after minimum check becomes 60x36)
			minHeight: 28,
		},
		{
			name:      "state end",
			label:     "",
			shape:     types.ShapeStateEnd,
			minWidth:  28,
			minHeight: 28,
		},
		{
			name:      "cylinder",
			label:     "DB",
			shape:     types.ShapeCylinder,
			minWidth:  60,
			minHeight: 36, // Minimum height applies
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			size := estimateNodeSize(tt.label, tt.shape)

			if size.X < tt.minWidth {
				t.Errorf("Width = %v, want >= %v", size.X, tt.minWidth)
			}
			if size.Y < tt.minHeight {
				t.Errorf("Height = %v, want >= %v", size.Y, tt.minHeight)
			}

			// For truly circular shapes (circle, double circle), width should equal height
			// Note: StateStart and StateEnd have fixed 28x28 size before minimum check
			// which then gets expanded to 60x36 minimum
			if tt.shape == types.ShapeCircle || tt.shape == types.ShapeDoubleCircle {
				if size.X != size.Y {
					t.Errorf("Circular shape should have equal width and height: got %v x %v", size.X, size.Y)
				}
			}
		})
	}
}

func TestDirectionToGraphviz(t *testing.T) {
	tests := []struct {
		input types.Direction
		check func(t *testing.T)
	}{
		{
			input: types.DirectionTD,
			check: func(t *testing.T) {
				// Just verify it doesn't panic
			},
		},
		{
			input: types.DirectionLR,
			check: func(t *testing.T) {},
		},
		{
			input: types.DirectionRL,
			check: func(t *testing.T) {},
		},
		{
			input: types.DirectionBT,
			check: func(t *testing.T) {},
		},
	}

	for _, tt := range tests {
		t.Run(string(tt.input), func(t *testing.T) {
			// Just verify the function runs without panic
			_ = directionToGraphviz(tt.input)
			tt.check(t)
		})
	}
}

func TestCenterToTopLeft(t *testing.T) {
	tests := []struct {
		cx, cy, width, height float64
		wantX, wantY          float64
	}{
		{100, 100, 40, 20, 80, 90},
		{0, 0, 100, 50, -50, -25},
		{50, 50, 0, 0, 50, 50},
	}

	for _, tt := range tests {
		result := CenterToTopLeft(tt.cx, tt.cy, tt.width, tt.height)
		if result.X != tt.wantX {
			t.Errorf("CenterToTopLeft(%v,%v,%v,%v).X = %v, want %v",
				tt.cx, tt.cy, tt.width, tt.height, result.X, tt.wantX)
		}
		if result.Y != tt.wantY {
			t.Errorf("CenterToTopLeft(%v,%v,%v,%v).Y = %v, want %v",
				tt.cx, tt.cy, tt.width, tt.height, result.Y, tt.wantY)
		}
	}
}

func TestClipToCircleBoundary(t *testing.T) {
	cx, cy, r := 100.0, 100.0, 50.0

	tests := []struct {
		name   string
		point  types.Point
		wantX  float64
		wantY  float64
	}{
		{
			name:  "point on right",
			point: types.Point{X: 200, Y: 100},
			wantX: 150, // cx + r
			wantY: 100,
		},
		{
			name:  "point on top",
			point: types.Point{X: 100, Y: 0},
			wantX: 100,
			wantY: 50, // cy - r
		},
		{
			name:  "point at center",
			point: types.Point{X: 100, Y: 100},
			wantX: 100, // Same point returned
			wantY: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ClipToCircleBoundary(tt.point, cx, cy, r)

			// Allow small floating point tolerance
			tolerance := 0.5
			if math.Abs(result.X-tt.wantX) > tolerance {
				t.Errorf("X = %v, want %v", result.X, tt.wantX)
			}
			if math.Abs(result.Y-tt.wantY) > tolerance {
				t.Errorf("Y = %v, want %v", result.Y, tt.wantY)
			}
		})
	}
}

func TestClipToDiamondBoundary(t *testing.T) {
	cx, cy := 100.0, 100.0
	hw, hh := 50.0, 50.0 // Half-width and half-height

	tests := []struct {
		name  string
		point types.Point
	}{
		{
			name:  "point on right",
			point: types.Point{X: 200, Y: 100},
		},
		{
			name:  "point at center",
			point: types.Point{X: 100, Y: 100},
		},
		{
			name:  "point diagonal",
			point: types.Point{X: 200, Y: 200},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ClipToDiamondBoundary(tt.point, cx, cy, hw, hh)

			// Verify the result is on or near the diamond boundary
			// For a diamond, |dx/hw| + |dy/hh| = 1 at the boundary
			dx := math.Abs(result.X - cx)
			dy := math.Abs(result.Y - cy)

			// If point is at center, result should be at center
			if tt.point.X == cx && tt.point.Y == cy {
				if result.X != cx || result.Y != cy {
					t.Errorf("Center point should remain at center")
				}
				return
			}

			// Otherwise, should be on boundary (tolerance for floating point)
			boundaryCheck := dx/hw + dy/hh
			tolerance := 0.1
			if math.Abs(boundaryCheck-1.0) > tolerance {
				t.Errorf("Point not on diamond boundary: |dx|/hw + |dy|/hh = %v, want 1.0", boundaryCheck)
			}
		})
	}
}

func TestSnapToOrthogonal(t *testing.T) {
	tests := []struct {
		name          string
		points        []types.Point
		verticalFirst bool
		minLength     int
	}{
		{
			name: "two aligned points",
			points: []types.Point{
				{X: 0, Y: 0},
				{X: 100, Y: 0},
			},
			verticalFirst: false,
			minLength:     2,
		},
		{
			name: "diagonal points become orthogonal",
			points: []types.Point{
				{X: 0, Y: 0},
				{X: 100, Y: 100},
			},
			verticalFirst: false,
			minLength:     3, // Should add a bend point
		},
		{
			name: "single point",
			points: []types.Point{
				{X: 50, Y: 50},
			},
			verticalFirst: false,
			minLength:     1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SnapToOrthogonal(tt.points, tt.verticalFirst)

			if len(result) < tt.minLength {
				t.Errorf("len(result) = %d, want >= %d", len(result), tt.minLength)
			}

			// Verify all segments are axis-aligned
			for i := 1; i < len(result); i++ {
				prev := result[i-1]
				curr := result[i]
				dx := math.Abs(curr.X - prev.X)
				dy := math.Abs(curr.Y - prev.Y)

				if dx > 1 && dy > 1 {
					t.Errorf("Segment %d is not axis-aligned: dx=%v, dy=%v", i, dx, dy)
				}
			}
		})
	}
}

func TestClipToRectBoundary(t *testing.T) {
	rectX, rectY := 50.0, 50.0
	rectW, rectH := 100.0, 80.0 // Rect from (50,50) to (150,130)

	tests := []struct {
		name                   string
		fromX, fromY, toX, toY float64
		wantOnBoundary         bool
	}{
		{
			name:           "horizontal line from left",
			fromX:          100, // Center of rect
			fromY:          90,
			toX:            0, // To the left
			toY:            90,
			wantOnBoundary: true, // Should hit left edge
		},
		{
			name:           "same point",
			fromX:          100,
			fromY:          90,
			toX:            100,
			toY:            90,
			wantOnBoundary: false, // Returns same point
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := clipToRectBoundary(tt.fromX, tt.fromY, tt.toX, tt.toY, rectX, rectY, rectW, rectH)

			if tt.wantOnBoundary {
				// Result should be on the rectangle boundary
				onLeft := math.Abs(result.X-rectX) < 0.1
				onRight := math.Abs(result.X-(rectX+rectW)) < 0.1
				onTop := math.Abs(result.Y-rectY) < 0.1
				onBottom := math.Abs(result.Y-(rectY+rectH)) < 0.1

				if !onLeft && !onRight && !onTop && !onBottom {
					t.Errorf("Result (%v,%v) is not on rectangle boundary", result.X, result.Y)
				}
			}
		})
	}
}

func TestLayoutFlowchart(t *testing.T) {
	graph := types.NewMermaidGraph()
	graph.Direction = types.DirectionTD
	graph.Nodes["A"] = &types.MermaidNode{ID: "A", Label: "Start", Shape: types.ShapeRectangle}
	graph.Nodes["B"] = &types.MermaidNode{ID: "B", Label: "End", Shape: types.ShapeRectangle}
	graph.Edges = append(graph.Edges, &types.MermaidEdge{
		Source:      "A",
		Target:      "B",
		HasArrowEnd: true,
	})

	result, err := LayoutFlowchart(graph, nil)

	if err != nil {
		t.Fatalf("LayoutFlowchart() error = %v", err)
	}

	if result == nil {
		t.Fatal("LayoutFlowchart() returned nil")
	}

	if len(result.Nodes) != 2 {
		t.Errorf("len(Nodes) = %d, want 2", len(result.Nodes))
	}

	if len(result.Edges) != 1 {
		t.Errorf("len(Edges) = %d, want 1", len(result.Edges))
	}

	if result.Width <= 0 {
		t.Errorf("Width = %v, want > 0", result.Width)
	}

	if result.Height <= 0 {
		t.Errorf("Height = %v, want > 0", result.Height)
	}
}

func TestLayoutFlowchart_EmptyGraph(t *testing.T) {
	graph := types.NewMermaidGraph()

	result, err := LayoutFlowchart(graph, nil)

	if err != nil {
		t.Fatalf("LayoutFlowchart() error = %v", err)
	}

	if result == nil {
		t.Fatal("LayoutFlowchart() returned nil")
	}

	// Empty graph should still have valid dimensions
	if result.Width <= 0 {
		t.Errorf("Width = %v, want > 0", result.Width)
	}
}

func TestLayoutFlowchart_WithOptions(t *testing.T) {
	graph := types.NewMermaidGraph()
	graph.Nodes["A"] = &types.MermaidNode{ID: "A", Label: "Node", Shape: types.ShapeRectangle}

	opts := &LayoutOptions{
		Padding:      100,
		NodeSpacing:  50,
		LayerSpacing: 80,
	}

	result, err := LayoutFlowchart(graph, opts)

	if err != nil {
		t.Fatalf("LayoutFlowchart() error = %v", err)
	}

	// With larger padding, nodes should start further from origin
	for _, node := range result.Nodes {
		if node.X < opts.Padding-1 || node.Y < opts.Padding-1 {
			t.Errorf("Node position (%v, %v) should be >= padding %v", node.X, node.Y, opts.Padding)
		}
	}
}

func TestLayoutClassDiagram(t *testing.T) {
	diagram := &types.ClassDiagram{
		Classes: []*types.ClassNode{
			{
				ID:         "Animal",
				Label:      "Animal",
				Attributes: []*types.ClassMember{{Name: "name", Type: "String"}},
				Methods:    []*types.ClassMember{{Name: "eat", Type: "void"}},
			},
			{
				ID:    "Dog",
				Label: "Dog",
			},
		},
		Relationships: []*types.ClassRelationship{
			{
				From: "Animal",
				To:   "Dog",
				Type: types.ClassRelationInheritance,
			},
		},
	}

	result, err := LayoutClassDiagram(diagram, nil)

	if err != nil {
		t.Fatalf("LayoutClassDiagram() error = %v", err)
	}

	if len(result.Classes) != 2 {
		t.Errorf("len(Classes) = %d, want 2", len(result.Classes))
	}

	if len(result.Relationships) != 1 {
		t.Errorf("len(Relationships) = %d, want 1", len(result.Relationships))
	}
}

func TestLayoutClassDiagram_Empty(t *testing.T) {
	diagram := &types.ClassDiagram{}

	result, err := LayoutClassDiagram(diagram, nil)

	if err != nil {
		t.Fatalf("LayoutClassDiagram() error = %v", err)
	}

	if result.Width <= 0 || result.Height <= 0 {
		t.Errorf("Empty diagram should have valid dimensions")
	}
}

func TestLayoutErDiagram(t *testing.T) {
	diagram := &types.ErDiagram{
		Entities: []*types.ErEntity{
			{
				ID:    "CUSTOMER",
				Label: "CUSTOMER",
				Attributes: []*types.ErAttribute{
					{Type: "int", Name: "id", Keys: []types.ErKeyType{types.ErKeyPrimary}},
					{Type: "string", Name: "name"},
				},
			},
			{
				ID:    "ORDER",
				Label: "ORDER",
			},
		},
		Relationships: []*types.ErRelationship{
			{
				Entity1:      "CUSTOMER",
				Entity2:      "ORDER",
				Cardinality1: types.ErCardinalityOne,
				Cardinality2: types.ErCardinalityZeroMany,
				Label:        "places",
				Identifying:  true,
			},
		},
	}

	result, err := LayoutErDiagram(diagram, nil)

	if err != nil {
		t.Fatalf("LayoutErDiagram() error = %v", err)
	}

	if len(result.Entities) != 2 {
		t.Errorf("len(Entities) = %d, want 2", len(result.Entities))
	}

	if len(result.Relationships) != 1 {
		t.Errorf("len(Relationships) = %d, want 1", len(result.Relationships))
	}
}

func TestLayoutErDiagram_Empty(t *testing.T) {
	diagram := &types.ErDiagram{}

	result, err := LayoutErDiagram(diagram, nil)

	if err != nil {
		t.Fatalf("LayoutErDiagram() error = %v", err)
	}

	if result.Width <= 0 || result.Height <= 0 {
		t.Errorf("Empty diagram should have valid dimensions")
	}
}

func TestParseNodePositions(t *testing.T) {
	dot := `digraph G {
	A	[label=Start,
		pos="100,200",
		width=1];
	B	[label=End,
		pos="100,100",
		width=1];
	A -> B;
}`

	positions := parseNodePositions(dot)

	if len(positions) != 2 {
		t.Errorf("len(positions) = %d, want 2", len(positions))
	}

	if pos, ok := positions["A"]; ok {
		if pos.X != 100 || pos.Y != 200 {
			t.Errorf("A position = (%v,%v), want (100,200)", pos.X, pos.Y)
		}
	} else {
		t.Error("Position for A not found")
	}

	if pos, ok := positions["B"]; ok {
		if pos.X != 100 || pos.Y != 100 {
			t.Errorf("B position = (%v,%v), want (100,100)", pos.X, pos.Y)
		}
	} else {
		t.Error("Position for B not found")
	}
}

func TestResolveNodeStyle(t *testing.T) {
	graph := types.NewMermaidGraph()
	graph.ClassDefs["highlight"] = map[string]string{
		"fill":   "#ff0000",
		"stroke": "#000000",
	}
	graph.ClassAssignments["A"] = "highlight"
	graph.NodeStyles["A"] = map[string]string{
		"stroke": "#ffffff", // Override class style
	}

	result := resolveNodeStyle(graph, "A")

	if result == nil {
		t.Fatal("resolveNodeStyle() returned nil")
	}

	if result["fill"] != "#ff0000" {
		t.Errorf("fill = %v, want #ff0000", result["fill"])
	}

	// Inline style should override class style
	if result["stroke"] != "#ffffff" {
		t.Errorf("stroke = %v, want #ffffff (inline style should override)", result["stroke"])
	}
}

func TestResolveNodeStyle_NoStyle(t *testing.T) {
	graph := types.NewMermaidGraph()

	result := resolveNodeStyle(graph, "A")

	if result != nil {
		t.Errorf("resolveNodeStyle() = %v, want nil for node with no style", result)
	}
}
