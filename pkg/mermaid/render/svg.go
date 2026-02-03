// Package render provides SVG rendering for Mermaid diagrams.
package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// ============================================================================
// SVG renderer — converts a PositionedGraph into an SVG string.
//
// Pure string concatenation, no DOM manipulation.
// Renders back-to-front: groups → edges → arrow heads → edge labels → nodes → node labels.
//
// All colors are referenced via CSS custom properties (var(--_xxx)) defined
// in the <style> block. The caller provides bg/fg (+ optional enrichment
// colors) via DiagramColors, which are set as inline CSS variables on the
// <svg> tag. See theme.go for the full variable system.
//
// Style spec:
// - All corners rx=0 ry=0 (sharp)
// - Stroke widths: outer box 1px, inner box 0.75px, connectors 0.75px
// - Arrow heads: filled triangles, 8px wide × 4.8px tall
// - Dashed edges: stroke-dasharray="4 4"
// - Font: Inter with weight per element type
// ============================================================================

// RenderSVG renders a positioned graph as an SVG string.
func RenderSVG(
	graph *types.PositionedGraph,
	colors types.DiagramColors,
	font string,
	transparent bool,
) string {
	if font == "" {
		font = "Inter"
	}

	var parts []string

	// SVG root with CSS variables + style block + defs
	parts = append(parts, types.SVGOpenTag(graph.Width, graph.Height, colors, transparent))
	parts = append(parts, types.BuildStyleBlock(font, false))
	parts = append(parts, "<defs>")
	parts = append(parts, arrowMarkerDefs())
	parts = append(parts, "</defs>")

	// 1. Group backgrounds (subgraph rectangles with header bands)
	for _, group := range graph.Groups {
		parts = append(parts, renderGroup(group, font))
	}

	// 2. Edges (polylines — rendered behind nodes)
	for _, edge := range graph.Edges {
		parts = append(parts, renderEdge(edge))
	}

	// 3. Edge labels (positioned at midpoint of edge)
	for _, edge := range graph.Edges {
		if edge.Label != "" {
			parts = append(parts, renderEdgeLabel(edge, font))
		}
	}

	// 4. Node shapes
	for _, node := range graph.Nodes {
		parts = append(parts, renderNodeShape(node))
	}

	// 5. Node labels
	for _, node := range graph.Nodes {
		parts = append(parts, renderNodeLabel(node, font))
	}

	parts = append(parts, "</svg>")

	return strings.Join(parts, "\n")
}

// ============================================================================
// Arrow marker definitions
// ============================================================================

// arrowMarkerDefs creates reusable arrow head markers.
func arrowMarkerDefs() string {
	w := types.ArrowHeadDimensions.Width
	h := types.ArrowHeadDimensions.Height

	return fmt.Sprintf(
		// Forward arrow (marker-end)
		`  <marker id="arrowhead" markerWidth="%.1f" markerHeight="%.1f" refX="%.1f" refY="%.1f" orient="auto">`+
			"\n"+`    <polygon points="0 0, %.1f %.1f, 0 %.1f" fill="var(--_arrow)" />`+
			"\n"+`  </marker>`+
			// Reverse arrow (marker-start)
			"\n"+`  <marker id="arrowhead-start" markerWidth="%.1f" markerHeight="%.1f" refX="0" refY="%.1f" orient="auto-start-reverse">`+
			"\n"+`    <polygon points="%.1f 0, 0 %.1f, %.1f %.1f" fill="var(--_arrow)" />`+
			"\n"+`  </marker>`,
		w, h, w, h/2,
		w, h/2, h,
		w, h, h/2,
		w, h/2, w, h,
	)
}

// ============================================================================
// Group rendering (subgraph backgrounds)
// ============================================================================

func renderGroup(group *types.PositionedGroup, font string) string {
	headerHeight := types.FontSizes.GroupHeader + 16
	var parts []string

	// Outer rectangle
	parts = append(parts, fmt.Sprintf(
		`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="0" ry="0" fill="var(--_group-fill)" stroke="var(--_node-stroke)" stroke-width="%.2f" />`,
		group.X, group.Y, group.Width, group.Height, types.StrokeWidths.OuterBox,
	))

	// Header band
	parts = append(parts, fmt.Sprintf(
		`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="0" ry="0" fill="var(--_group-hdr)" stroke="var(--_node-stroke)" stroke-width="%.2f" />`,
		group.X, group.Y, group.Width, headerHeight, types.StrokeWidths.OuterBox,
	))

	// Header label
	parts = append(parts, fmt.Sprintf(
		`<text x="%.1f" y="%.1f" dy="%s" font-size="%.0f" font-weight="%d" fill="var(--_text-sec)">%s</text>`,
		group.X+12, group.Y+headerHeight/2, types.TextBaselineShift,
		types.FontSizes.GroupHeader, types.FontWeights.GroupHeader, types.EscapeXML(group.Label),
	))

	// Render nested groups recursively
	for _, child := range group.Children {
		parts = append(parts, renderGroup(child, font))
	}

	return strings.Join(parts, "\n")
}

// ============================================================================
// Edge rendering
// ============================================================================

func renderEdge(edge *types.PositionedEdge) string {
	if len(edge.Points) < 2 {
		return ""
	}

	pathData := pointsToPolylinePath(edge.Points)
	dashArray := ""
	if edge.Style == types.EdgeStyleDotted {
		dashArray = ` stroke-dasharray="4 4"`
	}

	strokeWidth := types.StrokeWidths.Connector
	if edge.Style == types.EdgeStyleThick {
		strokeWidth *= 2
	}

	// Build marker attributes
	markers := ""
	if edge.HasArrowEnd {
		markers += ` marker-end="url(#arrowhead)"`
	}
	if edge.HasArrowStart {
		markers += ` marker-start="url(#arrowhead-start)"`
	}

	return fmt.Sprintf(
		`<polyline points="%s" fill="none" stroke="var(--_line)" stroke-width="%.2f"%s%s />`,
		pathData, strokeWidth, dashArray, markers,
	)
}

// pointsToPolylinePath converts points to SVG polyline points attribute.
func pointsToPolylinePath(points []types.Point) string {
	parts := make([]string, len(points))
	for i, p := range points {
		parts[i] = fmt.Sprintf("%.1f,%.1f", p.X, p.Y)
	}
	return strings.Join(parts, " ")
}

func renderEdgeLabel(edge *types.PositionedEdge, font string) string {
	// Use computed label position when available, otherwise use midpoint
	mid := edge.LabelPosition
	if mid == nil {
		midPoint := edgeMidpoint(edge.Points)
		mid = &midPoint
	}

	label := edge.Label
	textWidth := types.EstimateTextWidth(label, types.FontSizes.EdgeLabel, types.FontWeights.EdgeLabel)
	padding := 8.0

	// Background pill behind text for readability
	bgWidth := textWidth + padding*2
	bgHeight := types.FontSizes.EdgeLabel + padding*2

	return fmt.Sprintf(
		`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" ry="4" fill="var(--bg)" stroke="var(--_inner-stroke)" stroke-width="0.5" />`+
			"\n"+`<text x="%.1f" y="%.1f" text-anchor="middle" dy="%s" font-size="%.0f" font-weight="%d" fill="var(--_text-muted)">%s</text>`,
		mid.X-bgWidth/2, mid.Y-bgHeight/2, bgWidth, bgHeight,
		mid.X, mid.Y, types.TextBaselineShift, types.FontSizes.EdgeLabel, types.FontWeights.EdgeLabel, types.EscapeXML(label),
	)
}

// edgeMidpoint calculates the midpoint of a polyline.
func edgeMidpoint(points []types.Point) types.Point {
	if len(points) == 0 {
		return types.Point{X: 0, Y: 0}
	}
	if len(points) == 1 {
		return points[0]
	}

	// Calculate total length
	totalLength := 0.0
	for i := 1; i < len(points); i++ {
		totalLength += dist(points[i-1], points[i])
	}

	// Walk to the halfway point
	remaining := totalLength / 2
	for i := 1; i < len(points); i++ {
		segLen := dist(points[i-1], points[i])
		if remaining <= segLen {
			t := remaining / segLen
			return types.Point{
				X: points[i-1].X + t*(points[i].X-points[i-1].X),
				Y: points[i-1].Y + t*(points[i].Y-points[i-1].Y),
			}
		}
		remaining -= segLen
	}

	return points[len(points)-1]
}

func dist(a, b types.Point) float64 {
	dx := b.X - a.X
	dy := b.Y - a.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// ============================================================================
// Node rendering
// ============================================================================

func renderNodeShape(node *types.PositionedNode) string {
	x, y, w, h := node.X, node.Y, node.Width, node.Height
	shape := node.Shape

	// Resolve fill and stroke from inline styles or use CSS variables
	fill := "var(--_node-fill)"
	stroke := "var(--_node-stroke)"
	sw := fmt.Sprintf("%.2f", types.StrokeWidths.InnerBox)

	if node.InlineStyle != nil {
		if v, ok := node.InlineStyle["fill"]; ok {
			fill = types.EscapeXMLAttribute(v)
		}
		if v, ok := node.InlineStyle["stroke"]; ok {
			stroke = types.EscapeXMLAttribute(v)
		}
		if v, ok := node.InlineStyle["stroke-width"]; ok {
			sw = types.EscapeXMLAttribute(v)
		}
	}

	switch shape {
	case types.ShapeDiamond:
		return renderDiamond(x, y, w, h, fill, stroke, sw)
	case types.ShapeRounded:
		return renderRoundedRect(x, y, w, h, fill, stroke, sw)
	case types.ShapeStadium:
		return renderStadium(x, y, w, h, fill, stroke, sw)
	case types.ShapeCircle:
		return renderCircle(x, y, w, h, fill, stroke, sw)
	case types.ShapeSubroutine:
		return renderSubroutine(x, y, w, h, fill, stroke, sw)
	case types.ShapeDoubleCircle:
		return renderDoubleCircle(x, y, w, h, fill, stroke, sw)
	case types.ShapeHexagon:
		return renderHexagon(x, y, w, h, fill, stroke, sw)
	case types.ShapeCylinder:
		return renderCylinder(x, y, w, h, fill, stroke, sw)
	case types.ShapeAsymmetric:
		return renderAsymmetric(x, y, w, h, fill, stroke, sw)
	case types.ShapeTrapezoid:
		return renderTrapezoid(x, y, w, h, fill, stroke, sw)
	case types.ShapeTrapezoidAlt:
		return renderTrapezoidAlt(x, y, w, h, fill, stroke, sw)
	case types.ShapeStateStart:
		return renderStateStart(x, y, w, h)
	case types.ShapeStateEnd:
		return renderStateEnd(x, y, w, h)
	case types.ShapeRectangle:
		fallthrough
	default:
		return renderRect(x, y, w, h, fill, stroke, sw)
	}
}

// --- Basic shapes ---

func renderRect(x, y, w, h float64, fill, stroke, sw string) string {
	return fmt.Sprintf(
		`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="0" ry="0" fill="%s" stroke="%s" stroke-width="%s" />`,
		x, y, w, h, fill, stroke, sw,
	)
}

func renderRoundedRect(x, y, w, h float64, fill, stroke, sw string) string {
	return fmt.Sprintf(
		`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="6" ry="6" fill="%s" stroke="%s" stroke-width="%s" />`,
		x, y, w, h, fill, stroke, sw,
	)
}

func renderStadium(x, y, w, h float64, fill, stroke, sw string) string {
	r := h / 2
	return fmt.Sprintf(
		`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f" ry="%.1f" fill="%s" stroke="%s" stroke-width="%s" />`,
		x, y, w, h, r, r, fill, stroke, sw,
	)
}

func renderCircle(x, y, w, h float64, fill, stroke, sw string) string {
	cx := x + w/2
	cy := y + h/2
	r := math.Min(w, h) / 2
	return fmt.Sprintf(
		`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" stroke="%s" stroke-width="%s" />`,
		cx, cy, r, fill, stroke, sw,
	)
}

func renderDiamond(x, y, w, h float64, fill, stroke, sw string) string {
	cx := x + w/2
	cy := y + h/2
	hw := w / 2
	hh := h / 2
	points := fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f",
		cx, cy-hh, // top
		cx+hw, cy, // right
		cx, cy+hh, // bottom
		cx-hw, cy, // left
	)
	return fmt.Sprintf(
		`<polygon points="%s" fill="%s" stroke="%s" stroke-width="%s" />`,
		points, fill, stroke, sw,
	)
}

// --- Batch 1 shapes ---

func renderSubroutine(x, y, w, h float64, fill, stroke, sw string) string {
	inset := 8.0
	return fmt.Sprintf(
		`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="0" ry="0" fill="%s" stroke="%s" stroke-width="%s" />`+
			"\n"+`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="%s" />`+
			"\n"+`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="%s" />`,
		x, y, w, h, fill, stroke, sw,
		x+inset, y, x+inset, y+h, stroke, sw,
		x+w-inset, y, x+w-inset, y+h, stroke, sw,
	)
}

func renderDoubleCircle(x, y, w, h float64, fill, stroke, sw string) string {
	cx := x + w/2
	cy := y + h/2
	outerR := math.Min(w, h) / 2
	innerR := outerR - 5
	return fmt.Sprintf(
		`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" stroke="%s" stroke-width="%s" />`+
			"\n"+`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" stroke="%s" stroke-width="%s" />`,
		cx, cy, outerR, fill, stroke, sw,
		cx, cy, innerR, fill, stroke, sw,
	)
}

func renderHexagon(x, y, w, h float64, fill, stroke, sw string) string {
	inset := h / 4
	points := fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f",
		x+inset, y,
		x+w-inset, y,
		x+w, y+h/2,
		x+w-inset, y+h,
		x+inset, y+h,
		x, y+h/2,
	)
	return fmt.Sprintf(`<polygon points="%s" fill="%s" stroke="%s" stroke-width="%s" />`, points, fill, stroke, sw)
}

// --- Batch 2 shapes ---

func renderCylinder(x, y, w, h float64, fill, stroke, sw string) string {
	ry := 7.0
	cx := x + w/2
	bodyTop := y + ry
	bodyH := h - 2*ry

	return fmt.Sprintf(
		`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" stroke="none" />`+
			"\n"+`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="%s" />`+
			"\n"+`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="%s" />`+
			"\n"+`<ellipse cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f" fill="%s" stroke="%s" stroke-width="%s" />`+
			"\n"+`<ellipse cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f" fill="%s" stroke="%s" stroke-width="%s" />`,
		x, bodyTop, w, bodyH, fill,
		x, bodyTop, x, bodyTop+bodyH, stroke, sw,
		x+w, bodyTop, x+w, bodyTop+bodyH, stroke, sw,
		cx, y+h-ry, w/2, ry, fill, stroke, sw,
		cx, bodyTop, w/2, ry, fill, stroke, sw,
	)
}

func renderAsymmetric(x, y, w, h float64, fill, stroke, sw string) string {
	indent := 12.0
	points := fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f",
		x+indent, y,
		x+w, y,
		x+w, y+h,
		x+indent, y+h,
		x, y+h/2,
	)
	return fmt.Sprintf(`<polygon points="%s" fill="%s" stroke="%s" stroke-width="%s" />`, points, fill, stroke, sw)
}

func renderTrapezoid(x, y, w, h float64, fill, stroke, sw string) string {
	inset := w * 0.15
	points := fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f",
		x+inset, y,
		x+w-inset, y,
		x+w, y+h,
		x, y+h,
	)
	return fmt.Sprintf(`<polygon points="%s" fill="%s" stroke="%s" stroke-width="%s" />`, points, fill, stroke, sw)
}

func renderTrapezoidAlt(x, y, w, h float64, fill, stroke, sw string) string {
	inset := w * 0.15
	points := fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f",
		x, y,
		x+w, y,
		x+w-inset, y+h,
		x+inset, y+h,
	)
	return fmt.Sprintf(`<polygon points="%s" fill="%s" stroke="%s" stroke-width="%s" />`, points, fill, stroke, sw)
}

// --- Batch 3: State diagram pseudostates ---

func renderStateStart(x, y, w, h float64) string {
	cx := x + w/2
	cy := y + h/2
	r := math.Min(w, h)/2 - 2
	return fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="var(--_text)" stroke="none" />`, cx, cy, r)
}

func renderStateEnd(x, y, w, h float64) string {
	cx := x + w/2
	cy := y + h/2
	outerR := math.Min(w, h)/2 - 2
	innerR := outerR - 4
	return fmt.Sprintf(
		`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="none" stroke="var(--_text)" stroke-width="%.2f" />`+
			"\n"+`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="var(--_text)" stroke="none" />`,
		cx, cy, outerR, types.StrokeWidths.InnerBox*2,
		cx, cy, innerR,
	)
}

// ============================================================================
// Node label rendering
// ============================================================================

func renderNodeLabel(node *types.PositionedNode, font string) string {
	// State pseudostates have no label
	if node.Shape == types.ShapeStateStart || node.Shape == types.ShapeStateEnd {
		if node.Label == "" {
			return ""
		}
	}

	cx := node.X + node.Width/2
	cy := node.Y + node.Height/2

	// Resolve text color from inline styles or use CSS variable
	textColor := "var(--_text)"
	if node.InlineStyle != nil {
		if v, ok := node.InlineStyle["color"]; ok {
			textColor = types.EscapeXMLAttribute(v)
		}
	}

	return fmt.Sprintf(
		`<text x="%.1f" y="%.1f" text-anchor="middle" dy="%s" font-size="%.0f" font-weight="%d" fill="%s">%s</text>`,
		cx, cy, types.TextBaselineShift, types.FontSizes.NodeLabel, types.FontWeights.NodeLabel, textColor, types.EscapeXML(node.Label),
	)
}
