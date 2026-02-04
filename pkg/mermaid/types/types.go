// Package types contains shared type definitions for the mermaid package.
package types

import (
	"fmt"
	"html"
	"net/url"
	"strings"
)

// ============================================================================
// Parsed graph — logical structure extracted from Mermaid text
// ============================================================================

// MermaidGraph represents a parsed flowchart or state diagram.
type MermaidGraph struct {
	Direction        Direction
	Nodes            map[string]*MermaidNode
	Edges            []*MermaidEdge
	Subgraphs        []*MermaidSubgraph
	ClassDefs        map[string]map[string]string
	ClassAssignments map[string]string            // Maps node IDs to class names
	NodeStyles       map[string]map[string]string // Maps node IDs to inline styles
}

// NewMermaidGraph creates a new graph with initialized maps.
func NewMermaidGraph() *MermaidGraph {
	return &MermaidGraph{
		Direction:        DirectionTD,
		Nodes:            make(map[string]*MermaidNode),
		Edges:            make([]*MermaidEdge, 0),
		Subgraphs:        make([]*MermaidSubgraph, 0),
		ClassDefs:        make(map[string]map[string]string),
		ClassAssignments: make(map[string]string),
		NodeStyles:       make(map[string]map[string]string),
	}
}

// Direction represents the graph layout direction.
type Direction string

const (
	DirectionTD Direction = "TD" // Top to Down
	DirectionTB Direction = "TB" // Top to Bottom (same as TD)
	DirectionLR Direction = "LR" // Left to Right
	DirectionBT Direction = "BT" // Bottom to Top
	DirectionRL Direction = "RL" // Right to Left
)

// MermaidNode represents a node in the graph.
type MermaidNode struct {
	ID    string
	Label string
	Shape NodeShape
}

// NodeShape represents the visual shape of a node.
type NodeShape string

const (
	ShapeRectangle        NodeShape = "rectangle"     // [text]
	ShapeRounded          NodeShape = "rounded"       // (text)
	ShapeDiamond          NodeShape = "diamond"       // {text}
	ShapeStadium          NodeShape = "stadium"       // ([text])
	ShapeCircle           NodeShape = "circle"        // ((text))
	ShapeSubroutine       NodeShape = "subroutine"    // [[text]] — double-bordered rectangle
	ShapeDoubleCircle     NodeShape = "doublecircle"  // (((text))) — concentric circles
	ShapeHexagon          NodeShape = "hexagon"       // {{text}} — six-sided polygon
	ShapeCylinder         NodeShape = "cylinder"      // [(text)] — database cylinder
	ShapeAsymmetric       NodeShape = "asymmetric"    // >text] — flag/banner shape
	ShapeTrapezoid        NodeShape = "trapezoid"     // [/text\] — wider bottom
	ShapeTrapezoidAlt     NodeShape = "trapezoid-alt" // [\text/] — wider top
	ShapeParallelogram    NodeShape = "parallelogram"
	ShapeParallelogramAlt NodeShape = "parallelogram-alt"
	ShapeStateStart       NodeShape = "state-start" // [*] — filled circle (start pseudostate)
	ShapeStateEnd         NodeShape = "state-end"   // [*] — bullseye circle (end pseudostate)
)

// MermaidEdge represents a connection between two nodes.
type MermaidEdge struct {
	Source        string
	Target        string
	Label         string
	Style         EdgeStyle
	HasArrowStart bool // Render arrowhead at source
	HasArrowEnd   bool // Render arrowhead at target
}

// EdgeStyle represents the visual style of an edge.
type EdgeStyle string

const (
	EdgeStyleSolid  EdgeStyle = "solid"
	EdgeStyleDotted EdgeStyle = "dotted"
	EdgeStyleThick  EdgeStyle = "thick"
)

// MermaidSubgraph represents a group of nodes.
type MermaidSubgraph struct {
	ID        string
	Label     string
	NodeIDs   []string
	Children  []*MermaidSubgraph
	Direction Direction // Optional direction override
}

// ============================================================================
// Positioned graph — after layout, ready for SVG rendering
// ============================================================================

// PositionedGraph represents a graph with computed positions.
type PositionedGraph struct {
	Width  float64
	Height float64
	Nodes  []*PositionedNode
	Edges  []*PositionedEdge
	Groups []*PositionedGroup
}

// PositionedNode represents a node with computed position and size.
type PositionedNode struct {
	ID          string
	Label       string
	Shape       NodeShape
	X           float64
	Y           float64
	Width       float64
	Height      float64
	InlineStyle map[string]string // Styles from classDef + explicit style statements
}

// PositionedEdge represents an edge with computed path.
type PositionedEdge struct {
	Source        string
	Target        string
	Label         string
	Style         EdgeStyle
	HasArrowStart bool
	HasArrowEnd   bool
	Points        []Point // Full path including bends
	LabelPosition *Point  // Label center position
}

// Point represents a 2D coordinate.
type Point struct {
	X float64
	Y float64
}

// PositionedGroup represents a subgraph with computed position and size.
type PositionedGroup struct {
	ID       string
	Label    string
	X        float64
	Y        float64
	Width    float64
	Height   float64
	Children []*PositionedGroup
}

// ============================================================================
// Sequence Diagram types
// ============================================================================

// SequenceDiagram represents a parsed sequence diagram.
type SequenceDiagram struct {
	Actors   []*Actor
	Messages []*Message
	Blocks   []*Block
	Notes    []*Note
}

// Actor represents a participant in a sequence diagram.
type Actor struct {
	ID    string
	Label string
	Type  ActorType
}

// ActorType represents the visual type of an actor.
type ActorType string

const (
	ActorTypeParticipant ActorType = "participant"
	ActorTypeActor       ActorType = "actor"
)

// Message represents a communication between actors.
type Message struct {
	From       string
	To         string
	Label      string
	LineStyle  LineStyle
	ArrowHead  ArrowHead
	Activate   bool // Activate the target lifeline (+)
	Deactivate bool // Deactivate the source lifeline (-)
}

// LineStyle represents the style of message line.
type LineStyle string

const (
	LineStyleSolid  LineStyle = "solid"
	LineStyleDashed LineStyle = "dashed"
)

// ArrowHead represents the style of arrow head.
type ArrowHead string

const (
	ArrowHeadFilled ArrowHead = "filled"
	ArrowHeadOpen   ArrowHead = "open"
)

// Block represents a structural block (loop, alt, opt, etc.).
type Block struct {
	Type       BlockType
	Label      string
	StartIndex int
	EndIndex   int
	Dividers   []*BlockDivider // For alt/par blocks: where "else"/"and" dividers appear
}

// BlockType represents the type of block.
type BlockType string

const (
	BlockTypeLoop     BlockType = "loop"
	BlockTypeAlt      BlockType = "alt"
	BlockTypeOpt      BlockType = "opt"
	BlockTypePar      BlockType = "par"
	BlockTypeCritical BlockType = "critical"
	BlockTypeBreak    BlockType = "break"
	BlockTypeRect     BlockType = "rect"
)

// BlockDivider represents a divider within a block (else/and).
type BlockDivider struct {
	Index int // Message index where the divider appears
	Label string
}

// Note represents a note attached to an actor.
type Note struct {
	ActorIDs   []string // Which actor(s) the note is attached to
	Text       string
	Position   NotePosition
	AfterIndex int // Message index after which this note appears
}

// NotePosition represents where a note is placed.
type NotePosition string

const (
	NotePositionLeft  NotePosition = "left"
	NotePositionRight NotePosition = "right"
	NotePositionOver  NotePosition = "over"
)

// ============================================================================
// Class Diagram types
// ============================================================================

// ClassDiagram represents a parsed class diagram.
type ClassDiagram struct {
	Classes       []*ClassNode
	Relationships []*ClassRelationship
	Namespaces    []*ClassNamespace
}

// ClassNode represents a class definition.
type ClassNode struct {
	ID         string
	Label      string
	Annotation string // <<interface>>, <<abstract>>, <<service>>, <<enumeration>>
	Attributes []*ClassMember
	Methods    []*ClassMember
}

// ClassMember represents a class member (attribute or method).
type ClassMember struct {
	Visibility ClassVisibility // + public, - private, # protected, ~ package
	Name       string
	Type       string // Type annotation (e.g., "String", "int", "void")
	IsStatic   bool   // Static member (underlined in UML)
	IsAbstract bool   // Abstract member (italic in UML)
}

// ClassVisibility represents member visibility.
type ClassVisibility string

const (
	ClassVisibilityPublic    ClassVisibility = "+"
	ClassVisibilityPrivate   ClassVisibility = "-"
	ClassVisibilityProtected ClassVisibility = "#"
	ClassVisibilityPackage   ClassVisibility = "~"
	ClassVisibilityNone      ClassVisibility = ""
)

// ClassRelationship represents a relationship between classes.
type ClassRelationship struct {
	From            string
	To              string
	Type            ClassRelationType
	MarkerAt        MarkerPosition // Which end has the UML marker
	Label           string
	FromCardinality string // Cardinality at the "from" end (e.g., "1", "*", "0..1")
	ToCardinality   string // Cardinality at the "to" end
}

// ClassRelationType represents the type of class relationship.
type ClassRelationType string

const (
	ClassRelationInheritance ClassRelationType = "inheritance" // <|-- (solid line, hollow triangle)
	ClassRelationComposition ClassRelationType = "composition" // *-- (solid line, filled diamond)
	ClassRelationAggregation ClassRelationType = "aggregation" // o-- (solid line, hollow diamond)
	ClassRelationAssociation ClassRelationType = "association" // --> (solid line, open arrow)
	ClassRelationDependency  ClassRelationType = "dependency"  // ..> (dashed line, open arrow)
	ClassRelationRealization ClassRelationType = "realization" // ..|> (dashed line, hollow triangle)
)

// MarkerPosition represents which end of a relationship has the UML marker.
type MarkerPosition string

const (
	MarkerAtFrom MarkerPosition = "from"
	MarkerAtTo   MarkerPosition = "to"
)

// ClassNamespace represents a namespace containing classes.
type ClassNamespace struct {
	Name     string
	ClassIDs []string
}

// ============================================================================
// ER Diagram types
// ============================================================================

// ErDiagram represents a parsed entity-relationship diagram.
type ErDiagram struct {
	Entities      []*ErEntity
	Relationships []*ErRelationship
}

// ErEntity represents an entity in an ER diagram.
type ErEntity struct {
	ID         string
	Label      string // Display name (same as ID unless aliased)
	Attributes []*ErAttribute
}

// ErAttribute represents an attribute of an entity.
type ErAttribute struct {
	Type    string      // Data type (string, int, varchar, etc.)
	Name    string      // Attribute name
	Keys    []ErKeyType // Key constraints: PK, FK, UK
	Comment string      // Optional comment
}

// ErKeyType represents the key type of an attribute.
type ErKeyType string

const (
	ErKeyPrimary ErKeyType = "PK"
	ErKeyForeign ErKeyType = "FK"
	ErKeyUnique  ErKeyType = "UK"
)

// ErRelationship represents a relationship between entities.
type ErRelationship struct {
	Entity1      string
	Entity2      string
	Cardinality1 ErCardinality // Cardinality at entity1's end
	Cardinality2 ErCardinality // Cardinality at entity2's end
	Label        string        // Relationship verb/label
	Identifying  bool          // Whether identifying (solid) or non-identifying (dashed)
}

// ErCardinality represents the cardinality of a relationship (crow's foot notation).
type ErCardinality string

const (
	ErCardinalityOne      ErCardinality = "one"       // || exactly one
	ErCardinalityZeroOne  ErCardinality = "zero-one"  // |o zero or one
	ErCardinalityMany     ErCardinality = "many"      // }| one or more
	ErCardinalityZeroMany ErCardinality = "zero-many" // o{ zero or more
)

// ============================================================================
// Font metrics & styling constants
// ============================================================================

// EstimateTextWidth calculates the estimated width of text in pixels
// for proportional fonts (Inter).
func EstimateTextWidth(text string, fontSize float64, fontWeight int) float64 {
	var widthRatio float64
	switch {
	case fontWeight >= 600:
		widthRatio = 0.58
	case fontWeight >= 500:
		widthRatio = 0.55
	default:
		widthRatio = 0.52
	}
	return float64(len(text)) * fontSize * widthRatio
}

// EstimateMonoTextWidth calculates the estimated width of text in pixels
// for monospace fonts.
func EstimateMonoTextWidth(text string, fontSize float64) float64 {
	return float64(len(text)) * fontSize * 0.6
}

// MonoFont is the monospace font family used for code-like text.
const MonoFont = "'JetBrains Mono'"

// MonoFontStack is the full CSS fallback chain for monospace text.
const MonoFontStack = MonoFont + ", 'SF Mono', 'Fira Code', ui-monospace, monospace"

// FontSizes contains fixed font sizes used in the renderer (in px).
var FontSizes = struct {
	NodeLabel   float64
	EdgeLabel   float64
	GroupHeader float64
}{
	NodeLabel:   13,
	EdgeLabel:   11,
	GroupHeader: 12,
}

// FontWeights contains font weights used per element type.
var FontWeights = struct {
	NodeLabel   int
	EdgeLabel   int
	GroupHeader int
}{
	NodeLabel:   500,
	EdgeLabel:   400,
	GroupHeader: 600,
}

// GroupHeaderContentPad is the vertical gap between a subgraph header band
// and the content area below it (in px).
const GroupHeaderContentPad = 8

// NodePadding contains padding inside node shapes.
var NodePadding = struct {
	Horizontal   float64
	Vertical     float64
	DiamondExtra float64
}{
	Horizontal:   16,
	Vertical:     10,
	DiamondExtra: 24,
}

// StrokeWidths contains stroke widths per element type (in px).
var StrokeWidths = struct {
	OuterBox  float64
	InnerBox  float64
	Connector float64
}{
	OuterBox:  1,
	InnerBox:  0.75,
	Connector: 0.75,
}

// TextBaselineShift is the vertical shift applied to text elements for centering.
const TextBaselineShift = "0.35em"

// ArrowHeadDimensions contains arrow head dimensions.
var ArrowHeadDimensions = struct {
	Width  float64
	Height float64
}{
	Width:  8,
	Height: 4.8,
}

// ============================================================================
// XML/HTML utilities
// ============================================================================

// EscapeXML escapes special characters for XML/SVG output.
func EscapeXML(s string) string {
	return html.EscapeString(s)
}

// EscapeXMLAttribute escapes special characters for XML attribute values.
func EscapeXMLAttribute(s string) string {
	s = html.EscapeString(s)
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}

// Max returns the larger of two float64 values.
func Max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// Min returns the smaller of two float64 values.
func Min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// Clamp restricts a value to the range [min, max].
func Clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// ============================================================================
// Theme types & SVG utilities
// ============================================================================

// DiagramColors represents the color configuration for a diagram.
type DiagramColors struct {
	// Required colors
	Bg string // Background color → CSS variable --bg
	Fg string // Foreground / primary text color → CSS variable --fg

	// Optional enrichment colors (fall back to color-mix from bg+fg)
	Line    string // Edge/connector color → CSS variable --line
	Accent  string // Arrow heads, highlights → CSS variable --accent
	Muted   string // Secondary text, edge labels → CSS variable --muted
	Surface string // Node/box fill tint → CSS variable --surface
	Border  string // Node/group stroke color → CSS variable --border
}

// DefaultColors returns the default color configuration (zinc light).
func DefaultColors() DiagramColors {
	return DiagramColors{
		Bg: "#FFFFFF",
		Fg: "#27272A",
	}
}

// MixWeights contains the color-mix() percentages for derived variables.
var MixWeights = struct {
	Text        int
	TextSec     int
	TextMuted   int
	TextFaint   int
	Line        int
	Arrow       int
	NodeFill    int
	NodeStroke  int
	GroupHeader int
	InnerStroke int
	KeyBadge    int
}{
	Text:        100,
	TextSec:     60,
	TextMuted:   40,
	TextFaint:   25,
	Line:        30,
	Arrow:       50,
	NodeFill:    3,
	NodeStroke:  20,
	GroupHeader: 5,
	InnerStroke: 12,
	KeyBadge:    10,
}

// BuildStyleBlock generates the CSS style block for the SVG.
func BuildStyleBlock(font string, hasMonoFont bool) string {
	var sb strings.Builder

	sb.WriteString("<style>\n")

	// Font imports
	sb.WriteString(fmt.Sprintf("  @import url('https://fonts.googleapis.com/css2?family=%s:wght@400;500;600;700&amp;display=swap');\n",
		url.QueryEscape(font)))
	if hasMonoFont {
		sb.WriteString("  @import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500&amp;display=swap');\n")
	}

	// Font family rules
	sb.WriteString(fmt.Sprintf("  text { font-family: '%s', system-ui, sans-serif; }\n", font))
	if hasMonoFont {
		sb.WriteString("  .mono { font-family: 'JetBrains Mono', 'SF Mono', 'Fira Code', ui-monospace, monospace; }\n")
	}

	// Derived CSS variables
	sb.WriteString("  svg {\n")
	sb.WriteString("    /* Derived from --bg and --fg (overridable via --line, --accent, etc.) */\n")
	sb.WriteString("    --_text:          var(--fg);\n")
	sb.WriteString(fmt.Sprintf("    --_text-sec:      var(--muted, color-mix(in srgb, var(--fg) %d%%, var(--bg)));\n", MixWeights.TextSec))
	sb.WriteString(fmt.Sprintf("    --_text-muted:    var(--muted, color-mix(in srgb, var(--fg) %d%%, var(--bg)));\n", MixWeights.TextMuted))
	sb.WriteString(fmt.Sprintf("    --_text-faint:    color-mix(in srgb, var(--fg) %d%%, var(--bg));\n", MixWeights.TextFaint))
	sb.WriteString(fmt.Sprintf("    --_line:          var(--line, color-mix(in srgb, var(--fg) %d%%, var(--bg)));\n", MixWeights.Line))
	sb.WriteString(fmt.Sprintf("    --_arrow:         var(--accent, color-mix(in srgb, var(--fg) %d%%, var(--bg)));\n", MixWeights.Arrow))
	sb.WriteString(fmt.Sprintf("    --_node-fill:     var(--surface, color-mix(in srgb, var(--fg) %d%%, var(--bg)));\n", MixWeights.NodeFill))
	sb.WriteString(fmt.Sprintf("    --_node-stroke:   var(--border, color-mix(in srgb, var(--fg) %d%%, var(--bg)));\n", MixWeights.NodeStroke))
	sb.WriteString("    --_group-fill:    var(--bg);\n")
	sb.WriteString(fmt.Sprintf("    --_group-hdr:     color-mix(in srgb, var(--fg) %d%%, var(--bg));\n", MixWeights.GroupHeader))
	sb.WriteString(fmt.Sprintf("    --_inner-stroke:  color-mix(in srgb, var(--fg) %d%%, var(--bg));\n", MixWeights.InnerStroke))
	sb.WriteString(fmt.Sprintf("    --_key-badge:     color-mix(in srgb, var(--fg) %d%%, var(--bg));\n", MixWeights.KeyBadge))
	sb.WriteString("  }\n")
	sb.WriteString("</style>")

	return sb.String()
}

// SVGOpenTag generates the opening SVG tag with CSS variables.
func SVGOpenTag(width, height float64, colors DiagramColors, transparent bool) string {
	// Build the style string with only the provided color variables
	vars := []string{
		fmt.Sprintf("--bg:%s", colors.Bg),
		fmt.Sprintf("--fg:%s", colors.Fg),
	}

	if colors.Line != "" {
		vars = append(vars, fmt.Sprintf("--line:%s", colors.Line))
	}
	if colors.Accent != "" {
		vars = append(vars, fmt.Sprintf("--accent:%s", colors.Accent))
	}
	if colors.Muted != "" {
		vars = append(vars, fmt.Sprintf("--muted:%s", colors.Muted))
	}
	if colors.Surface != "" {
		vars = append(vars, fmt.Sprintf("--surface:%s", colors.Surface))
	}
	if colors.Border != "" {
		vars = append(vars, fmt.Sprintf("--border:%s", colors.Border))
	}

	style := strings.Join(vars, ";")
	if !transparent {
		style += ";background:var(--bg)"
	}

	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" style="%s">`,
		width, height, width, height, style,
	)
}
