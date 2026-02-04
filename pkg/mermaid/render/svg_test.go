package render

import (
	"strings"
	"testing"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

func TestRenderSVG_Basic(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  200,
		Height: 100,
		Nodes: []*types.PositionedNode{
			{
				ID:     "A",
				Label:  "Start",
				Shape:  types.ShapeRectangle,
				X:      50,
				Y:      25,
				Width:  100,
				Height: 50,
			},
		},
		Edges:  []*types.PositionedEdge{},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", false)

	if !strings.Contains(svg, "<svg") {
		t.Error("Output should contain SVG opening tag")
	}
	if !strings.Contains(svg, "</svg>") {
		t.Error("Output should contain SVG closing tag")
	}
	if !strings.Contains(svg, "Start") {
		t.Error("Output should contain node label")
	}
	if !strings.Contains(svg, "viewBox=\"0 0 200 100\"") {
		t.Error("Output should contain correct viewBox")
	}
}

func TestRenderSVG_WithEdge(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  300,
		Height: 200,
		Nodes: []*types.PositionedNode{
			{ID: "A", Label: "A", Shape: types.ShapeRectangle, X: 50, Y: 50, Width: 60, Height: 40},
			{ID: "B", Label: "B", Shape: types.ShapeRectangle, X: 200, Y: 50, Width: 60, Height: 40},
		},
		Edges: []*types.PositionedEdge{
			{
				Source:      "A",
				Target:      "B",
				Label:       "edge label",
				Style:       types.EdgeStyleSolid,
				HasArrowEnd: true,
				Points: []types.Point{
					{X: 110, Y: 70},
					{X: 200, Y: 70},
				},
			},
		},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", false)

	if !strings.Contains(svg, "polyline") {
		t.Error("Output should contain polyline for edge")
	}
	if !strings.Contains(svg, "edge label") {
		t.Error("Output should contain edge label")
	}
	if !strings.Contains(svg, "marker-end") {
		t.Error("Output should contain marker-end for arrow")
	}
}

func TestRenderSVG_WithDottedEdge(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  200,
		Height: 100,
		Nodes:  []*types.PositionedNode{},
		Edges: []*types.PositionedEdge{
			{
				Source: "A",
				Target: "B",
				Style:  types.EdgeStyleDotted,
				Points: []types.Point{{X: 10, Y: 50}, {X: 190, Y: 50}},
			},
		},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", false)

	if !strings.Contains(svg, "stroke-dasharray") {
		t.Error("Dotted edge should have stroke-dasharray")
	}
}

func TestRenderSVG_WithGroup(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  300,
		Height: 200,
		Nodes:  []*types.PositionedNode{},
		Edges:  []*types.PositionedEdge{},
		Groups: []*types.PositionedGroup{
			{
				ID:     "group1",
				Label:  "My Group",
				X:      20,
				Y:      20,
				Width:  260,
				Height: 160,
			},
		},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", false)

	if !strings.Contains(svg, "My Group") {
		t.Error("Output should contain group label")
	}
}

func TestRenderSVG_AllShapes(t *testing.T) {
	shapes := []types.NodeShape{
		types.ShapeRectangle,
		types.ShapeRounded,
		types.ShapeDiamond,
		types.ShapeStadium,
		types.ShapeCircle,
		types.ShapeSubroutine,
		types.ShapeDoubleCircle,
		types.ShapeHexagon,
		types.ShapeCylinder,
		types.ShapeAsymmetric,
		types.ShapeTrapezoid,
		types.ShapeTrapezoidAlt,
		types.ShapeStateStart,
		types.ShapeStateEnd,
	}

	for _, shape := range shapes {
		t.Run(string(shape), func(t *testing.T) {
			graph := &types.PositionedGraph{
				Width:  200,
				Height: 100,
				Nodes: []*types.PositionedNode{
					{
						ID:     "A",
						Label:  "Test",
						Shape:  shape,
						X:      50,
						Y:      25,
						Width:  100,
						Height: 50,
					},
				},
				Edges:  []*types.PositionedEdge{},
				Groups: []*types.PositionedGroup{},
			}

			colors := types.DefaultColors()
			svg := RenderSVG(graph, colors, "Inter", false)

			if !strings.Contains(svg, "<svg") {
				t.Error("Should produce valid SVG for shape " + string(shape))
			}
		})
	}
}

func TestRenderSVG_WithTransparentBackground(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  200,
		Height: 100,
		Nodes:  []*types.PositionedNode{},
		Edges:  []*types.PositionedEdge{},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", true)

	// Transparent mode should not have background style
	if strings.Contains(svg, "background:var(--bg)") {
		t.Error("Transparent mode should not set background")
	}
}

func TestRenderSVG_WithInlineStyle(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  200,
		Height: 100,
		Nodes: []*types.PositionedNode{
			{
				ID:     "A",
				Label:  "Styled",
				Shape:  types.ShapeRectangle,
				X:      50,
				Y:      25,
				Width:  100,
				Height: 50,
				InlineStyle: map[string]string{
					"fill":   "#ff0000",
					"stroke": "#000000",
				},
			},
		},
		Edges:  []*types.PositionedEdge{},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", false)

	if !strings.Contains(svg, "#ff0000") {
		t.Error("Output should contain custom fill color")
	}
	if !strings.Contains(svg, "#000000") {
		t.Error("Output should contain custom stroke color")
	}
}

func TestRenderSVG_DefaultFont(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  200,
		Height: 100,
		Nodes:  []*types.PositionedNode{},
		Edges:  []*types.PositionedEdge{},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()

	// Empty font should default to "Inter"
	svg := RenderSVG(graph, colors, "", false)

	if !strings.Contains(svg, "Inter") {
		t.Error("Default font should be Inter")
	}
}

func TestRenderSVG_CustomFont(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  200,
		Height: 100,
		Nodes:  []*types.PositionedNode{},
		Edges:  []*types.PositionedEdge{},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Roboto", false)

	if !strings.Contains(svg, "Roboto") {
		t.Error("Should use custom font Roboto")
	}
}

func TestRenderSVG_ArrowMarkers(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  200,
		Height: 100,
		Nodes:  []*types.PositionedNode{},
		Edges:  []*types.PositionedEdge{},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", false)

	// Should contain marker definitions
	if !strings.Contains(svg, "<defs>") {
		t.Error("Should contain defs section")
	}
	if !strings.Contains(svg, "arrowhead") {
		t.Error("Should contain arrowhead marker")
	}
}

func TestEdgeMidpoint(t *testing.T) {
	tests := []struct {
		name   string
		points []types.Point
		wantX  float64
		wantY  float64
	}{
		{
			name:   "empty points",
			points: []types.Point{},
			wantX:  0,
			wantY:  0,
		},
		{
			name:   "single point",
			points: []types.Point{{X: 100, Y: 50}},
			wantX:  100,
			wantY:  50,
		},
		{
			name:   "two points horizontal",
			points: []types.Point{{X: 0, Y: 50}, {X: 100, Y: 50}},
			wantX:  50,
			wantY:  50,
		},
		{
			name:   "two points vertical",
			points: []types.Point{{X: 50, Y: 0}, {X: 50, Y: 100}},
			wantX:  50,
			wantY:  50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := edgeMidpoint(tt.points)

			tolerance := 0.1
			if abs(result.X-tt.wantX) > tolerance {
				t.Errorf("X = %v, want %v", result.X, tt.wantX)
			}
			if abs(result.Y-tt.wantY) > tolerance {
				t.Errorf("Y = %v, want %v", result.Y, tt.wantY)
			}
		})
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func TestPointsToPolylinePath(t *testing.T) {
	points := []types.Point{
		{X: 10, Y: 20},
		{X: 30, Y: 40},
		{X: 50, Y: 60},
	}

	result := pointsToPolylinePath(points)

	if !strings.Contains(result, "10.0,20.0") {
		t.Error("Should contain first point")
	}
	if !strings.Contains(result, "30.0,40.0") {
		t.Error("Should contain second point")
	}
	if !strings.Contains(result, "50.0,60.0") {
		t.Error("Should contain third point")
	}
}

func TestRenderSVG_EdgeWithBothArrows(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  200,
		Height: 100,
		Nodes:  []*types.PositionedNode{},
		Edges: []*types.PositionedEdge{
			{
				Source:        "A",
				Target:        "B",
				Style:         types.EdgeStyleSolid,
				HasArrowStart: true,
				HasArrowEnd:   true,
				Points:        []types.Point{{X: 10, Y: 50}, {X: 190, Y: 50}},
			},
		},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", false)

	if !strings.Contains(svg, "marker-start") {
		t.Error("Should contain marker-start for bidirectional arrow")
	}
	if !strings.Contains(svg, "marker-end") {
		t.Error("Should contain marker-end for bidirectional arrow")
	}
}

func TestRenderSVG_ThickEdge(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  200,
		Height: 100,
		Nodes:  []*types.PositionedNode{},
		Edges: []*types.PositionedEdge{
			{
				Source: "A",
				Target: "B",
				Style:  types.EdgeStyleThick,
				Points: []types.Point{{X: 10, Y: 50}, {X: 190, Y: 50}},
			},
		},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", false)

	// Thick edge should have doubled stroke width
	if !strings.Contains(svg, "polyline") {
		t.Error("Should contain polyline for edge")
	}
}

func TestRenderSVG_NestedGroups(t *testing.T) {
	graph := &types.PositionedGraph{
		Width:  400,
		Height: 300,
		Nodes:  []*types.PositionedNode{},
		Edges:  []*types.PositionedEdge{},
		Groups: []*types.PositionedGroup{
			{
				ID:     "outer",
				Label:  "Outer Group",
				X:      20,
				Y:      20,
				Width:  360,
				Height: 260,
				Children: []*types.PositionedGroup{
					{
						ID:     "inner",
						Label:  "Inner Group",
						X:      40,
						Y:      60,
						Width:  320,
						Height: 200,
					},
				},
			},
		},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", false)

	if !strings.Contains(svg, "Outer Group") {
		t.Error("Should contain outer group label")
	}
	if !strings.Contains(svg, "Inner Group") {
		t.Error("Should contain inner group label")
	}
}

func TestRenderSVG_StateShapesNoLabel(t *testing.T) {
	// State start and end with empty labels should render without text element
	graph := &types.PositionedGraph{
		Width:  200,
		Height: 100,
		Nodes: []*types.PositionedNode{
			{
				ID:     "start",
				Label:  "", // Empty label
				Shape:  types.ShapeStateStart,
				X:      50,
				Y:      25,
				Width:  28,
				Height: 28,
			},
		},
		Edges:  []*types.PositionedEdge{},
		Groups: []*types.PositionedGroup{},
	}

	colors := types.DefaultColors()
	svg := RenderSVG(graph, colors, "Inter", false)

	// Should render the circle but not add text for empty label
	if !strings.Contains(svg, "<circle") {
		t.Error("Should render state start circle")
	}
}

func TestDist(t *testing.T) {
	tests := []struct {
		a, b types.Point
		want float64
	}{
		{types.Point{X: 0, Y: 0}, types.Point{X: 3, Y: 4}, 5},
		{types.Point{X: 0, Y: 0}, types.Point{X: 0, Y: 0}, 0},
		{types.Point{X: 10, Y: 10}, types.Point{X: 10, Y: 20}, 10},
	}

	for _, tt := range tests {
		result := dist(tt.a, tt.b)
		tolerance := 0.01
		if abs(result-tt.want) > tolerance {
			t.Errorf("dist(%v, %v) = %v, want %v", tt.a, tt.b, result, tt.want)
		}
	}
}
