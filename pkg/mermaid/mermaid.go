// Package mermaid provides Mermaid diagram rendering to SVG and ASCII.
//
// Supported diagram types:
//   - Flowcharts (graph TD / flowchart LR)
//   - State diagrams (stateDiagram-v2)
//   - Sequence diagrams (sequenceDiagram)
//   - Class diagrams (classDiagram)
//   - ER diagrams (erDiagram)
//
// Theming uses CSS custom properties (--bg, --fg, + optional enrichment).
//
// Usage:
//
//	svg, err := mermaid.Render("graph TD\n  A --> B", nil)
//	svg, err := mermaid.Render("graph TD\n  A --> B", &mermaid.RenderOptions{
//	    Bg: "#1a1b26", Fg: "#a9b1d6",
//	})
package mermaid

import (
	"regexp"
	"strings"

	"github.com/yashikota/mermaigo/pkg/mermaid/ascii"
	"github.com/yashikota/mermaigo/pkg/mermaid/layout"
	"github.com/yashikota/mermaigo/pkg/mermaid/parser"
	"github.com/yashikota/mermaigo/pkg/mermaid/render"
)

// RenderOptions configures SVG rendering.
type RenderOptions struct {
	// Background color → CSS variable --bg. Default: '#FFFFFF'
	Bg string
	// Foreground / primary text color → CSS variable --fg. Default: '#27272A'
	Fg string

	// Optional enrichment colors (fall back to color-mix from bg/fg)

	// Edge/connector color → CSS variable --line
	Line string
	// Arrow heads, highlights → CSS variable --accent
	Accent string
	// Secondary text, edge labels → CSS variable --muted
	Muted string
	// Node/box fill tint → CSS variable --surface
	Surface string
	// Node/group stroke color → CSS variable --border
	Border string

	// Font family for all text. Default: 'Inter'
	Font string
	// Canvas padding in px. Default: 40
	Padding float64
	// Horizontal spacing between sibling nodes. Default: 24
	NodeSpacing float64
	// Vertical spacing between layers. Default: 40
	LayerSpacing float64
	// Render with transparent background. Default: false
	Transparent bool
}

// TextRenderOptions configures text rendering.
type TextRenderOptions struct {
	// UseAscii uses ASCII characters only (no Unicode box drawing)
	UseAscii bool
}

// DiagramType represents the type of Mermaid diagram.
type DiagramType string

const (
	DiagramTypeFlowchart DiagramType = "flowchart"
	DiagramTypeSequence  DiagramType = "sequence"
	DiagramTypeClass     DiagramType = "class"
	DiagramTypeER        DiagramType = "er"
)

var (
	sequenceRe = regexp.MustCompile(`(?i)^sequencediagram\s*$`)
	classRe    = regexp.MustCompile(`(?i)^classdiagram\s*$`)
	erRe       = regexp.MustCompile(`(?i)^erdiagram\s*$`)
)

// DetectDiagramType detects the diagram type from Mermaid source text.
func DetectDiagramType(text string) DiagramType {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) == 0 {
		return DiagramTypeFlowchart
	}

	// Also handle semicolon-separated
	firstLine := strings.Split(lines[0], ";")[0]
	firstLine = strings.TrimSpace(firstLine)

	if sequenceRe.MatchString(firstLine) {
		return DiagramTypeSequence
	}
	if classRe.MatchString(firstLine) {
		return DiagramTypeClass
	}
	if erRe.MatchString(firstLine) {
		return DiagramTypeER
	}

	return DiagramTypeFlowchart
}

// buildColors creates a DiagramColors from RenderOptions.
func buildColors(opts *RenderOptions) DiagramColors {
	defaults := DefaultColors()

	colors := DiagramColors{
		Bg: defaults.Bg,
		Fg: defaults.Fg,
	}

	if opts != nil {
		if opts.Bg != "" {
			colors.Bg = opts.Bg
		}
		if opts.Fg != "" {
			colors.Fg = opts.Fg
		}
		colors.Line = opts.Line
		colors.Accent = opts.Accent
		colors.Muted = opts.Muted
		colors.Surface = opts.Surface
		colors.Border = opts.Border
	}

	return colors
}

// getFont returns the font from options or default.
func getFont(opts *RenderOptions) string {
	if opts != nil && opts.Font != "" {
		return opts.Font
	}
	return "Inter"
}

// buildLayoutOptions converts RenderOptions to layout.LayoutOptions.
func buildLayoutOptions(opts *RenderOptions) *layout.LayoutOptions {
	layoutOpts := layout.DefaultLayoutOptions()

	if opts != nil {
		if opts.Padding > 0 {
			layoutOpts.Padding = opts.Padding
		}
		if opts.NodeSpacing > 0 {
			layoutOpts.NodeSpacing = opts.NodeSpacing
		}
		if opts.LayerSpacing > 0 {
			layoutOpts.LayerSpacing = opts.LayerSpacing
		}
	}

	return &layoutOpts
}

// Render renders Mermaid diagram text to an SVG string.
//
// Auto-detects diagram type from the header line.
//
// Colors are set via CSS custom properties on the <svg> tag:
//   - bg/fg: Required base colors (default: white/#27272A)
//   - line/accent/muted/surface/border: Optional enrichment colors
//     (fall back to color-mix() derivations from bg+fg)
func Render(text string, opts *RenderOptions) (string, error) {
	colors := buildColors(opts)
	font := getFont(opts)
	transparent := opts != nil && opts.Transparent
	diagramType := DetectDiagramType(text)

	// Preprocess: strip leading/trailing whitespace, filter comments
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		// Also split by semicolons
		for _, part := range strings.Split(line, ";") {
			part = strings.TrimSpace(part)
			if part != "" && !strings.HasPrefix(part, "%%") {
				lines = append(lines, part)
			}
		}
	}

	switch diagramType {
	case DiagramTypeSequence:
		return renderSequenceDiagram(lines, colors, font, transparent, opts)
	case DiagramTypeClass:
		return renderClassDiagram(lines, colors, font, transparent, opts)
	case DiagramTypeER:
		return renderErDiagram(lines, colors, font, transparent, opts)
	case DiagramTypeFlowchart:
		fallthrough
	default:
		return renderFlowchart(text, colors, font, transparent, opts)
	}
}

// RenderText renders Mermaid diagram text to an ASCII/Unicode string.
func RenderText(text string, opts *TextRenderOptions) (string, error) {
	diagramType := DetectDiagramType(text)

	switch diagramType {
	case DiagramTypeFlowchart:
		return renderFlowchartAscii(text, opts)
	case DiagramTypeSequence:
		return renderSequenceDiagramAscii(text, opts)
	case DiagramTypeClass:
		return renderClassDiagramAscii(text, opts)
	case DiagramTypeER:
		return renderErDiagramAscii(text, opts)
	default:
		// For now, only flowcharts, sequence, class, and ER diagrams support ASCII rendering
		return renderFlowchartAscii(text, opts)
	}
}

// ============================================================================
// Flowchart / State Diagram rendering
// ============================================================================

func renderFlowchart(text string, colors DiagramColors, font string, transparent bool, opts *RenderOptions) (string, error) {
	// 1. Parse
	graph, err := parser.ParseMermaid(text)
	if err != nil {
		return "", err
	}

	// 2. Layout
	layoutOpts := buildLayoutOptions(opts)
	positioned, err := layout.LayoutFlowchart(graph, layoutOpts)
	if err != nil {
		return "", err
	}

	// 3. Render
	svg := render.RenderSVG(positioned, colors, font, transparent)
	return svg, nil
}

func renderFlowchartAscii(text string, opts *TextRenderOptions) (string, error) {
	// 1. Parse
	graph, err := parser.ParseMermaid(text)
	if err != nil {
		return "", err
	}

	// 2. Convert to ascii.InputGraph
	inputGraph := convertToAsciiInput(graph)

	// 3. Render to ASCII
	asciiOpts := &ascii.AsciiRenderOptions{}
	if opts != nil {
		asciiOpts.UseAscii = opts.UseAscii
	}
	return ascii.RenderAscii(inputGraph, asciiOpts)
}

func renderSequenceDiagramAscii(text string, opts *TextRenderOptions) (string, error) {
	// 1. Preprocess: strip leading/trailing whitespace, filter comments
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		// Also split by semicolons
		for _, part := range strings.Split(line, ";") {
			part = strings.TrimSpace(part)
			if part != "" && !strings.HasPrefix(part, "%%") {
				lines = append(lines, part)
			}
		}
	}

	// 2. Parse
	diagram := parser.ParseSequenceDiagram(lines)

	// 3. Render to ASCII
	seqOpts := &ascii.SequenceRenderOptions{}
	if opts != nil {
		seqOpts.UseAscii = opts.UseAscii
	}
	return ascii.RenderSequenceAscii(diagram, seqOpts), nil
}

func renderClassDiagramAscii(text string, opts *TextRenderOptions) (string, error) {
	// 1. Preprocess: strip leading/trailing whitespace, filter comments
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		// Also split by semicolons
		for _, part := range strings.Split(line, ";") {
			part = strings.TrimSpace(part)
			if part != "" && !strings.HasPrefix(part, "%%") {
				lines = append(lines, part)
			}
		}
	}

	// 2. Parse
	diagram := parser.ParseClassDiagram(lines)

	// 3. Render to ASCII
	classOpts := &ascii.ClassRenderOptions{}
	if opts != nil {
		classOpts.UseAscii = opts.UseAscii
	}
	return ascii.RenderClassAscii(diagram, classOpts), nil
}

func renderErDiagramAscii(text string, opts *TextRenderOptions) (string, error) {
	// 1. Preprocess: strip leading/trailing whitespace, filter comments
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		// Also split by semicolons
		for _, part := range strings.Split(line, ";") {
			part = strings.TrimSpace(part)
			if part != "" && !strings.HasPrefix(part, "%%") {
				lines = append(lines, part)
			}
		}
	}

	// 2. Parse
	diagram := parser.ParseErDiagram(lines)

	// 3. Render to ASCII
	erOpts := &ascii.ErRenderOptions{}
	if opts != nil {
		erOpts.UseAscii = opts.UseAscii
	}
	return ascii.RenderErAscii(diagram, erOpts), nil
}

// convertToAsciiInput converts a MermaidGraph to ascii.InputGraph.
func convertToAsciiInput(graph *MermaidGraph) *ascii.InputGraph {
	result := &ascii.InputGraph{
		Direction: convertDirection(graph.Direction),
		Nodes:     make(map[string]*ascii.InputNode),
		Edges:     make([]*ascii.InputEdge, 0),
		Subgraphs: make([]*ascii.InputSubgraph, 0),
	}

	// Convert nodes
	for id, node := range graph.Nodes {
		result.Nodes[id] = &ascii.InputNode{
			ID:    id,
			Label: node.Label,
			Shape: convertNodeShape(node.Shape),
		}
	}

	// Convert edges
	for _, edge := range graph.Edges {
		result.Edges = append(result.Edges, &ascii.InputEdge{
			Source: edge.Source,
			Target: edge.Target,
			Label:  edge.Label,
			Style:  convertEdgeStyle(edge.Style),
		})
	}

	// Convert subgraphs
	for _, sg := range graph.Subgraphs {
		result.Subgraphs = append(result.Subgraphs, convertSubgraphToAscii(sg))
	}

	return result
}

func convertDirection(dir Direction) ascii.Direction {
	switch dir {
	case DirectionTD:
		return ascii.DirectionTD
	case DirectionTB:
		return ascii.DirectionTB
	case DirectionBT:
		return ascii.DirectionBT
	case DirectionLR:
		return ascii.DirectionLR
	case DirectionRL:
		return ascii.DirectionRL
	default:
		return ascii.DirectionTD
	}
}

func convertNodeShape(shape NodeShape) ascii.NodeShape {
	switch shape {
	case ShapeRectangle:
		return ascii.ShapeRectangle
	case ShapeRounded:
		return ascii.ShapeRounded
	case ShapeDiamond:
		return ascii.ShapeDiamond
	case ShapeStadium:
		return ascii.ShapeStadium
	case ShapeCircle:
		return ascii.ShapeCircle
	case ShapeHexagon:
		return ascii.ShapeHexagon
	case ShapeCylinder:
		return ascii.ShapeCylinder
	case ShapeSubroutine:
		return ascii.ShapeSubroutine
	case ShapeAsymmetric:
		return ascii.ShapeAsymmetric
	case ShapeParallelogram:
		return ascii.ShapeParallelogram
	case ShapeParallelogramAlt:
		return ascii.ShapeParallelogramAlt
	case ShapeTrapezoid:
		return ascii.ShapeTrapezoid
	case ShapeTrapezoidAlt:
		return ascii.ShapeTrapezoidAlt
	case ShapeDoubleCircle:
		return ascii.ShapeDoubleCircle
	default:
		return ascii.ShapeRectangle
	}
}

func convertEdgeStyle(style EdgeStyle) ascii.EdgeStyle {
	switch style {
	case EdgeStyleSolid:
		return ascii.EdgeStyleSolid
	case EdgeStyleDotted:
		return ascii.EdgeStyleDotted
	case EdgeStyleThick:
		return ascii.EdgeStyleThick
	default:
		return ascii.EdgeStyleSolid
	}
}

func convertSubgraphToAscii(sg *MermaidSubgraph) *ascii.InputSubgraph {
	result := &ascii.InputSubgraph{
		ID:       sg.ID,
		Label:    sg.Label,
		NodeIDs:  sg.NodeIDs,
		Children: make([]*ascii.InputSubgraph, 0),
	}

	for _, child := range sg.Children {
		result.Children = append(result.Children, convertSubgraphToAscii(child))
	}

	return result
}

// ============================================================================
// Sequence Diagram rendering
// ============================================================================

func renderSequenceDiagram(lines []string, colors DiagramColors, font string, transparent bool, opts *RenderOptions) (string, error) {
	// 1. Parse
	diagram := parser.ParseSequenceDiagram(lines)

	// 2. Layout
	seqLayoutOpts := layout.DefaultSequenceLayoutOptions()
	if opts != nil && opts.Padding > 0 {
		seqLayoutOpts.Padding = opts.Padding
	}
	positioned := layout.LayoutSequenceDiagram(diagram, &seqLayoutOpts)

	// 3. Render
	svg := renderSequenceSVG(positioned, colors, font, transparent)
	return svg, nil
}

// renderSequenceSVG renders a positioned sequence diagram to SVG.
func renderSequenceSVG(diagram *layout.PositionedSequenceDiagram, colors DiagramColors, font string, transparent bool) string {
	var parts []string

	// SVG root
	parts = append(parts, SVGOpenTag(diagram.Width, diagram.Height, colors, transparent))
	parts = append(parts, BuildStyleBlock(font, false))
	parts = append(parts, "<defs>")
	parts = append(parts, render.SequenceDiagramMarkers())
	parts = append(parts, "</defs>")

	// Draw lifelines (dashed vertical lines)
	for _, lifeline := range diagram.Lifelines {
		parts = append(parts, renderLifeline(lifeline))
	}

	// Draw actors
	for _, actor := range diagram.Actors {
		parts = append(parts, renderActor(actor))
	}

	// Draw activations
	for _, activation := range diagram.Activations {
		parts = append(parts, renderActivation(activation))
	}

	// Draw blocks (loop, alt, etc.)
	for _, block := range diagram.Blocks {
		parts = append(parts, renderBlock(block))
	}

	// Draw messages
	for _, msg := range diagram.Messages {
		parts = append(parts, renderMessage(msg))
	}

	// Draw notes
	for _, note := range diagram.Notes {
		parts = append(parts, renderNote(note))
	}

	parts = append(parts, "</svg>")
	return strings.Join(parts, "\n")
}

func renderLifeline(lifeline *layout.Lifeline) string {
	return strings.Join([]string{
		"<line",
		"  x1=\"", floatStr(lifeline.X), "\"",
		"  y1=\"", floatStr(lifeline.TopY), "\"",
		"  x2=\"", floatStr(lifeline.X), "\"",
		"  y2=\"", floatStr(lifeline.BottomY), "\"",
		"  stroke=\"var(--_line)\"",
		"  stroke-width=\"1\"",
		"  stroke-dasharray=\"4 4\"",
		"/>",
	}, "")
}

func renderActor(actor *layout.PositionedActor) string {
	x := actor.X - actor.Width/2
	y := actor.Y

	return strings.Join([]string{
		"<rect",
		"  x=\"", floatStr(x), "\"",
		"  y=\"", floatStr(y), "\"",
		"  width=\"", floatStr(actor.Width), "\"",
		"  height=\"", floatStr(actor.Height), "\"",
		"  rx=\"4\" ry=\"4\"",
		"  fill=\"var(--_node-fill)\"",
		"  stroke=\"var(--_node-stroke)\"",
		"  stroke-width=\"1\"",
		"/>",
		"<text",
		"  x=\"", floatStr(actor.X), "\"",
		"  y=\"", floatStr(y + actor.Height/2), "\"",
		"  text-anchor=\"middle\"",
		"  dy=\"", TextBaselineShift, "\"",
		"  font-size=\"", floatStr(FontSizes.NodeLabel), "\"",
		"  fill=\"var(--_text)\"",
		">", EscapeXML(actor.Label), "</text>",
	}, "")
}

func renderActivation(activation *layout.Activation) string {
	return strings.Join([]string{
		"<rect",
		"  x=\"", floatStr(activation.X), "\"",
		"  y=\"", floatStr(activation.TopY), "\"",
		"  width=\"", floatStr(activation.Width), "\"",
		"  height=\"", floatStr(activation.BottomY - activation.TopY), "\"",
		"  fill=\"var(--_node-fill)\"",
		"  stroke=\"var(--_node-stroke)\"",
		"  stroke-width=\"1\"",
		"/>",
	}, "")
}

func renderBlock(block *layout.PositionedBlock) string {
	var parts []string

	// Block rectangle
	parts = append(parts, strings.Join([]string{
		"<rect",
		"  x=\"", floatStr(block.X), "\"",
		"  y=\"", floatStr(block.Y), "\"",
		"  width=\"", floatStr(block.Width), "\"",
		"  height=\"", floatStr(block.Height), "\"",
		"  fill=\"none\"",
		"  stroke=\"var(--_line)\"",
		"  stroke-width=\"1\"",
		"/>",
	}, ""))

	// Block label
	parts = append(parts, strings.Join([]string{
		"<text",
		"  x=\"", floatStr(block.X + 8), "\"",
		"  y=\"", floatStr(block.Y + 12), "\"",
		"  font-size=\"", floatStr(FontSizes.EdgeLabel), "\"",
		"  font-weight=\"600\"",
		"  fill=\"var(--_text-sec)\"",
		">", EscapeXML(string(block.Type)), " ", EscapeXML(block.Label), "</text>",
	}, ""))

	// Dividers
	for _, div := range block.Dividers {
		parts = append(parts, strings.Join([]string{
			"<line",
			"  x1=\"", floatStr(block.X), "\"",
			"  y1=\"", floatStr(div.Y), "\"",
			"  x2=\"", floatStr(block.X + block.Width), "\"",
			"  y2=\"", floatStr(div.Y), "\"",
			"  stroke=\"var(--_line)\"",
			"  stroke-width=\"1\"",
			"  stroke-dasharray=\"4 4\"",
			"/>",
		}, ""))
	}

	return strings.Join(parts, "\n")
}

func renderMessage(msg *layout.PositionedMessage) string {
	var parts []string

	dashArray := ""
	if msg.LineStyle == LineStyleDashed {
		dashArray = " stroke-dasharray=\"4 4\""
	}

	marker := "seq-arrow-filled"
	if msg.ArrowHead == ArrowHeadOpen {
		marker = "seq-arrow-open"
	}

	if msg.IsSelf {
		// Self-message: U-shaped path
		loopWidth := 30.0
		loopHeight := 20.0
		parts = append(parts, strings.Join([]string{
			"<path",
			"  d=\"M ", floatStr(msg.X1), " ", floatStr(msg.Y),
			" h ", floatStr(loopWidth),
			" v ", floatStr(loopHeight),
			" h ", floatStr(-loopWidth), "\"",
			"  fill=\"none\"",
			"  stroke=\"var(--_line)\"",
			"  stroke-width=\"1\"",
			dashArray,
			"  marker-end=\"url(#", marker, ")\"",
			"/>",
		}, ""))
	} else {
		// Normal message
		parts = append(parts, strings.Join([]string{
			"<line",
			"  x1=\"", floatStr(msg.X1), "\"",
			"  y1=\"", floatStr(msg.Y), "\"",
			"  x2=\"", floatStr(msg.X2), "\"",
			"  y2=\"", floatStr(msg.Y), "\"",
			"  stroke=\"var(--_line)\"",
			"  stroke-width=\"1\"",
			dashArray,
			"  marker-end=\"url(#", marker, ")\"",
			"/>",
		}, ""))
	}

	// Message label
	if msg.Label != "" {
		labelX := (msg.X1 + msg.X2) / 2
		if msg.IsSelf {
			labelX = msg.X1 + 20
		}
		parts = append(parts, strings.Join([]string{
			"<text",
			"  x=\"", floatStr(labelX), "\"",
			"  y=\"", floatStr(msg.Y - 5), "\"",
			"  text-anchor=\"middle\"",
			"  font-size=\"", floatStr(FontSizes.EdgeLabel), "\"",
			"  fill=\"var(--_text-muted)\"",
			">", EscapeXML(msg.Label), "</text>",
		}, ""))
	}

	return strings.Join(parts, "\n")
}

func renderNote(note *layout.PositionedNote) string {
	return strings.Join([]string{
		"<rect",
		"  x=\"", floatStr(note.X), "\"",
		"  y=\"", floatStr(note.Y), "\"",
		"  width=\"", floatStr(note.Width), "\"",
		"  height=\"", floatStr(note.Height), "\"",
		"  fill=\"var(--_node-fill)\"",
		"  stroke=\"var(--_node-stroke)\"",
		"  stroke-width=\"1\"",
		"/>",
		"<text",
		"  x=\"", floatStr(note.X + note.Width/2), "\"",
		"  y=\"", floatStr(note.Y + note.Height/2), "\"",
		"  text-anchor=\"middle\"",
		"  dy=\"", TextBaselineShift, "\"",
		"  font-size=\"", floatStr(FontSizes.EdgeLabel), "\"",
		"  fill=\"var(--_text-muted)\"",
		">", EscapeXML(note.Text), "</text>",
	}, "")
}

// ============================================================================
// Class Diagram rendering
// ============================================================================

func renderClassDiagram(lines []string, colors DiagramColors, font string, transparent bool, opts *RenderOptions) (string, error) {
	// 1. Parse
	diagram := parser.ParseClassDiagram(lines)

	// 2. Layout using Graphviz
	layoutOpts := buildLayoutOptions(opts)
	positioned, err := layout.LayoutClassDiagram(diagram, layoutOpts)
	if err != nil {
		return "", err
	}

	// 3. Render
	svg := renderClassSVG(positioned, colors, font, transparent)
	return svg, nil
}

func renderClassSVG(diagram *layout.PositionedClassDiagram, colors DiagramColors, font string, transparent bool) string {
	var parts []string

	// SVG root
	parts = append(parts, SVGOpenTag(diagram.Width, diagram.Height, colors, transparent))
	parts = append(parts, BuildStyleBlock(font, true)) // true for mono font
	parts = append(parts, "<defs>")
	parts = append(parts, render.ClassDiagramMarkers())
	parts = append(parts, "</defs>")

	// 1. Draw relationships (behind classes)
	for _, rel := range diagram.Relationships {
		parts = append(parts, renderClassRelationship(rel))
	}

	// 2. Draw relationship labels
	for _, rel := range diagram.Relationships {
		if rel.Label != "" || rel.FromCardinality != "" || rel.ToCardinality != "" {
			parts = append(parts, renderRelationshipLabels(rel))
		}
	}

	// 3. Draw classes (on top)
	for _, class := range diagram.Classes {
		parts = append(parts, renderClassBox(class))
	}

	parts = append(parts, "</svg>")
	return strings.Join(parts, "\n")
}

func renderClassBox(class *layout.PositionedClassNode) string {
	var parts []string

	// Outer box
	parts = append(parts, strings.Join([]string{
		"<rect",
		"  x=\"", floatStr(class.X), "\"",
		"  y=\"", floatStr(class.Y), "\"",
		"  width=\"", floatStr(class.Width), "\"",
		"  height=\"", floatStr(class.Height), "\"",
		"  fill=\"var(--_node-fill)\"",
		"  stroke=\"var(--_node-stroke)\"",
		"  stroke-width=\"1\"",
		"/>",
	}, ""))

	// Header divider
	headerBottom := class.Y + class.HeaderHeight
	parts = append(parts, strings.Join([]string{
		"<line",
		"  x1=\"", floatStr(class.X), "\"",
		"  y1=\"", floatStr(headerBottom), "\"",
		"  x2=\"", floatStr(class.X + class.Width), "\"",
		"  y2=\"", floatStr(headerBottom), "\"",
		"  stroke=\"var(--_inner-stroke)\"",
		"  stroke-width=\"1\"",
		"/>",
	}, ""))

	// Attributes/methods divider
	attrBottom := headerBottom + class.AttrHeight
	parts = append(parts, strings.Join([]string{
		"<line",
		"  x1=\"", floatStr(class.X), "\"",
		"  y1=\"", floatStr(attrBottom), "\"",
		"  x2=\"", floatStr(class.X + class.Width), "\"",
		"  y2=\"", floatStr(attrBottom), "\"",
		"  stroke=\"var(--_inner-stroke)\"",
		"  stroke-width=\"1\"",
		"/>",
	}, ""))

	// Class name
	parts = append(parts, strings.Join([]string{
		"<text",
		"  x=\"", floatStr(class.X + class.Width/2), "\"",
		"  y=\"", floatStr(class.Y + class.HeaderHeight/2), "\"",
		"  text-anchor=\"middle\"",
		"  dy=\"", TextBaselineShift, "\"",
		"  font-size=\"", floatStr(FontSizes.NodeLabel), "\"",
		"  font-weight=\"600\"",
		"  fill=\"var(--_text)\"",
		">", EscapeXML(class.Label), "</text>",
	}, ""))

	// Annotation (if present)
	if class.Annotation != "" {
		parts = append(parts, strings.Join([]string{
			"<text",
			"  x=\"", floatStr(class.X + class.Width/2), "\"",
			"  y=\"", floatStr(class.Y + 10), "\"",
			"  text-anchor=\"middle\"",
			"  font-size=\"10\"",
			"  fill=\"var(--_text-muted)\"",
			"><<", EscapeXML(class.Annotation), ">></text>",
		}, ""))
	}

	// Attributes
	attrY := headerBottom + 15
	for _, attr := range class.Attributes {
		text := formatMember(attr)
		parts = append(parts, strings.Join([]string{
			"<text",
			"  x=\"", floatStr(class.X + 8), "\"",
			"  y=\"", floatStr(attrY), "\"",
			"  class=\"mono\"",
			"  font-size=\"11\"",
			"  fill=\"var(--_text)\"",
			">", EscapeXML(text), "</text>",
		}, ""))
		attrY += 20
	}

	// Methods
	methodY := attrBottom + 15
	for _, method := range class.Methods {
		text := formatMember(method) + "()"
		parts = append(parts, strings.Join([]string{
			"<text",
			"  x=\"", floatStr(class.X + 8), "\"",
			"  y=\"", floatStr(methodY), "\"",
			"  class=\"mono\"",
			"  font-size=\"11\"",
			"  fill=\"var(--_text)\"",
			">", EscapeXML(text), "</text>",
		}, ""))
		methodY += 20
	}

	return strings.Join(parts, "\n")
}

func formatMember(member *ClassMember) string {
	result := string(member.Visibility) + member.Name
	if member.Type != "" {
		result += ": " + member.Type
	}
	return result
}

func renderClassRelationship(rel *layout.PositionedClassRelationship) string {
	if len(rel.Points) < 2 {
		return ""
	}

	// Build polyline points
	var pointStrs []string
	for _, p := range rel.Points {
		pointStrs = append(pointStrs, floatStr(p.X)+","+floatStr(p.Y))
	}
	pathData := strings.Join(pointStrs, " ")

	// Line style (dashed for dependency and realization)
	dashArray := ""
	if rel.Type == ClassRelationDependency || rel.Type == ClassRelationRealization {
		dashArray = " stroke-dasharray=\"4 4\""
	}

	// Determine marker
	markerStart := ""
	markerEnd := ""
	marker := getMarkerForRelationType(rel.Type)

	if rel.MarkerAt == MarkerAtFrom {
		markerStart = " marker-start=\"url(#" + marker + "-start)\""
	} else {
		markerEnd = " marker-end=\"url(#" + marker + ")\""
	}

	return strings.Join([]string{
		"<polyline",
		"  points=\"", pathData, "\"",
		"  fill=\"none\"",
		"  stroke=\"var(--_line)\"",
		"  stroke-width=\"1\"",
		dashArray,
		markerStart,
		markerEnd,
		"/>",
	}, "")
}

func getMarkerForRelationType(relType ClassRelationType) string {
	switch relType {
	case ClassRelationInheritance:
		return "marker-inheritance"
	case ClassRelationComposition:
		return "marker-composition"
	case ClassRelationAggregation:
		return "marker-aggregation"
	case ClassRelationAssociation:
		return "marker-arrow"
	case ClassRelationDependency:
		return "marker-arrow"
	case ClassRelationRealization:
		return "marker-inheritance"
	default:
		return "marker-arrow"
	}
}

func renderRelationshipLabels(rel *layout.PositionedClassRelationship) string {
	var parts []string

	// 1. Relationship label (center)
	if rel.Label != "" && rel.LabelPosition != nil {
		parts = append(parts, renderRelationshipLabel(rel.LabelPosition.X, rel.LabelPosition.Y, rel.Label))
	}

	// 2. From-side cardinality (near start point)
	if rel.FromCardinality != "" && len(rel.Points) >= 1 {
		p := rel.Points[0]
		// Offset slightly toward center
		offsetX := 15.0
		offsetY := -10.0
		if len(rel.Points) >= 2 {
			dx := rel.Points[1].X - p.X
			dy := rel.Points[1].Y - p.Y
			if dx < 0 {
				offsetX = -offsetX
			}
			if dy > 0 {
				offsetY = 10
			}
		}
		parts = append(parts, renderCardinalityLabel(p.X+offsetX, p.Y+offsetY, rel.FromCardinality))
	}

	// 3. To-side cardinality (near end point)
	if rel.ToCardinality != "" && len(rel.Points) >= 2 {
		p := rel.Points[len(rel.Points)-1]
		// Offset slightly toward center
		offsetX := -15.0
		offsetY := -10.0
		dx := p.X - rel.Points[len(rel.Points)-2].X
		dy := p.Y - rel.Points[len(rel.Points)-2].Y
		if dx < 0 {
			offsetX = 15
		}
		if dy > 0 {
			offsetY = 10
		}
		parts = append(parts, renderCardinalityLabel(p.X+offsetX, p.Y+offsetY, rel.ToCardinality))
	}

	return strings.Join(parts, "\n")
}

func renderRelationshipLabel(x, y float64, label string) string {
	// Background pill for readability
	padding := 4.0
	fontSize := 11.0
	textWidth := float64(len(label)) * 6.0 // Approximate
	bgWidth := textWidth + padding*2
	bgHeight := fontSize + padding*2

	return strings.Join([]string{
		"<rect",
		"  x=\"", floatStr(x - bgWidth/2), "\"",
		"  y=\"", floatStr(y - bgHeight/2), "\"",
		"  width=\"", floatStr(bgWidth), "\"",
		"  height=\"", floatStr(bgHeight), "\"",
		"  rx=\"4\" ry=\"4\"",
		"  fill=\"var(--bg)\"",
		"  stroke=\"var(--_inner-stroke)\"",
		"  stroke-width=\"0.5\"",
		"/>",
		"<text",
		"  x=\"", floatStr(x), "\"",
		"  y=\"", floatStr(y), "\"",
		"  text-anchor=\"middle\"",
		"  dy=\"", TextBaselineShift, "\"",
		"  font-size=\"", floatStr(fontSize), "\"",
		"  fill=\"var(--_text-muted)\"",
		">", EscapeXML(label), "</text>",
	}, "")
}

func renderCardinalityLabel(x, y float64, cardinality string) string {
	return strings.Join([]string{
		"<text",
		"  x=\"", floatStr(x), "\"",
		"  y=\"", floatStr(y), "\"",
		"  text-anchor=\"middle\"",
		"  font-size=\"10\"",
		"  fill=\"var(--_text-muted)\"",
		">", EscapeXML(cardinality), "</text>",
	}, "")
}

// ============================================================================
// ER Diagram rendering
// ============================================================================

func renderErDiagram(lines []string, colors DiagramColors, font string, transparent bool, opts *RenderOptions) (string, error) {
	// 1. Parse
	diagram := parser.ParseErDiagram(lines)

	// 2. Layout using Graphviz
	layoutOpts := buildLayoutOptions(opts)
	positioned, err := layout.LayoutErDiagram(diagram, layoutOpts)
	if err != nil {
		return "", err
	}

	// 3. Render
	svg := renderErSVG(positioned, colors, font, transparent)
	return svg, nil
}

func renderErSVG(diagram *layout.PositionedErDiagram, colors DiagramColors, font string, transparent bool) string {
	var parts []string

	// SVG root
	parts = append(parts, SVGOpenTag(diagram.Width, diagram.Height, colors, transparent))
	parts = append(parts, BuildStyleBlock(font, true))
	parts = append(parts, "<defs>")
	parts = append(parts, render.ErDiagramMarkers())
	parts = append(parts, "</defs>")

	// 1. Draw relationships (behind entities)
	for _, rel := range diagram.Relationships {
		parts = append(parts, renderErRelationship(rel))
	}

	// 2. Draw relationship labels
	for _, rel := range diagram.Relationships {
		if rel.Label != "" {
			parts = append(parts, renderErRelationshipLabel(rel))
		}
	}

	// 3. Draw entities (on top)
	for _, entity := range diagram.Entities {
		parts = append(parts, renderEntityBox(entity))
	}

	parts = append(parts, "</svg>")
	return strings.Join(parts, "\n")
}

func renderEntityBox(entity *layout.PositionedErEntity) string {
	var parts []string

	// Outer box
	parts = append(parts, strings.Join([]string{
		"<rect",
		"  x=\"", floatStr(entity.X), "\"",
		"  y=\"", floatStr(entity.Y), "\"",
		"  width=\"", floatStr(entity.Width), "\"",
		"  height=\"", floatStr(entity.Height), "\"",
		"  fill=\"var(--_node-fill)\"",
		"  stroke=\"var(--_node-stroke)\"",
		"  stroke-width=\"1\"",
		"/>",
	}, ""))

	// Header
	headerBottom := entity.Y + entity.HeaderHeight
	parts = append(parts, strings.Join([]string{
		"<rect",
		"  x=\"", floatStr(entity.X), "\"",
		"  y=\"", floatStr(entity.Y), "\"",
		"  width=\"", floatStr(entity.Width), "\"",
		"  height=\"", floatStr(entity.HeaderHeight), "\"",
		"  fill=\"var(--_group-hdr)\"",
		"  stroke=\"var(--_node-stroke)\"",
		"  stroke-width=\"1\"",
		"/>",
	}, ""))

	// Entity name
	parts = append(parts, strings.Join([]string{
		"<text",
		"  x=\"", floatStr(entity.X + entity.Width/2), "\"",
		"  y=\"", floatStr(entity.Y + entity.HeaderHeight/2), "\"",
		"  text-anchor=\"middle\"",
		"  dy=\"", TextBaselineShift, "\"",
		"  font-size=\"", floatStr(FontSizes.NodeLabel), "\"",
		"  font-weight=\"600\"",
		"  fill=\"var(--_text)\"",
		">", EscapeXML(entity.Label), "</text>",
	}, ""))

	// Attributes
	attrY := headerBottom + entity.RowHeight/2 + 5
	for _, attr := range entity.Attributes {
		// Key badge
		keyBadge := ""
		for _, key := range attr.Keys {
			keyBadge += string(key) + " "
		}
		keyBadge = strings.TrimSpace(keyBadge)

		if keyBadge != "" {
			parts = append(parts, strings.Join([]string{
				"<text",
				"  x=\"", floatStr(entity.X + 8), "\"",
				"  y=\"", floatStr(attrY), "\"",
				"  font-size=\"10\"",
				"  fill=\"var(--_accent)\"",
				">", EscapeXML(keyBadge), "</text>",
			}, ""))
		}

		// Attribute text
		attrText := attr.Type + " " + attr.Name
		parts = append(parts, strings.Join([]string{
			"<text",
			"  x=\"", floatStr(entity.X + 40), "\"",
			"  y=\"", floatStr(attrY), "\"",
			"  class=\"mono\"",
			"  font-size=\"11\"",
			"  fill=\"var(--_text)\"",
			">", EscapeXML(attrText), "</text>",
		}, ""))

		attrY += entity.RowHeight
	}

	return strings.Join(parts, "\n")
}

func renderErRelationship(rel *layout.PositionedErRelationship) string {
	if len(rel.Points) < 2 {
		return ""
	}

	// Build polyline points
	var pointStrs []string
	for _, p := range rel.Points {
		pointStrs = append(pointStrs, floatStr(p.X)+","+floatStr(p.Y))
	}
	pathData := strings.Join(pointStrs, " ")

	// Line style (dashed for non-identifying relationships)
	dashArray := ""
	if !rel.Identifying {
		dashArray = " stroke-dasharray=\"4 4\""
	}

	// Determine markers based on cardinality
	markerStart := getMarkerForCardinality(rel.Cardinality1)
	markerEnd := getMarkerForCardinality(rel.Cardinality2)

	return strings.Join([]string{
		"<polyline",
		"  points=\"", pathData, "\"",
		"  fill=\"none\"",
		"  stroke=\"var(--_line)\"",
		"  stroke-width=\"1\"",
		dashArray,
		" marker-start=\"url(#", markerStart, ")\"",
		" marker-end=\"url(#", markerEnd, ")\"",
		"/>",
	}, "")
}

func getMarkerForCardinality(cardinality ErCardinality) string {
	switch cardinality {
	case ErCardinalityOne:
		return "crow-one"
	case ErCardinalityZeroOne:
		return "crow-zero-one"
	case ErCardinalityMany:
		return "crow-many"
	case ErCardinalityZeroMany:
		return "crow-zero-many"
	default:
		return "crow-one"
	}
}

func renderErRelationshipLabel(rel *layout.PositionedErRelationship) string {
	if rel.LabelPosition == nil {
		return ""
	}

	x := rel.LabelPosition.X
	y := rel.LabelPosition.Y

	// Background pill for readability
	padding := 4.0
	fontSize := 11.0
	textWidth := float64(len(rel.Label)) * 6.0 // Approximate
	bgWidth := textWidth + padding*2
	bgHeight := fontSize + padding*2

	return strings.Join([]string{
		"<rect",
		"  x=\"", floatStr(x - bgWidth/2), "\"",
		"  y=\"", floatStr(y - bgHeight/2), "\"",
		"  width=\"", floatStr(bgWidth), "\"",
		"  height=\"", floatStr(bgHeight), "\"",
		"  rx=\"4\" ry=\"4\"",
		"  fill=\"var(--bg)\"",
		"  stroke=\"var(--_inner-stroke)\"",
		"  stroke-width=\"0.5\"",
		"/>",
		"<text",
		"  x=\"", floatStr(x), "\"",
		"  y=\"", floatStr(y), "\"",
		"  text-anchor=\"middle\"",
		"  dy=\"", TextBaselineShift, "\"",
		"  font-size=\"", floatStr(fontSize), "\"",
		"  fill=\"var(--_text-muted)\"",
		">", EscapeXML(rel.Label), "</text>",
	}, "")
}

// ============================================================================
// Utilities
// ============================================================================

func floatStr(f float64) string {
	// Format float, trim unnecessary trailing zeros after decimal point
	if f == float64(int64(f)) {
		return itoa(int(f))
	}
	// One decimal place is enough for SVG
	intPart := int64(f)
	fracPart := int64((f - float64(intPart)) * 10)
	if fracPart < 0 {
		fracPart = -fracPart
	}
	if fracPart == 0 {
		return itoa(int(intPart))
	}
	return itoa(int(intPart)) + "." + itoa(int(fracPart))
}

func itoa(i int) string {
	if i < 0 {
		return "-" + itoa(-i)
	}
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}
