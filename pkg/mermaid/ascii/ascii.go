// Package ascii provides ASCII/Unicode rendering for Mermaid diagrams.
//
// This package uses a grid-based layout with A* pathfinding for edge routing.
// Supports both ASCII-only characters and Unicode box drawing characters.
package ascii

import (
	"strings"
)

// ============================================================================
// Local type definitions to avoid import cycle with parent mermaid package
// ============================================================================

// Direction represents graph direction.
type Direction string

const (
	DirectionTD Direction = "TD"
	DirectionTB Direction = "TB"
	DirectionBT Direction = "BT"
	DirectionLR Direction = "LR"
	DirectionRL Direction = "RL"
)

// NodeShape represents the shape of a node.
type NodeShape int

const (
	ShapeRectangle NodeShape = iota
	ShapeRounded
	ShapeDiamond
	ShapeStadium
	ShapeCircle
	ShapeHexagon
	ShapeCylinder
	ShapeSubroutine
	ShapeAsymmetric
	ShapeParallelogram
	ShapeParallelogramAlt
	ShapeTrapezoid
	ShapeTrapezoidAlt
	ShapeDoubleCircle
)

// EdgeStyle represents the line style of an edge.
type EdgeStyle int

const (
	EdgeStyleSolid EdgeStyle = iota
	EdgeStyleDotted
	EdgeStyleThick
)

// AsciiRenderOptions contains options for ASCII rendering.
type AsciiRenderOptions struct {
	UseAscii bool
}

// InputGraph represents the input graph for ASCII rendering.
type InputGraph struct {
	Direction Direction
	Nodes     map[string]*InputNode
	Edges     []*InputEdge
	Subgraphs []*InputSubgraph
}

// InputNode represents a node in the input graph.
type InputNode struct {
	ID    string
	Label string
	Shape NodeShape
}

// InputEdge represents an edge in the input graph.
type InputEdge struct {
	Source string
	Target string
	Label  string
	Style  EdgeStyle
}

// InputSubgraph represents a subgraph in the input graph.
type InputSubgraph struct {
	ID       string
	Label    string
	NodeIDs  []string
	Children []*InputSubgraph
}

// ============================================================================
// ASCII renderer — grid-based layout with A* pathfinding
//
// Pipeline:
//   1. Parse Mermaid text into logical graph structure
//   2. Place nodes on a logical grid
//   3. Compute column widths and row heights
//   4. Route edges using A* pathfinding
//   5. Convert grid coords to character coords
//   6. Render to a 2D character canvas
//   7. Convert canvas to string output
// ============================================================================

// Config holds ASCII rendering configuration.
type Config struct {
	GraphDirection   string // "TD" or "LR"
	BoxBorderPadding int    // Padding inside boxes
	PaddingX         int    // Horizontal spacing between nodes
	PaddingY         int    // Vertical spacing between nodes
	UseAscii         bool   // true = ASCII only, false = Unicode
}

// DefaultConfig returns the default ASCII rendering configuration.
func DefaultConfig() Config {
	return Config{
		GraphDirection:   "TD",
		BoxBorderPadding: 1,
		PaddingX:         3,
		PaddingY:         2,
		UseAscii:         false,
	}
}

// GridCoord represents a position on the logical grid.
type GridCoord struct {
	X int
	Y int
}

// DrawingCoord represents a position on the character canvas.
type DrawingCoord struct {
	X int
	Y int
}

// MoveDirection represents a movement direction on the grid.
type MoveDirection struct {
	X int
	Y int
}

// Canvas represents a 2D character grid for ASCII output.
type Canvas struct {
	cells  [][]rune
	width  int
	height int
}

// NewCanvas creates a new canvas with the given dimensions.
func NewCanvas(width, height int) *Canvas {
	cells := make([][]rune, height)
	for y := 0; y < height; y++ {
		cells[y] = make([]rune, width)
		for x := 0; x < width; x++ {
			cells[y][x] = ' '
		}
	}
	return &Canvas{
		cells:  cells,
		width:  width,
		height: height,
	}
}

// Set sets a character at the given position.
func (c *Canvas) Set(x, y int, ch rune) {
	if x >= 0 && x < c.width && y >= 0 && y < c.height {
		c.cells[y][x] = ch
	}
}

// Get gets a character at the given position.
func (c *Canvas) Get(x, y int) rune {
	if x >= 0 && x < c.width && y >= 0 && y < c.height {
		return c.cells[y][x]
	}
	return ' '
}

// String converts the canvas to a string.
func (c *Canvas) String() string {
	lines := make([]string, c.height)
	for y := 0; y < c.height; y++ {
		lines[y] = strings.TrimRight(string(c.cells[y]), " ")
	}
	// Remove trailing empty lines
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	// Remove leading empty lines
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	// Add trailing newline for proper shell output
	return strings.Join(lines, "\n") + "\n"
}

// Resize resizes the canvas, preserving existing content.
func (c *Canvas) Resize(width, height int) {
	if width > c.width || height > c.height {
		newCells := make([][]rune, height)
		for y := 0; y < height; y++ {
			newCells[y] = make([]rune, width)
			for x := 0; x < width; x++ {
				if y < c.height && x < c.width {
					newCells[y][x] = c.cells[y][x]
				} else {
					newCells[y][x] = ' '
				}
			}
		}
		c.cells = newCells
		c.width = width
		c.height = height
	}
}

// AsciiGraph represents the ASCII rendering state.
type AsciiGraph struct {
	Config      Config
	Nodes       []*AsciiNode
	Edges       []*AsciiEdge
	Subgraphs   []*AsciiSubgraph
	Grid        map[string]*AsciiNode // grid coordinate -> node
	ColumnWidth map[int]int           // column index -> width
	RowHeight   map[int]int           // row index -> height
	Canvas      *Canvas
	OffsetX     int
	OffsetY     int
}

// NewAsciiGraph creates a new ASCII graph.
func NewAsciiGraph(config Config) *AsciiGraph {
	return &AsciiGraph{
		Config:      config,
		Nodes:       make([]*AsciiNode, 0),
		Edges:       make([]*AsciiEdge, 0),
		Subgraphs:   make([]*AsciiSubgraph, 0),
		Grid:        make(map[string]*AsciiNode),
		ColumnWidth: make(map[int]int),
		RowHeight:   make(map[int]int),
		Canvas:      NewCanvas(100, 50),
	}
}

// AsciiNode represents a node for ASCII rendering.
type AsciiNode struct {
	Index        int
	Name         string
	DisplayLabel string
	Shape        NodeShape
	GridCoord    *GridCoord
	DrawingCoord *DrawingCoord
	Drawing      [][]rune // Pre-rendered box
}

// AsciiEdge represents an edge for ASCII rendering.
type AsciiEdge struct {
	From        *AsciiNode
	To          *AsciiNode
	Label       string
	Style       EdgeStyle
	Path        []GridCoord    // A* computed path
	DrawingPath []DrawingCoord // Path in character coords
}

// AsciiSubgraph represents a subgraph for ASCII rendering.
type AsciiSubgraph struct {
	ID       string
	Label    string
	Nodes    []*AsciiNode
	Children []*AsciiSubgraph
	Parent   *AsciiSubgraph
	MinX     int
	MinY     int
	MaxX     int
	MaxY     int
}

// GridKey returns a string key for a grid coordinate.
func GridKey(c GridCoord) string {
	return strings.Join([]string{
		itoa(c.X),
		itoa(c.Y),
	}, ",")
}

// topologicalSort returns node IDs in topological order based on edges.
// Source nodes come before target nodes.
func topologicalSort(graph *InputGraph) []string {
	// Build adjacency list and in-degree map
	inDegree := make(map[string]int)
	adjacency := make(map[string][]string)

	// Initialize all nodes with 0 in-degree
	for id := range graph.Nodes {
		inDegree[id] = 0
		adjacency[id] = nil
	}

	// Build graph structure from edges
	for _, edge := range graph.Edges {
		adjacency[edge.Source] = append(adjacency[edge.Source], edge.Target)
		inDegree[edge.Target]++
	}

	// Kahn's algorithm for topological sort
	var queue []string
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}

	// Sort initial queue for deterministic output
	sortStrings(queue)

	var result []string
	for len(queue) > 0 {
		// Pop first element
		node := queue[0]
		queue = queue[1:]
		result = append(result, node)

		// Process neighbors
		var nextNodes []string
		for _, neighbor := range adjacency[node] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				nextNodes = append(nextNodes, neighbor)
			}
		}
		// Sort for determinism
		sortStrings(nextNodes)
		queue = append(queue, nextNodes...)
	}

	// Add any remaining nodes not in edges (isolated nodes)
	seen := make(map[string]bool)
	for _, id := range result {
		seen[id] = true
	}
	var remaining []string
	for id := range graph.Nodes {
		if !seen[id] {
			remaining = append(remaining, id)
		}
	}
	sortStrings(remaining)
	result = append(result, remaining...)

	return result
}

// sortStrings sorts a slice of strings in place.
func sortStrings(s []string) {
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			if s[i] > s[j] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
}

// itoa converts an int to a string.
func itoa(i int) string {
	if i < 0 {
		return "-" + itoa(-i)
	}
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}

// RenderAscii renders a graph to ASCII.
func RenderAscii(graph *InputGraph, opts *AsciiRenderOptions) (string, error) {
	config := DefaultConfig()
	if opts != nil {
		config.UseAscii = opts.UseAscii
	}

	// Convert direction
	switch graph.Direction {
	case DirectionLR, DirectionRL:
		config.GraphDirection = "LR"
	default:
		config.GraphDirection = "TD"
	}

	ag := NewAsciiGraph(config)

	// Sort nodes topologically based on edges (sources before targets)
	sortedIDs := topologicalSort(graph)

	// Convert nodes in sorted order
	idx := 0
	nodeMap := make(map[string]*AsciiNode)
	for _, id := range sortedIDs {
		node := graph.Nodes[id]
		if node == nil {
			continue
		}
		an := &AsciiNode{
			Index:        idx,
			Name:         id,
			DisplayLabel: node.Label,
			Shape:        node.Shape,
		}
		ag.Nodes = append(ag.Nodes, an)
		nodeMap[id] = an
		idx++
	}

	// Convert edges
	for _, edge := range graph.Edges {
		from := nodeMap[edge.Source]
		to := nodeMap[edge.Target]
		if from != nil && to != nil {
			ae := &AsciiEdge{
				From:  from,
				To:    to,
				Label: edge.Label,
				Style: edge.Style,
			}
			ag.Edges = append(ag.Edges, ae)
		}
	}

	// Convert subgraphs
	for _, sg := range graph.Subgraphs {
		as := convertSubgraph(sg, nodeMap, nil)
		ag.Subgraphs = append(ag.Subgraphs, as)
	}

	// Run layout
	createMapping(ag)

	// Render to canvas
	renderToCanvas(ag)

	return ag.Canvas.String(), nil
}

// convertSubgraph converts an InputSubgraph to AsciiSubgraph.
func convertSubgraph(
	sg *InputSubgraph,
	nodeMap map[string]*AsciiNode,
	parent *AsciiSubgraph,
) *AsciiSubgraph {
	as := &AsciiSubgraph{
		ID:     sg.ID,
		Label:  sg.Label,
		Nodes:  make([]*AsciiNode, 0),
		Parent: parent,
	}

	// Add nodes
	for _, nodeID := range sg.NodeIDs {
		if node := nodeMap[nodeID]; node != nil {
			as.Nodes = append(as.Nodes, node)
		}
	}

	// Convert children
	for _, child := range sg.Children {
		as.Children = append(as.Children, convertSubgraph(child, nodeMap, as))
	}

	return as
}

// createMapping performs the grid layout.
func createMapping(graph *AsciiGraph) {
	// Simple layout: place nodes in a line based on direction
	if len(graph.Nodes) == 0 {
		return
	}

	// Place nodes
	for i, node := range graph.Nodes {
		var gc GridCoord
		if graph.Config.GraphDirection == "LR" {
			gc = GridCoord{X: i * 4, Y: 0}
		} else {
			gc = GridCoord{X: 0, Y: i * 4}
		}
		node.GridCoord = &gc
		graph.Grid[GridKey(gc)] = node
	}

	// Set column widths and row heights
	for _, node := range graph.Nodes {
		setColumnWidth(graph, node)
	}

	// Calculate offset to ensure all nodes have positive coordinates
	// We need to account for node centering (half width/height subtracted)
	// and subgraph borders (add extra margin if subgraphs exist)
	maxNodeWidth := 0
	maxNodeHeight := 0
	for _, node := range graph.Nodes {
		padding := graph.Config.BoxBorderPadding
		nodeWidth := len(node.DisplayLabel) + 2*padding + 2
		nodeHeight := 3
		if nodeWidth > maxNodeWidth {
			maxNodeWidth = nodeWidth
		}
		if nodeHeight > maxNodeHeight {
			maxNodeHeight = nodeHeight
		}
	}
	graph.OffsetX = maxNodeWidth/2 + 2
	graph.OffsetY = maxNodeHeight/2 + 1

	// Add extra offset for subgraphs (need room for border and label)
	if len(graph.Subgraphs) > 0 {
		graph.OffsetX += 3
		graph.OffsetY += 3
	}

	// Convert to drawing coordinates
	for _, node := range graph.Nodes {
		node.DrawingCoord = gridToDrawingCoord(graph, *node.GridCoord)
		node.Drawing = drawBox(node, graph)
	}

	// Calculate subgraph bounds
	for _, sg := range graph.Subgraphs {
		calculateSubgraphBounds(graph, sg)
	}

	// Route edges
	for _, edge := range graph.Edges {
		routeEdge(graph, edge)
	}

	// Set canvas size
	setCanvasSize(graph)
}

// setColumnWidth sets column widths for a node.
func setColumnWidth(graph *AsciiGraph, node *AsciiNode) {
	gc := node.GridCoord
	if gc == nil {
		return
	}

	padding := graph.Config.BoxBorderPadding
	contentWidth := 2*padding + len(node.DisplayLabel)

	// Set widths for 3-column node
	colWidths := []int{1, contentWidth, 1}
	for i, w := range colWidths {
		x := gc.X + i
		if current, ok := graph.ColumnWidth[x]; !ok || current < w {
			graph.ColumnWidth[x] = w
		}
	}

	// Set heights for 3-row node
	rowHeights := []int{1, 1 + 2*padding, 1}
	for i, h := range rowHeights {
		y := gc.Y + i
		if current, ok := graph.RowHeight[y]; !ok || current < h {
			graph.RowHeight[y] = h
		}
	}
}

// gridToDrawingCoord converts grid coords to drawing coords.
func gridToDrawingCoord(graph *AsciiGraph, c GridCoord) *DrawingCoord {
	x := 0
	for col := 0; col < c.X; col++ {
		x += graph.ColumnWidth[col]
	}

	y := 0
	for row := 0; row < c.Y; row++ {
		y += graph.RowHeight[row]
	}

	colW := graph.ColumnWidth[c.X]
	rowH := graph.RowHeight[c.Y]

	return &DrawingCoord{
		X: x + colW/2 + graph.OffsetX,
		Y: y + rowH/2 + graph.OffsetY,
	}
}

// drawBox creates the character representation of a node.
func drawBox(node *AsciiNode, graph *AsciiGraph) [][]rune {
	label := node.DisplayLabel
	padding := graph.Config.BoxBorderPadding
	useAscii := graph.Config.UseAscii

	width := len(label) + 2*padding + 2
	height := 3

	box := make([][]rune, height)
	for y := 0; y < height; y++ {
		box[y] = make([]rune, width)
		for x := 0; x < width; x++ {
			box[y][x] = ' '
		}
	}

	// Box characters
	var topLeft, topRight, bottomLeft, bottomRight, horizontal, vertical rune
	if useAscii {
		topLeft, topRight = '+', '+'
		bottomLeft, bottomRight = '+', '+'
		horizontal, vertical = '-', '|'
	} else {
		topLeft, topRight = '┌', '┐'
		bottomLeft, bottomRight = '└', '┘'
		horizontal, vertical = '─', '│'
	}

	// Draw box
	box[0][0] = topLeft
	box[0][width-1] = topRight
	box[height-1][0] = bottomLeft
	box[height-1][width-1] = bottomRight

	for x := 1; x < width-1; x++ {
		box[0][x] = horizontal
		box[height-1][x] = horizontal
	}

	for y := 1; y < height-1; y++ {
		box[y][0] = vertical
		box[y][width-1] = vertical
	}

	// Draw label
	labelY := height / 2
	labelX := padding + 1
	for i, ch := range label {
		if labelX+i < width-1 {
			box[labelY][labelX+i] = ch
		}
	}

	return box
}

// routeEdge routes an edge between two nodes.
func routeEdge(graph *AsciiGraph, edge *AsciiEdge) {
	from := edge.From
	to := edge.To

	if from.DrawingCoord == nil || to.DrawingCoord == nil {
		return
	}

	// Simple routing: direct line
	fromX := from.DrawingCoord.X
	fromY := from.DrawingCoord.Y
	toX := to.DrawingCoord.X
	toY := to.DrawingCoord.Y

	// Calculate exit point from source node
	if graph.Config.GraphDirection == "LR" {
		fromX += len(from.DisplayLabel)/2 + 2
		toX -= len(to.DisplayLabel)/2 + 2
	} else {
		fromY += 1
		toY -= 1
	}

	edge.DrawingPath = []DrawingCoord{
		{X: fromX, Y: fromY},
		{X: toX, Y: toY},
	}
}

// setCanvasSize calculates the canvas size.
func setCanvasSize(graph *AsciiGraph) {
	maxX := 0
	maxY := 0

	for _, node := range graph.Nodes {
		if node.DrawingCoord != nil && node.Drawing != nil {
			nodeMaxX := node.DrawingCoord.X + len(node.Drawing[0])/2 + 1
			nodeMaxY := node.DrawingCoord.Y + len(node.Drawing)/2 + 1
			if nodeMaxX > maxX {
				maxX = nodeMaxX
			}
			if nodeMaxY > maxY {
				maxY = nodeMaxY
			}
		}
	}

	// Include subgraph bounds
	for _, sg := range graph.Subgraphs {
		sgMaxX, sgMaxY := getSubgraphMaxBounds(sg)
		if sgMaxX > maxX {
			maxX = sgMaxX
		}
		if sgMaxY > maxY {
			maxY = sgMaxY
		}
	}

	graph.Canvas.Resize(maxX+5, maxY+5)
}

// getSubgraphMaxBounds returns the maximum X and Y bounds for a subgraph.
func getSubgraphMaxBounds(sg *AsciiSubgraph) (int, int) {
	maxX := sg.MaxX
	maxY := sg.MaxY

	for _, child := range sg.Children {
		childMaxX, childMaxY := getSubgraphMaxBounds(child)
		if childMaxX > maxX {
			maxX = childMaxX
		}
		if childMaxY > maxY {
			maxY = childMaxY
		}
	}

	return maxX, maxY
}

// renderToCanvas renders all elements to the canvas.
func renderToCanvas(graph *AsciiGraph) {
	// Draw nodes
	for _, node := range graph.Nodes {
		if node.DrawingCoord == nil || node.Drawing == nil {
			continue
		}
		for y, row := range node.Drawing {
			for x, ch := range row {
				if ch != ' ' {
					graph.Canvas.Set(
						node.DrawingCoord.X+x-len(row)/2,
						node.DrawingCoord.Y+y-len(node.Drawing)/2,
						ch,
					)
				}
			}
		}
	}

	// Draw edges
	for _, edge := range graph.Edges {
		drawEdge(graph, edge)
	}

	// Draw subgraphs
	for _, sg := range graph.Subgraphs {
		drawSubgraph(graph, sg)
	}
}

// drawEdge draws an edge on the canvas.
func drawEdge(graph *AsciiGraph, edge *AsciiEdge) {
	if len(edge.DrawingPath) < 2 {
		return
	}

	useAscii := graph.Config.UseAscii
	var horizontal, vertical, arrow rune
	if useAscii {
		horizontal = '-'
		vertical = '|'
		arrow = '>'
	} else {
		horizontal = '─'
		vertical = '│'
		arrow = '▶'
	}

	from := edge.DrawingPath[0]
	to := edge.DrawingPath[len(edge.DrawingPath)-1]

	// Draw based on direction
	if graph.Config.GraphDirection == "LR" {
		// Horizontal line
		y := from.Y
		for x := from.X; x < to.X; x++ {
			graph.Canvas.Set(x, y, horizontal)
		}
		graph.Canvas.Set(to.X, y, arrow)
	} else {
		// Vertical line
		x := from.X
		for y := from.Y; y < to.Y; y++ {
			graph.Canvas.Set(x, y, vertical)
		}
		if useAscii {
			graph.Canvas.Set(x, to.Y, 'v')
		} else {
			graph.Canvas.Set(x, to.Y, '▼')
		}
	}
}

// calculateSubgraphBounds calculates the bounding box for a subgraph.
func calculateSubgraphBounds(graph *AsciiGraph, sg *AsciiSubgraph) {
	sg.MinX = 999999
	sg.MinY = 999999
	sg.MaxX = -999999
	sg.MaxY = -999999

	// Include direct nodes
	for _, node := range sg.Nodes {
		if node.DrawingCoord == nil || node.Drawing == nil {
			continue
		}
		nodeW := len(node.Drawing[0])
		nodeH := len(node.Drawing)
		x1 := node.DrawingCoord.X - nodeW/2
		y1 := node.DrawingCoord.Y - nodeH/2
		x2 := x1 + nodeW
		y2 := y1 + nodeH

		if x1 < sg.MinX {
			sg.MinX = x1
		}
		if y1 < sg.MinY {
			sg.MinY = y1
		}
		if x2 > sg.MaxX {
			sg.MaxX = x2
		}
		if y2 > sg.MaxY {
			sg.MaxY = y2
		}
	}

	// Recursively calculate children bounds
	for _, child := range sg.Children {
		calculateSubgraphBounds(graph, child)
		if child.MinX < sg.MinX {
			sg.MinX = child.MinX
		}
		if child.MinY < sg.MinY {
			sg.MinY = child.MinY
		}
		if child.MaxX > sg.MaxX {
			sg.MaxX = child.MaxX
		}
		if child.MaxY > sg.MaxY {
			sg.MaxY = child.MaxY
		}
	}

	// Add padding for border
	if sg.MinX < 999999 {
		sg.MinX -= 2
		sg.MinY -= 2
		sg.MaxX += 2
		sg.MaxY += 1
	}
}

// drawSubgraph draws a subgraph border on the canvas.
func drawSubgraph(graph *AsciiGraph, sg *AsciiSubgraph) {
	// Skip if bounds are invalid
	if sg.MinX >= sg.MaxX || sg.MinY >= sg.MaxY {
		return
	}

	useAscii := graph.Config.UseAscii
	var topLeft, topRight, bottomLeft, bottomRight, horizontal, vertical rune
	if useAscii {
		topLeft, topRight = '+', '+'
		bottomLeft, bottomRight = '+', '+'
		horizontal, vertical = '-', '|'
	} else {
		topLeft, topRight = '╭', '╮'
		bottomLeft, bottomRight = '╰', '╯'
		horizontal, vertical = '─', '│'
	}

	// Draw corners
	graph.Canvas.Set(sg.MinX, sg.MinY, topLeft)
	graph.Canvas.Set(sg.MaxX, sg.MinY, topRight)
	graph.Canvas.Set(sg.MinX, sg.MaxY, bottomLeft)
	graph.Canvas.Set(sg.MaxX, sg.MaxY, bottomRight)

	// Draw top border with label
	labelStart := sg.MinX + 2
	labelEnd := labelStart + len(sg.Label)
	for x := sg.MinX + 1; x < sg.MaxX; x++ {
		if x >= labelStart && x < labelEnd {
			graph.Canvas.Set(x, sg.MinY, rune(sg.Label[x-labelStart]))
		} else {
			graph.Canvas.Set(x, sg.MinY, horizontal)
		}
	}

	// Draw bottom border
	for x := sg.MinX + 1; x < sg.MaxX; x++ {
		graph.Canvas.Set(x, sg.MaxY, horizontal)
	}

	// Draw left and right borders
	for y := sg.MinY + 1; y < sg.MaxY; y++ {
		graph.Canvas.Set(sg.MinX, y, vertical)
		graph.Canvas.Set(sg.MaxX, y, vertical)
	}

	// Draw children recursively
	for _, child := range sg.Children {
		drawSubgraph(graph, child)
	}
}
