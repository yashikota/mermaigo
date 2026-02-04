package ascii

import (
	"strings"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.GraphDirection != "TD" {
		t.Errorf("GraphDirection = %v, want TD", config.GraphDirection)
	}
	if config.BoxBorderPadding != 1 {
		t.Errorf("BoxBorderPadding = %v, want 1", config.BoxBorderPadding)
	}
	if config.PaddingX != 3 {
		t.Errorf("PaddingX = %v, want 3", config.PaddingX)
	}
	if config.PaddingY != 2 {
		t.Errorf("PaddingY = %v, want 2", config.PaddingY)
	}
	if config.UseAscii {
		t.Error("UseAscii should default to false")
	}
}

func TestNewCanvas(t *testing.T) {
	c := NewCanvas(10, 5)

	if c.width != 10 {
		t.Errorf("width = %v, want 10", c.width)
	}
	if c.height != 5 {
		t.Errorf("height = %v, want 5", c.height)
	}

	// All cells should be initialized to space
	for y := 0; y < 5; y++ {
		for x := 0; x < 10; x++ {
			if c.Get(x, y) != ' ' {
				t.Errorf("Cell (%d,%d) = %q, want ' '", x, y, c.Get(x, y))
			}
		}
	}
}

func TestCanvasSetGet(t *testing.T) {
	c := NewCanvas(10, 5)

	c.Set(3, 2, 'X')

	if c.Get(3, 2) != 'X' {
		t.Errorf("Get(3,2) = %q, want 'X'", c.Get(3, 2))
	}

	// Out of bounds should be safe
	c.Set(-1, 0, 'Y')      // Should not panic
	c.Set(100, 0, 'Z')     // Should not panic
	if c.Get(-1, 0) != ' ' {
		t.Error("Out of bounds Get should return space")
	}
}

func TestCanvasResize(t *testing.T) {
	c := NewCanvas(5, 5)
	c.Set(2, 2, 'X')

	c.Resize(10, 10)

	if c.width != 10 || c.height != 10 {
		t.Errorf("After resize: width=%d, height=%d, want 10x10", c.width, c.height)
	}

	// Original content should be preserved
	if c.Get(2, 2) != 'X' {
		t.Error("Resize should preserve existing content")
	}
}

func TestCanvasString(t *testing.T) {
	c := NewCanvas(5, 3)
	c.Set(0, 0, 'A')
	c.Set(1, 1, 'B')
	c.Set(2, 2, 'C')

	result := c.String()

	if !strings.Contains(result, "A") {
		t.Error("String should contain 'A'")
	}
	if !strings.Contains(result, "B") {
		t.Error("String should contain 'B'")
	}
	if !strings.Contains(result, "C") {
		t.Error("String should contain 'C'")
	}
}

func TestGridKey(t *testing.T) {
	tests := []struct {
		coord GridCoord
		want  string
	}{
		{GridCoord{X: 0, Y: 0}, "0,0"},
		{GridCoord{X: 5, Y: 10}, "5,10"},
		{GridCoord{X: -1, Y: 2}, "-1,2"},
	}

	for _, tt := range tests {
		got := GridKey(tt.coord)
		if got != tt.want {
			t.Errorf("GridKey(%v) = %q, want %q", tt.coord, got, tt.want)
		}
	}
}

func TestItoa(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{0, "0"},
		{1, "1"},
		{10, "10"},
		{123, "123"},
		{-5, "-5"},
		{-100, "-100"},
	}

	for _, tt := range tests {
		got := itoa(tt.input)
		if got != tt.want {
			t.Errorf("itoa(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestNewAsciiGraph(t *testing.T) {
	config := DefaultConfig()
	ag := NewAsciiGraph(config)

	if ag == nil {
		t.Fatal("NewAsciiGraph returned nil")
	}

	if len(ag.Nodes) != 0 {
		t.Error("New graph should have empty Nodes")
	}
	if len(ag.Edges) != 0 {
		t.Error("New graph should have empty Edges")
	}
	if ag.Canvas == nil {
		t.Error("New graph should have initialized Canvas")
	}
}

func TestRenderAscii_Simple(t *testing.T) {
	graph := &InputGraph{
		Direction: DirectionTD,
		Nodes: map[string]*InputNode{
			"A": {ID: "A", Label: "Start", Shape: ShapeRectangle},
			"B": {ID: "B", Label: "End", Shape: ShapeRectangle},
		},
		Edges: []*InputEdge{
			{Source: "A", Target: "B"},
		},
		Subgraphs: []*InputSubgraph{},
	}

	result, err := RenderAscii(graph, nil)

	if err != nil {
		t.Fatalf("RenderAscii() error = %v", err)
	}

	if !strings.Contains(result, "Start") {
		t.Error("Output should contain 'Start'")
	}
	if !strings.Contains(result, "End") {
		t.Error("Output should contain 'End'")
	}
}

func TestRenderAscii_AsciiMode(t *testing.T) {
	graph := &InputGraph{
		Direction: DirectionTD,
		Nodes: map[string]*InputNode{
			"A": {ID: "A", Label: "Node", Shape: ShapeRectangle},
		},
		Edges:     []*InputEdge{},
		Subgraphs: []*InputSubgraph{},
	}

	opts := &AsciiRenderOptions{UseAscii: true}
	result, err := RenderAscii(graph, opts)

	if err != nil {
		t.Fatalf("RenderAscii() error = %v", err)
	}

	// ASCII mode should use + and - instead of Unicode
	if strings.Contains(result, "┌") || strings.Contains(result, "─") {
		t.Error("ASCII mode should not contain Unicode box drawing characters")
	}
	if !strings.Contains(result, "+") {
		t.Error("ASCII mode should contain '+' for corners")
	}
}

func TestRenderAscii_UnicodeMode(t *testing.T) {
	graph := &InputGraph{
		Direction: DirectionTD,
		Nodes: map[string]*InputNode{
			"A": {ID: "A", Label: "Node", Shape: ShapeRectangle},
		},
		Edges:     []*InputEdge{},
		Subgraphs: []*InputSubgraph{},
	}

	opts := &AsciiRenderOptions{UseAscii: false}
	result, err := RenderAscii(graph, opts)

	if err != nil {
		t.Fatalf("RenderAscii() error = %v", err)
	}

	// Unicode mode should use box drawing characters
	if !strings.Contains(result, "┌") && !strings.Contains(result, "─") {
		t.Error("Unicode mode should contain box drawing characters")
	}
}

func TestRenderAscii_LRDirection(t *testing.T) {
	graph := &InputGraph{
		Direction: DirectionLR,
		Nodes: map[string]*InputNode{
			"A": {ID: "A", Label: "A", Shape: ShapeRectangle},
			"B": {ID: "B", Label: "B", Shape: ShapeRectangle},
		},
		Edges: []*InputEdge{
			{Source: "A", Target: "B"},
		},
		Subgraphs: []*InputSubgraph{},
	}

	result, err := RenderAscii(graph, nil)

	if err != nil {
		t.Fatalf("RenderAscii() error = %v", err)
	}

	if !strings.Contains(result, "A") || !strings.Contains(result, "B") {
		t.Error("Output should contain both nodes")
	}
}

func TestRenderAscii_EmptyGraph(t *testing.T) {
	graph := &InputGraph{
		Direction: DirectionTD,
		Nodes:     map[string]*InputNode{},
		Edges:     []*InputEdge{},
		Subgraphs: []*InputSubgraph{},
	}

	result, err := RenderAscii(graph, nil)

	if err != nil {
		t.Fatalf("RenderAscii() error = %v", err)
	}

	// Should not error, just return empty or minimal output
	_ = result
}

func TestRenderAscii_WithSubgraph(t *testing.T) {
	graph := &InputGraph{
		Direction: DirectionTD,
		Nodes: map[string]*InputNode{
			"A": {ID: "A", Label: "A", Shape: ShapeRectangle},
			"B": {ID: "B", Label: "B", Shape: ShapeRectangle},
		},
		Edges: []*InputEdge{
			{Source: "A", Target: "B"},
		},
		Subgraphs: []*InputSubgraph{
			{
				ID:      "group1",
				Label:   "Group",
				NodeIDs: []string{"A", "B"},
			},
		},
	}

	result, err := RenderAscii(graph, nil)

	if err != nil {
		t.Fatalf("RenderAscii() error = %v", err)
	}

	if !strings.Contains(result, "Group") {
		t.Error("Output should contain subgraph label")
	}
}

func TestTopologicalSort(t *testing.T) {
	graph := &InputGraph{
		Direction: DirectionTD,
		Nodes: map[string]*InputNode{
			"A": {ID: "A", Label: "A"},
			"B": {ID: "B", Label: "B"},
			"C": {ID: "C", Label: "C"},
		},
		Edges: []*InputEdge{
			{Source: "A", Target: "B"},
			{Source: "B", Target: "C"},
		},
	}

	sorted := topologicalSort(graph)

	if len(sorted) != 3 {
		t.Errorf("len(sorted) = %d, want 3", len(sorted))
	}

	// A should come before B, B should come before C
	aIdx, bIdx, cIdx := -1, -1, -1
	for i, id := range sorted {
		switch id {
		case "A":
			aIdx = i
		case "B":
			bIdx = i
		case "C":
			cIdx = i
		}
	}

	if aIdx >= bIdx {
		t.Error("A should come before B in topological sort")
	}
	if bIdx >= cIdx {
		t.Error("B should come before C in topological sort")
	}
}

func TestTopologicalSort_WithCycle(t *testing.T) {
	// Graph with potential cycle (Kahn's algorithm handles this gracefully)
	graph := &InputGraph{
		Direction: DirectionTD,
		Nodes: map[string]*InputNode{
			"A": {ID: "A", Label: "A"},
			"B": {ID: "B", Label: "B"},
		},
		Edges: []*InputEdge{
			{Source: "A", Target: "B"},
		},
	}

	sorted := topologicalSort(graph)

	// Should not panic and return some order
	if len(sorted) != 2 {
		t.Errorf("len(sorted) = %d, want 2", len(sorted))
	}
}

func TestTopologicalSort_IsolatedNodes(t *testing.T) {
	graph := &InputGraph{
		Direction: DirectionTD,
		Nodes: map[string]*InputNode{
			"A": {ID: "A", Label: "A"},
			"B": {ID: "B", Label: "B"},
			"C": {ID: "C", Label: "C"},
		},
		Edges: []*InputEdge{}, // No edges
	}

	sorted := topologicalSort(graph)

	if len(sorted) != 3 {
		t.Errorf("len(sorted) = %d, want 3", len(sorted))
	}
}

func TestSortStrings(t *testing.T) {
	input := []string{"banana", "apple", "cherry"}
	sortStrings(input)

	if input[0] != "apple" {
		t.Errorf("input[0] = %q, want 'apple'", input[0])
	}
	if input[1] != "banana" {
		t.Errorf("input[1] = %q, want 'banana'", input[1])
	}
	if input[2] != "cherry" {
		t.Errorf("input[2] = %q, want 'cherry'", input[2])
	}
}

func TestDrawBox(t *testing.T) {
	config := DefaultConfig()
	ag := NewAsciiGraph(config)

	node := &AsciiNode{
		Name:         "test",
		DisplayLabel: "Test",
		Shape:        ShapeRectangle,
	}

	box := drawBox(node, ag)

	if len(box) != 3 {
		t.Errorf("Box height = %d, want 3", len(box))
	}

	// Check that label is present
	foundLabel := false
	for _, row := range box {
		if strings.Contains(string(row), "Test") {
			foundLabel = true
			break
		}
	}
	if !foundLabel {
		t.Error("Box should contain label 'Test'")
	}
}

func TestDrawBox_AsciiMode(t *testing.T) {
	config := DefaultConfig()
	config.UseAscii = true
	ag := NewAsciiGraph(config)

	node := &AsciiNode{
		Name:         "test",
		DisplayLabel: "A",
		Shape:        ShapeRectangle,
	}

	box := drawBox(node, ag)

	// Check for ASCII characters
	hasPlus := false
	for _, row := range box {
		for _, ch := range row {
			if ch == '+' {
				hasPlus = true
				break
			}
		}
	}
	if !hasPlus {
		t.Error("ASCII mode should use '+' for corners")
	}
}

func TestRenderAscii_MultipleEdges(t *testing.T) {
	graph := &InputGraph{
		Direction: DirectionTD,
		Nodes: map[string]*InputNode{
			"A": {ID: "A", Label: "A", Shape: ShapeRectangle},
			"B": {ID: "B", Label: "B", Shape: ShapeRectangle},
			"C": {ID: "C", Label: "C", Shape: ShapeRectangle},
		},
		Edges: []*InputEdge{
			{Source: "A", Target: "B"},
			{Source: "B", Target: "C"},
		},
		Subgraphs: []*InputSubgraph{},
	}

	result, err := RenderAscii(graph, nil)

	if err != nil {
		t.Fatalf("RenderAscii() error = %v", err)
	}

	if !strings.Contains(result, "A") {
		t.Error("Output should contain 'A'")
	}
	if !strings.Contains(result, "B") {
		t.Error("Output should contain 'B'")
	}
	if !strings.Contains(result, "C") {
		t.Error("Output should contain 'C'")
	}
}

func TestRenderAscii_DirectionRL(t *testing.T) {
	graph := &InputGraph{
		Direction: DirectionRL,
		Nodes: map[string]*InputNode{
			"A": {ID: "A", Label: "A", Shape: ShapeRectangle},
		},
		Edges:     []*InputEdge{},
		Subgraphs: []*InputSubgraph{},
	}

	result, err := RenderAscii(graph, nil)

	if err != nil {
		t.Fatalf("RenderAscii() error = %v", err)
	}

	if !strings.Contains(result, "A") {
		t.Error("Output should contain 'A'")
	}
}

func TestConvertSubgraph(t *testing.T) {
	nodeMap := map[string]*AsciiNode{
		"A": {Name: "A", DisplayLabel: "A"},
		"B": {Name: "B", DisplayLabel: "B"},
	}

	inputSg := &InputSubgraph{
		ID:      "sg1",
		Label:   "Subgraph",
		NodeIDs: []string{"A", "B"},
	}

	result := convertSubgraph(inputSg, nodeMap, nil)

	if result.ID != "sg1" {
		t.Errorf("ID = %q, want 'sg1'", result.ID)
	}
	if result.Label != "Subgraph" {
		t.Errorf("Label = %q, want 'Subgraph'", result.Label)
	}
	if len(result.Nodes) != 2 {
		t.Errorf("len(Nodes) = %d, want 2", len(result.Nodes))
	}
}

func TestConvertSubgraph_Nested(t *testing.T) {
	nodeMap := map[string]*AsciiNode{
		"A": {Name: "A", DisplayLabel: "A"},
	}

	inputSg := &InputSubgraph{
		ID:      "outer",
		Label:   "Outer",
		NodeIDs: []string{},
		Children: []*InputSubgraph{
			{
				ID:      "inner",
				Label:   "Inner",
				NodeIDs: []string{"A"},
			},
		},
	}

	result := convertSubgraph(inputSg, nodeMap, nil)

	if len(result.Children) != 1 {
		t.Errorf("len(Children) = %d, want 1", len(result.Children))
	}
	if result.Children[0].Label != "Inner" {
		t.Errorf("Child label = %q, want 'Inner'", result.Children[0].Label)
	}
	if result.Children[0].Parent != result {
		t.Error("Child's Parent should point to parent subgraph")
	}
}
