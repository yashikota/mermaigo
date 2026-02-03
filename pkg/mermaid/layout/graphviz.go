// Package layout provides graph layout engines using go-graphviz.
package layout

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/goccy/go-graphviz"
	"github.com/goccy/go-graphviz/cgraph"
	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// ============================================================================
// Layout engine — converts MermaidGraph to PositionedGraph via Graphviz
//
// Pipeline:
//   1. Estimate node sizes from label text + shape padding
//   2. Build Graphviz DOT graph (nodes, edges, subgraphs)
//   3. Run layout synchronously
//   4. Extract positions back into our PositionedGraph format
// ============================================================================

// LayoutOptions configures the layout engine.
type LayoutOptions struct {
	Padding      float64 // Canvas padding in px. Default: 40
	NodeSpacing  float64 // Horizontal spacing between sibling nodes. Default: 24
	LayerSpacing float64 // Vertical spacing between layers. Default: 40
}

// DefaultLayoutOptions returns default layout options.
func DefaultLayoutOptions() LayoutOptions {
	return LayoutOptions{
		Padding:      40,
		NodeSpacing:  24,
		LayerSpacing: 40,
	}
}

// Shapes that render as circles — need edge endpoint clipping to the circle boundary
var circularShapes = map[types.NodeShape]bool{
	types.ShapeCircle:       true,
	types.ShapeDoubleCircle: true,
	types.ShapeStateStart:   true,
	types.ShapeStateEnd:     true,
}

// Non-rectangular shapes — skip rectangular endpoint clipping for these
var nonRectShapes = map[types.NodeShape]bool{
	types.ShapeDiamond:      true,
	types.ShapeCircle:       true,
	types.ShapeDoubleCircle: true,
	types.ShapeStateStart:   true,
	types.ShapeStateEnd:     true,
}

// LayoutFlowchart lays out a parsed mermaid graph using Graphviz.
// Returns a fully positioned graph ready for SVG rendering.
func LayoutFlowchart(graph *types.MermaidGraph, opts *LayoutOptions) (*types.PositionedGraph, error) {
	if opts == nil {
		defaultOpts := DefaultLayoutOptions()
		opts = &defaultOpts
	}

	ctx := context.Background()
	gv, err := graphviz.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create graphviz: %w", err)
	}
	defer gv.Close()

	g, err := gv.Graph()
	if err != nil {
		return nil, fmt.Errorf("failed to create graph: %w", err)
	}
	defer g.Close()

	// Set graph attributes
	g.SetRankDir(directionToGraphviz(graph.Direction))
	g.SetNodeSeparator(opts.NodeSpacing / 72.0)  // Graphviz uses inches
	g.SetRankSeparator(opts.LayerSpacing / 72.0) // Graphviz uses inches

	// Track nodes for later position extraction
	nodeMap := make(map[string]*cgraph.Node)
	nodeSizes := make(map[string]types.Point)

	// Collect node IDs that belong to subgraphs
	subgraphNodeIDs := make(map[string]bool)
	for _, sg := range graph.Subgraphs {
		collectSubgraphNodeIDs(sg, subgraphNodeIDs)
	}

	// Add top-level nodes (those not in any subgraph)
	for id, node := range graph.Nodes {
		if !subgraphNodeIDs[id] {
			size := estimateNodeSize(node.Label, node.Shape)
			gNode, err := g.CreateNodeByName(id)
			if err != nil {
				return nil, fmt.Errorf("failed to create node %s: %w", id, err)
			}
			gNode.SetLabel(node.Label)
			gNode.SetWidth(size.X / 72.0)  // Convert to inches
			gNode.SetHeight(size.Y / 72.0)
			gNode.SetShape(cgraph.BoxShape) // Use box for layout
			gNode.SetFixedSize(true)
			nodeMap[id] = gNode
			nodeSizes[id] = size
		}
	}

	// Add subgraphs and their nodes
	for _, sg := range graph.Subgraphs {
		err := addSubgraphToGraphviz(g, sg, graph, nodeMap, nodeSizes)
		if err != nil {
			return nil, err
		}
	}

	// Add edges
	for _, edge := range graph.Edges {
		srcNode := nodeMap[edge.Source]
		tgtNode := nodeMap[edge.Target]
		if srcNode == nil || tgtNode == nil {
			continue
		}

		gEdge, err := g.CreateEdgeByName("", srcNode, tgtNode)
		if err != nil {
			continue
		}
		if edge.Label != "" {
			gEdge.SetLabel(edge.Label)
		}
	}

	// Run layout
	gv.SetLayout(graphviz.DOT)

	// Render to XDOT format to get positions
	var buf bytes.Buffer
	if err := gv.Render(ctx, g, graphviz.XDOT, &buf); err != nil {
		return nil, fmt.Errorf("layout failed: %w", err)
	}

	// Extract positions from the rendered graph
	return extractPositionedGraphFromDOT(buf.String(), graph, nodeSizes, opts.Padding)
}

// directionToGraphviz converts mermaid direction to graphviz rankdir.
func directionToGraphviz(dir types.Direction) cgraph.RankDir {
	switch dir {
	case types.DirectionLR:
		return cgraph.LRRank
	case types.DirectionRL:
		return cgraph.RLRank
	case types.DirectionBT:
		return cgraph.BTRank
	case types.DirectionTD, types.DirectionTB:
		fallthrough
	default:
		return cgraph.TBRank
	}
}

// estimateNodeSize estimates node size based on label text + shape padding.
func estimateNodeSize(label string, shape types.NodeShape) types.Point {
	textWidth := types.EstimateTextWidth(label, types.FontSizes.NodeLabel, types.FontWeights.NodeLabel)

	width := textWidth + types.NodePadding.Horizontal*2
	height := types.FontSizes.NodeLabel + types.NodePadding.Vertical*2

	// Diamonds need extra space
	if shape == types.ShapeDiamond {
		side := math.Max(width, height) + types.NodePadding.DiamondExtra
		width = side
		height = side
	}

	// Circles: bounding box must be square
	if shape == types.ShapeCircle || shape == types.ShapeDoubleCircle {
		diameter := math.Ceil(math.Sqrt(width*width+height*height)) + 8
		if shape == types.ShapeDoubleCircle {
			diameter += 12
		}
		width = diameter
		height = diameter
	}

	// Hexagons need extra horizontal padding
	if shape == types.ShapeHexagon {
		width += types.NodePadding.Horizontal
	}

	// Trapezoids need extra horizontal padding
	if shape == types.ShapeTrapezoid || shape == types.ShapeTrapezoidAlt {
		width += types.NodePadding.Horizontal
	}

	// Asymmetric flag shape
	if shape == types.ShapeAsymmetric {
		width += 12
	}

	// Cylinder needs extra vertical space
	if shape == types.ShapeCylinder {
		height += 14
	}

	// State diagram pseudostates — small fixed-size circles
	if shape == types.ShapeStateStart || shape == types.ShapeStateEnd {
		width = 28
		height = 28
	}

	// Minimum sizes
	width = math.Max(width, 60)
	height = math.Max(height, 36)

	return types.Point{X: width, Y: height}
}

// addSubgraphToGraphviz adds a subgraph and its children to the graphviz graph.
func addSubgraphToGraphviz(
	g *cgraph.Graph,
	sg *types.MermaidSubgraph,
	graph *types.MermaidGraph,
	nodeMap map[string]*cgraph.Node,
	nodeSizes map[string]types.Point,
) error {
	// Create a subgraph (cluster)
	subG, err := g.CreateSubGraphByName("cluster_" + sg.ID)
	if err != nil {
		return fmt.Errorf("failed to create subgraph %s: %w", sg.ID, err)
	}
	subG.SetLabel(sg.Label)

	// Add direct child nodes
	for _, nodeID := range sg.NodeIDs {
		node := graph.Nodes[nodeID]
		if node == nil {
			continue
		}

		size := estimateNodeSize(node.Label, node.Shape)
		gNode, err := subG.CreateNodeByName(nodeID)
		if err != nil {
			return fmt.Errorf("failed to create node %s: %w", nodeID, err)
		}
		gNode.SetLabel(node.Label)
		gNode.SetWidth(size.X / 72.0)
		gNode.SetHeight(size.Y / 72.0)
		gNode.SetShape(cgraph.BoxShape)
		gNode.SetFixedSize(true)
		nodeMap[nodeID] = gNode
		nodeSizes[nodeID] = size
	}

	// Add nested subgraphs (recursively)
	for _, child := range sg.Children {
		if err := addSubgraphToGraphviz(g, child, graph, nodeMap, nodeSizes); err != nil {
			return err
		}
	}

	return nil
}

// collectSubgraphNodeIDs recursively collects all node IDs in subgraphs.
func collectSubgraphNodeIDs(sg *types.MermaidSubgraph, out map[string]bool) {
	out[sg.ID] = true
	for _, id := range sg.NodeIDs {
		out[id] = true
	}
	for _, child := range sg.Children {
		collectSubgraphNodeIDs(child, out)
	}
}

// extractPositionedGraphFromDOT parses the XDOT output and extracts positions.
func extractPositionedGraphFromDOT(
	dot string,
	graph *types.MermaidGraph,
	nodeSizes map[string]types.Point,
	padding float64,
) (*types.PositionedGraph, error) {
	result := &types.PositionedGraph{
		Nodes:  make([]*types.PositionedNode, 0),
		Edges:  make([]*types.PositionedEdge, 0),
		Groups: make([]*types.PositionedGroup, 0),
	}

	// Parse node positions from XDOT
	nodePositions := parseNodePositions(dot)

	// First pass: find bounding box from Graphviz positions
	// Graphviz uses bottom-left origin (Y increases upward)
	gvMinY := math.MaxFloat64
	gvMaxY := -math.MaxFloat64

	for _, pos := range nodePositions {
		gvMinY = math.Min(gvMinY, pos.Y)
		gvMaxY = math.Max(gvMaxY, pos.Y)
	}

	// Handle empty graph
	if gvMinY == math.MaxFloat64 {
		gvMinY = 0
		gvMaxY = 100
	}

	// Second pass: convert positions, flip Y axis, and build result
	minX, maxX := math.MaxFloat64, -math.MaxFloat64
	minY, maxY := math.MaxFloat64, -math.MaxFloat64

	for id, node := range graph.Nodes {
		pos, hasPos := nodePositions[id]
		size := nodeSizes[id]

		if !hasPos {
			// Use default position if not found
			pos = types.Point{X: 100, Y: 50}
		}

		// Flip Y axis: SVG has Y=0 at top, Graphviz has Y=0 at bottom
		// Transform: svgY = gvMaxY - gvY
		flippedY := gvMaxY - pos.Y

		// Position is center in Graphviz, convert to top-left for SVG
		x := pos.X - size.X/2
		y := flippedY - size.Y/2

		// Update SVG bounds
		minX = math.Min(minX, x)
		minY = math.Min(minY, y)
		maxX = math.Max(maxX, x+size.X)
		maxY = math.Max(maxY, y+size.Y)

		result.Nodes = append(result.Nodes, &types.PositionedNode{
			ID:          id,
			Label:       node.Label,
			Shape:       node.Shape,
			X:           x,
			Y:           y,
			Width:       size.X,
			Height:      size.Y,
			InlineStyle: resolveNodeStyle(graph, id),
		})
	}

	// Extract edges (using flipped Y coordinates)
	for _, edge := range graph.Edges {
		srcPos := nodePositions[edge.Source]
		tgtPos := nodePositions[edge.Target]

		// Flip Y axis for edge points too
		srcFlippedY := gvMaxY - srcPos.Y
		tgtFlippedY := gvMaxY - tgtPos.Y

		points := []types.Point{
			{X: srcPos.X, Y: srcFlippedY},
			{X: tgtPos.X, Y: tgtFlippedY},
		}

		// Get label position if edge has a label
		var labelPos *types.Point
		if edge.Label != "" && len(points) >= 2 {
			midX := (points[0].X + points[1].X) / 2
			midY := (points[0].Y + points[1].Y) / 2
			labelPos = &types.Point{X: midX, Y: midY}
		}

		result.Edges = append(result.Edges, &types.PositionedEdge{
			Source:        edge.Source,
			Target:        edge.Target,
			Label:         edge.Label,
			Style:         edge.Style,
			HasArrowStart: edge.HasArrowStart,
			HasArrowEnd:   edge.HasArrowEnd,
			Points:        points,
			LabelPosition: labelPos,
		})
	}

	// Extract subgraph positions (using node bounds)
	for _, sg := range graph.Subgraphs {
		group := extractGroupFromNodes(sg, nodePositions, nodeSizes)
		if group != nil {
			result.Groups = append(result.Groups, group)
		}
	}

	// Handle empty graph
	if minX == math.MaxFloat64 {
		minX, minY = 0, 0
		maxX, maxY = 200, 100
	}

	// Shift all coordinates so the diagram starts at (padding, padding)
	shiftX := padding - minX
	shiftY := padding - minY

	for _, node := range result.Nodes {
		node.X += shiftX
		node.Y += shiftY
	}

	for _, edge := range result.Edges {
		for i := range edge.Points {
			edge.Points[i].X += shiftX
			edge.Points[i].Y += shiftY
		}
		if edge.LabelPosition != nil {
			edge.LabelPosition.X += shiftX
			edge.LabelPosition.Y += shiftY
		}
	}

	for _, group := range result.Groups {
		shiftGroup(group, shiftX, shiftY)
	}

	result.Width = (maxX - minX) + padding*2
	result.Height = (maxY - minY) + padding*2

	return result, nil
}

// parseNodePositions extracts node positions from XDOT format.
// XDOT format can be multi-line:
//
//	A	[label=Start,
//	    pos="38.932,162",
//	    width=1];
func parseNodePositions(dot string) map[string]types.Point {
	positions := make(map[string]types.Point)

	lines := strings.Split(dot, "\n")
	var currentNode string

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines and certain declarations
		if line == "" || line == "{" || line == "}" || line == "};" ||
			strings.HasPrefix(line, "digraph ") ||
			strings.HasPrefix(line, "graph [") ||
			strings.HasPrefix(line, "node [") ||
			strings.HasPrefix(line, "edge [") {
			continue
		}

		// Skip edge definitions (contain "->")
		if strings.Contains(line, "->") {
			currentNode = ""
			continue
		}

		// Check for node definition start: "NodeName [" or "NodeName\t["
		// This could be like "A	[label=Start," or just "A ["
		if bracketIdx := strings.Index(line, "["); bracketIdx > 0 {
			name := strings.TrimSpace(line[:bracketIdx])
			name = strings.Trim(name, "\"")
			// Make sure it's not a continuation line (doesn't start with common attributes)
			if !strings.HasPrefix(name, "label") &&
				!strings.HasPrefix(name, "pos") &&
				!strings.HasPrefix(name, "width") &&
				!strings.HasPrefix(name, "height") &&
				!strings.HasPrefix(name, "rankdir") &&
				!strings.HasPrefix(name, "bb") &&
				len(name) > 0 {
				currentNode = name
			}
		}

		// Look for pos attribute on current or subsequent lines
		if strings.Contains(line, "pos=") && currentNode != "" {
			posIdx := strings.Index(line, "pos=")
			if posIdx >= 0 {
				rest := line[posIdx+4:] // Skip "pos="
				if len(rest) > 0 && rest[0] == '"' {
					rest = rest[1:] // Skip opening quote
					closeQuote := strings.Index(rest, "\"")
					if closeQuote > 0 {
						posValue := rest[:closeQuote]
						coords := strings.Split(posValue, ",")
						if len(coords) >= 2 {
							x, err1 := strconv.ParseFloat(strings.TrimSpace(coords[0]), 64)
							y, err2 := strconv.ParseFloat(strings.TrimSpace(coords[1]), 64)
							if err1 == nil && err2 == nil {
								positions[currentNode] = types.Point{X: x, Y: y}
							}
						}
					}
				}
			}
		}

		// Reset current node when we see the closing ];
		if strings.HasSuffix(line, "];") {
			currentNode = ""
		}
	}

	return positions
}

// extractGroupFromNodes extracts the position of a subgraph from its nodes.
func extractGroupFromNodes(
	sg *types.MermaidSubgraph,
	nodePositions map[string]types.Point,
	nodeSizes map[string]types.Point,
) *types.PositionedGroup {
	// Calculate bounding box from contained nodes
	minX, minY := math.MaxFloat64, math.MaxFloat64
	maxX, maxY := -math.MaxFloat64, -math.MaxFloat64

	// Include direct child nodes
	for _, nodeID := range sg.NodeIDs {
		pos, hasPos := nodePositions[nodeID]
		size := nodeSizes[nodeID]
		if !hasPos {
			continue
		}

		x := pos.X - size.X/2
		y := pos.Y - size.Y/2

		minX = math.Min(minX, x)
		minY = math.Min(minY, y)
		maxX = math.Max(maxX, x+size.X)
		maxY = math.Max(maxY, y+size.Y)
	}

	// Include nested subgroups
	children := make([]*types.PositionedGroup, 0)
	for _, child := range sg.Children {
		childGroup := extractGroupFromNodes(child, nodePositions, nodeSizes)
		if childGroup != nil {
			children = append(children, childGroup)
			minX = math.Min(minX, childGroup.X)
			minY = math.Min(minY, childGroup.Y)
			maxX = math.Max(maxX, childGroup.X+childGroup.Width)
			maxY = math.Max(maxY, childGroup.Y+childGroup.Height)
		}
	}

	// If no nodes, return nil
	if minX == math.MaxFloat64 {
		return nil
	}

	// Add padding for the group
	groupPadding := 20.0
	headerHeight := types.FontSizes.GroupHeader + 16

	return &types.PositionedGroup{
		ID:       sg.ID,
		Label:    sg.Label,
		X:        minX - groupPadding,
		Y:        minY - groupPadding - headerHeight,
		Width:    (maxX - minX) + groupPadding*2,
		Height:   (maxY - minY) + groupPadding*2 + headerHeight,
		Children: children,
	}
}

// shiftGroup shifts a group and its children by the given offset.
func shiftGroup(group *types.PositionedGroup, dx, dy float64) {
	group.X += dx
	group.Y += dy
	for _, child := range group.Children {
		shiftGroup(child, dx, dy)
	}
}

// resolveNodeStyle resolves the final inline style for a node.
func resolveNodeStyle(graph *types.MermaidGraph, nodeID string) map[string]string {
	className := graph.ClassAssignments[nodeID]
	classProps := graph.ClassDefs[className]
	inlineProps := graph.NodeStyles[nodeID]

	if classProps == nil && inlineProps == nil {
		return nil
	}

	result := make(map[string]string)
	for k, v := range classProps {
		result[k] = v
	}
	for k, v := range inlineProps {
		result[k] = v
	}

	return result
}

// ============================================================================
// Adapter functions — shared utilities for layout post-processing
// ============================================================================

// CenterToTopLeft converts center-based coordinates to top-left origin.
func CenterToTopLeft(cx, cy, width, height float64) types.Point {
	return types.Point{X: cx - width/2, Y: cy - height/2}
}

// ClipToDiamondBoundary projects a point from the rectangular boundary onto the diamond.
func ClipToDiamondBoundary(point types.Point, cx, cy, hw, hh float64) types.Point {
	dx := point.X - cx
	dy := point.Y - cy

	if math.Abs(dx) < 0.5 && math.Abs(dy) < 0.5 {
		return point
	}

	scale := 1 / (math.Abs(dx)/hw + math.Abs(dy)/hh)
	return types.Point{X: cx + scale*dx, Y: cy + scale*dy}
}

// ClipToCircleBoundary projects a point from the rectangular boundary onto the circle.
func ClipToCircleBoundary(point types.Point, cx, cy, r float64) types.Point {
	dx := point.X - cx
	dy := point.Y - cy
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist < 0.5 {
		return point
	}

	scale := r / dist
	return types.Point{X: cx + scale*dx, Y: cy + scale*dy}
}

// SnapToOrthogonal post-processes edge points into strictly orthogonal segments.
func SnapToOrthogonal(points []types.Point, verticalFirst bool) []types.Point {
	if len(points) < 2 {
		return points
	}

	result := []types.Point{points[0]}

	for i := 1; i < len(points); i++ {
		prev := result[len(result)-1]
		curr := points[i]

		dx := math.Abs(curr.X - prev.X)
		dy := math.Abs(curr.Y - prev.Y)

		// If already axis-aligned, keep as-is
		if dx < 1 || dy < 1 {
			result = append(result, curr)
			continue
		}

		// Insert an L-bend
		if verticalFirst {
			result = append(result, types.Point{X: prev.X, Y: curr.Y})
		} else {
			result = append(result, types.Point{X: curr.X, Y: prev.Y})
		}
		result = append(result, curr)
	}

	return removeCollinear(result)
}

// removeCollinear removes middle points from collinear sequences.
func removeCollinear(pts []types.Point) []types.Point {
	if len(pts) < 3 {
		return pts
	}

	out := []types.Point{pts[0]}
	for i := 1; i < len(pts)-1; i++ {
		a := out[len(out)-1]
		b := pts[i]
		c := pts[i+1]

		sameX := math.Abs(a.X-b.X) < 1 && math.Abs(b.X-c.X) < 1
		sameY := math.Abs(a.Y-b.Y) < 1 && math.Abs(b.Y-c.Y) < 1

		if sameX || sameY {
			continue
		}
		out = append(out, b)
	}
	out = append(out, pts[len(pts)-1])

	return out
}

// RenderDOT renders the graph to DOT format for debugging.
func RenderDOT(graph *types.MermaidGraph, opts *LayoutOptions) (string, error) {
	if opts == nil {
		defaultOpts := DefaultLayoutOptions()
		opts = &defaultOpts
	}

	ctx := context.Background()
	gv, err := graphviz.New(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to create graphviz: %w", err)
	}
	defer gv.Close()

	g, err := gv.Graph()
	if err != nil {
		return "", fmt.Errorf("failed to create graph: %w", err)
	}
	defer g.Close()

	g.SetRankDir(directionToGraphviz(graph.Direction))

	nodeMap := make(map[string]*cgraph.Node)

	// Add nodes
	for id, node := range graph.Nodes {
		gNode, err := g.CreateNodeByName(id)
		if err != nil {
			continue
		}
		gNode.SetLabel(node.Label)
		nodeMap[id] = gNode
	}

	// Add edges
	for _, edge := range graph.Edges {
		srcNode := nodeMap[edge.Source]
		tgtNode := nodeMap[edge.Target]
		if srcNode != nil && tgtNode != nil {
			gEdge, _ := g.CreateEdgeByName("", srcNode, tgtNode)
			if edge.Label != "" && gEdge != nil {
				gEdge.SetLabel(edge.Label)
			}
		}
	}

	var buf bytes.Buffer
	if err := gv.Render(ctx, g, graphviz.XDOT, &buf); err != nil {
		return "", fmt.Errorf("render failed: %w", err)
	}

	return buf.String(), nil
}

// ============================================================================
// Class Diagram Layout
// ============================================================================

// PositionedClassDiagram represents a class diagram with computed positions.
type PositionedClassDiagram struct {
	Width         float64
	Height        float64
	Classes       []*PositionedClassNode
	Relationships []*PositionedClassRelationship
}

// PositionedClassNode represents a class with computed position.
type PositionedClassNode struct {
	ID           string
	Label        string
	Annotation   string
	Attributes   []*types.ClassMember
	Methods      []*types.ClassMember
	X            float64
	Y            float64
	Width        float64
	Height       float64
	HeaderHeight float64
	AttrHeight   float64
	MethodHeight float64
}

// PositionedClassRelationship represents a relationship with computed path.
type PositionedClassRelationship struct {
	From            string
	To              string
	Type            types.ClassRelationType
	MarkerAt        types.MarkerPosition
	Label           string
	FromCardinality string
	ToCardinality   string
	Points          []types.Point
	LabelPosition   *types.Point
}

// LayoutClassDiagram lays out a class diagram using Graphviz.
func LayoutClassDiagram(diagram *types.ClassDiagram, opts *LayoutOptions) (*PositionedClassDiagram, error) {
	if opts == nil {
		defaultOpts := DefaultLayoutOptions()
		opts = &defaultOpts
	}

	padding := opts.Padding
	memberHeight := 20.0
	headerHeight := 30.0
	classWidth := 200.0

	result := &PositionedClassDiagram{
		Classes:       make([]*PositionedClassNode, 0),
		Relationships: make([]*PositionedClassRelationship, 0),
	}

	if len(diagram.Classes) == 0 {
		result.Width = padding * 2
		result.Height = padding * 2
		return result, nil
	}

	// Calculate sizes for each class
	classSizes := make(map[string]types.Point)
	for _, class := range diagram.Classes {
		attrHeight := float64(len(class.Attributes)) * memberHeight
		if attrHeight < memberHeight {
			attrHeight = memberHeight
		}
		methodHeight := float64(len(class.Methods)) * memberHeight
		if methodHeight < memberHeight {
			methodHeight = memberHeight
		}
		totalHeight := headerHeight + attrHeight + methodHeight
		classSizes[class.ID] = types.Point{X: classWidth, Y: totalHeight}
	}

	ctx := context.Background()
	gv, err := graphviz.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create graphviz: %w", err)
	}
	defer gv.Close()

	g, err := gv.Graph()
	if err != nil {
		return nil, fmt.Errorf("failed to create graph: %w", err)
	}
	defer g.Close()

	g.SetRankDir(cgraph.TBRank)
	g.SetNodeSeparator(opts.NodeSpacing / 72.0)
	g.SetRankSeparator(opts.LayerSpacing / 72.0)

	// Add class nodes
	nodeMap := make(map[string]*cgraph.Node)
	for _, class := range diagram.Classes {
		size := classSizes[class.ID]
		gNode, err := g.CreateNodeByName(class.ID)
		if err != nil {
			continue
		}
		gNode.SetLabel(class.Label)
		gNode.SetWidth(size.X / 72.0)
		gNode.SetHeight(size.Y / 72.0)
		gNode.SetShape(cgraph.BoxShape)
		gNode.SetFixedSize(true)
		nodeMap[class.ID] = gNode
	}

	// Add relationship edges
	for _, rel := range diagram.Relationships {
		srcNode := nodeMap[rel.From]
		tgtNode := nodeMap[rel.To]
		if srcNode != nil && tgtNode != nil {
			g.CreateEdgeByName("", srcNode, tgtNode)
		}
	}

	// Run layout
	gv.SetLayout(graphviz.DOT)

	var buf bytes.Buffer
	if err := gv.Render(ctx, g, graphviz.XDOT, &buf); err != nil {
		return nil, fmt.Errorf("layout failed: %w", err)
	}

	// Extract positions
	nodePositions := parseNodePositions(buf.String())

	// Find bounds for Y-flip
	gvMaxY := -math.MaxFloat64
	for _, pos := range nodePositions {
		gvMaxY = math.Max(gvMaxY, pos.Y)
	}
	if gvMaxY == -math.MaxFloat64 {
		gvMaxY = 100
	}

	// Build positioned classes
	minX, maxX := math.MaxFloat64, -math.MaxFloat64
	minY, maxY := math.MaxFloat64, -math.MaxFloat64

	for _, class := range diagram.Classes {
		pos, hasPos := nodePositions[class.ID]
		size := classSizes[class.ID]

		if !hasPos {
			pos = types.Point{X: 100, Y: 100}
		}

		// Flip Y and convert to top-left
		flippedY := gvMaxY - pos.Y
		x := pos.X - size.X/2
		y := flippedY - size.Y/2

		attrHeight := float64(len(class.Attributes)) * memberHeight
		if attrHeight < memberHeight {
			attrHeight = memberHeight
		}
		methodHeight := float64(len(class.Methods)) * memberHeight
		if methodHeight < memberHeight {
			methodHeight = memberHeight
		}

		minX = math.Min(minX, x)
		minY = math.Min(minY, y)
		maxX = math.Max(maxX, x+size.X)
		maxY = math.Max(maxY, y+size.Y)

		result.Classes = append(result.Classes, &PositionedClassNode{
			ID:           class.ID,
			Label:        class.Label,
			Annotation:   class.Annotation,
			Attributes:   class.Attributes,
			Methods:      class.Methods,
			X:            x,
			Y:            y,
			Width:        size.X,
			Height:       size.Y,
			HeaderHeight: headerHeight,
			AttrHeight:   attrHeight,
			MethodHeight: methodHeight,
		})
	}

	// Handle empty diagram
	if minX == math.MaxFloat64 {
		minX, minY = 0, 0
		maxX, maxY = 200, 100
	}

	// Shift to padding
	shiftX := padding - minX
	shiftY := padding - minY

	for _, class := range result.Classes {
		class.X += shiftX
		class.Y += shiftY
	}

	// Build class position map for relationship path calculation
	classPositions := make(map[string]*PositionedClassNode)
	for _, class := range result.Classes {
		classPositions[class.ID] = class
	}

	// Build positioned relationships
	for _, rel := range diagram.Relationships {
		fromClass := classPositions[rel.From]
		toClass := classPositions[rel.To]
		if fromClass == nil || toClass == nil {
			continue
		}

		// Calculate center points
		fromCenterX := fromClass.X + fromClass.Width/2
		fromCenterY := fromClass.Y + fromClass.Height/2
		toCenterX := toClass.X + toClass.Width/2
		toCenterY := toClass.Y + toClass.Height/2

		// Clip to class boundaries
		fromPoint := clipToRectBoundary(
			fromCenterX, fromCenterY,
			toCenterX, toCenterY,
			fromClass.X, fromClass.Y, fromClass.Width, fromClass.Height,
		)
		toPoint := clipToRectBoundary(
			toCenterX, toCenterY,
			fromCenterX, fromCenterY,
			toClass.X, toClass.Y, toClass.Width, toClass.Height,
		)

		points := []types.Point{fromPoint, toPoint}

		// Calculate label position (midpoint)
		var labelPos *types.Point
		if rel.Label != "" {
			midX := (fromPoint.X + toPoint.X) / 2
			midY := (fromPoint.Y + toPoint.Y) / 2
			labelPos = &types.Point{X: midX, Y: midY}
		}

		result.Relationships = append(result.Relationships, &PositionedClassRelationship{
			From:            rel.From,
			To:              rel.To,
			Type:            rel.Type,
			MarkerAt:        rel.MarkerAt,
			Label:           rel.Label,
			FromCardinality: rel.FromCardinality,
			ToCardinality:   rel.ToCardinality,
			Points:          points,
			LabelPosition:   labelPos,
		})
	}

	result.Width = (maxX - minX) + padding*2
	result.Height = (maxY - minY) + padding*2

	return result, nil
}

// clipToRectBoundary clips a line from (fromX,fromY) to (toX,toY) to the boundary of a rectangle.
// Returns the intersection point on the rectangle boundary.
func clipToRectBoundary(fromX, fromY, toX, toY, rectX, rectY, rectW, rectH float64) types.Point {
	// Direction vector
	dx := toX - fromX
	dy := toY - fromY

	// If same point, return center
	if dx == 0 && dy == 0 {
		return types.Point{X: fromX, Y: fromY}
	}

	// Calculate intersection with each edge
	var tMin float64 = 1.0

	// Left edge (x = rectX)
	if dx != 0 {
		t := (rectX - fromX) / dx
		if t > 0 && t < tMin {
			y := fromY + t*dy
			if y >= rectY && y <= rectY+rectH {
				tMin = t
			}
		}
	}

	// Right edge (x = rectX + rectW)
	if dx != 0 {
		t := (rectX + rectW - fromX) / dx
		if t > 0 && t < tMin {
			y := fromY + t*dy
			if y >= rectY && y <= rectY+rectH {
				tMin = t
			}
		}
	}

	// Top edge (y = rectY)
	if dy != 0 {
		t := (rectY - fromY) / dy
		if t > 0 && t < tMin {
			x := fromX + t*dx
			if x >= rectX && x <= rectX+rectW {
				tMin = t
			}
		}
	}

	// Bottom edge (y = rectY + rectH)
	if dy != 0 {
		t := (rectY + rectH - fromY) / dy
		if t > 0 && t < tMin {
			x := fromX + t*dx
			if x >= rectX && x <= rectX+rectW {
				tMin = t
			}
		}
	}

	return types.Point{
		X: fromX + tMin*dx,
		Y: fromY + tMin*dy,
	}
}

// ============================================================================
// ER Diagram Layout
// ============================================================================

// PositionedErDiagram represents an ER diagram with computed positions.
type PositionedErDiagram struct {
	Width         float64
	Height        float64
	Entities      []*PositionedErEntity
	Relationships []*PositionedErRelationship
}

// PositionedErEntity represents an entity with computed position.
type PositionedErEntity struct {
	ID           string
	Label        string
	Attributes   []*types.ErAttribute
	X            float64
	Y            float64
	Width        float64
	Height       float64
	HeaderHeight float64
	RowHeight    float64
}

// PositionedErRelationship represents a relationship with computed path.
type PositionedErRelationship struct {
	Entity1       string
	Entity2       string
	Cardinality1  types.ErCardinality
	Cardinality2  types.ErCardinality
	Label         string
	Identifying   bool
	Points        []types.Point
	LabelPosition *types.Point
}

// LayoutErDiagram lays out an ER diagram using Graphviz.
func LayoutErDiagram(diagram *types.ErDiagram, opts *LayoutOptions) (*PositionedErDiagram, error) {
	if opts == nil {
		defaultOpts := DefaultLayoutOptions()
		opts = &defaultOpts
	}

	padding := opts.Padding
	rowHeight := 24.0
	headerHeight := 30.0
	entityWidth := 200.0

	result := &PositionedErDiagram{
		Entities:      make([]*PositionedErEntity, 0),
		Relationships: make([]*PositionedErRelationship, 0),
	}

	if len(diagram.Entities) == 0 {
		result.Width = padding * 2
		result.Height = padding * 2
		return result, nil
	}

	// Calculate sizes for each entity
	entitySizes := make(map[string]types.Point)
	for _, entity := range diagram.Entities {
		attrCount := len(entity.Attributes)
		if attrCount < 1 {
			attrCount = 1
		}
		totalHeight := headerHeight + float64(attrCount)*rowHeight
		entitySizes[entity.ID] = types.Point{X: entityWidth, Y: totalHeight}
	}

	ctx := context.Background()
	gv, err := graphviz.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create graphviz: %w", err)
	}
	defer gv.Close()

	g, err := gv.Graph()
	if err != nil {
		return nil, fmt.Errorf("failed to create graph: %w", err)
	}
	defer g.Close()

	g.SetRankDir(cgraph.LRRank) // ER diagrams typically flow left-to-right
	g.SetNodeSeparator(opts.NodeSpacing / 72.0)
	g.SetRankSeparator(opts.LayerSpacing / 72.0)

	// Add entity nodes
	nodeMap := make(map[string]*cgraph.Node)
	for _, entity := range diagram.Entities {
		size := entitySizes[entity.ID]
		gNode, err := g.CreateNodeByName(entity.ID)
		if err != nil {
			continue
		}
		gNode.SetLabel(entity.Label)
		gNode.SetWidth(size.X / 72.0)
		gNode.SetHeight(size.Y / 72.0)
		gNode.SetShape(cgraph.BoxShape)
		gNode.SetFixedSize(true)
		nodeMap[entity.ID] = gNode
	}

	// Add relationship edges
	for _, rel := range diagram.Relationships {
		srcNode := nodeMap[rel.Entity1]
		tgtNode := nodeMap[rel.Entity2]
		if srcNode != nil && tgtNode != nil {
			g.CreateEdgeByName("", srcNode, tgtNode)
		}
	}

	// Run layout
	gv.SetLayout(graphviz.DOT)

	var buf bytes.Buffer
	if err := gv.Render(ctx, g, graphviz.XDOT, &buf); err != nil {
		return nil, fmt.Errorf("layout failed: %w", err)
	}

	// Extract positions
	nodePositions := parseNodePositions(buf.String())

	// Find bounds for Y-flip
	gvMaxY := -math.MaxFloat64
	for _, pos := range nodePositions {
		gvMaxY = math.Max(gvMaxY, pos.Y)
	}
	if gvMaxY == -math.MaxFloat64 {
		gvMaxY = 100
	}

	// Build positioned entities
	minX, maxX := math.MaxFloat64, -math.MaxFloat64
	minY, maxY := math.MaxFloat64, -math.MaxFloat64

	for _, entity := range diagram.Entities {
		pos, hasPos := nodePositions[entity.ID]
		size := entitySizes[entity.ID]

		if !hasPos {
			pos = types.Point{X: 100, Y: 100}
		}

		// Flip Y and convert to top-left
		flippedY := gvMaxY - pos.Y
		x := pos.X - size.X/2
		y := flippedY - size.Y/2

		minX = math.Min(minX, x)
		minY = math.Min(minY, y)
		maxX = math.Max(maxX, x+size.X)
		maxY = math.Max(maxY, y+size.Y)

		result.Entities = append(result.Entities, &PositionedErEntity{
			ID:           entity.ID,
			Label:        entity.Label,
			Attributes:   entity.Attributes,
			X:            x,
			Y:            y,
			Width:        size.X,
			Height:       size.Y,
			HeaderHeight: headerHeight,
			RowHeight:    rowHeight,
		})
	}

	// Handle empty diagram
	if minX == math.MaxFloat64 {
		minX, minY = 0, 0
		maxX, maxY = 200, 100
	}

	// Shift to padding
	shiftX := padding - minX
	shiftY := padding - minY

	for _, entity := range result.Entities {
		entity.X += shiftX
		entity.Y += shiftY
	}

	// Build entity position map for relationship path calculation
	entityPositions := make(map[string]*PositionedErEntity)
	for _, entity := range result.Entities {
		entityPositions[entity.ID] = entity
	}

	// Build positioned relationships
	for _, rel := range diagram.Relationships {
		entity1 := entityPositions[rel.Entity1]
		entity2 := entityPositions[rel.Entity2]
		if entity1 == nil || entity2 == nil {
			continue
		}

		// Calculate center points
		from1CenterX := entity1.X + entity1.Width/2
		from1CenterY := entity1.Y + entity1.Height/2
		to2CenterX := entity2.X + entity2.Width/2
		to2CenterY := entity2.Y + entity2.Height/2

		// Clip to entity boundaries
		fromPoint := clipToRectBoundary(
			from1CenterX, from1CenterY,
			to2CenterX, to2CenterY,
			entity1.X, entity1.Y, entity1.Width, entity1.Height,
		)
		toPoint := clipToRectBoundary(
			to2CenterX, to2CenterY,
			from1CenterX, from1CenterY,
			entity2.X, entity2.Y, entity2.Width, entity2.Height,
		)

		points := []types.Point{fromPoint, toPoint}

		// Calculate label position (midpoint)
		var labelPos *types.Point
		if rel.Label != "" {
			midX := (fromPoint.X + toPoint.X) / 2
			midY := (fromPoint.Y + toPoint.Y) / 2
			labelPos = &types.Point{X: midX, Y: midY}
		}

		result.Relationships = append(result.Relationships, &PositionedErRelationship{
			Entity1:       rel.Entity1,
			Entity2:       rel.Entity2,
			Cardinality1:  rel.Cardinality1,
			Cardinality2:  rel.Cardinality2,
			Label:         rel.Label,
			Identifying:   rel.Identifying,
			Points:        points,
			LabelPosition: labelPos,
		})
	}

	result.Width = (maxX - minX) + padding*2
	result.Height = (maxY - minY) + padding*2

	return result, nil
}
