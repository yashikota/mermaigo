// Package mermaid provides Mermaid diagram parsing, layout, and rendering.
//
// It supports five diagram types: Flowchart, State, Sequence, Class, and ER diagrams.
// Output formats include SVG (with theming) and ASCII/Unicode (terminal-friendly).
package mermaid

// Re-export types from the types package for public API.
import "github.com/yashikota/mermaigo/pkg/mermaid/types"

// ============================================================================
// Type aliases — re-export from types package
// ============================================================================

// Graph types
type (
	MermaidGraph    = types.MermaidGraph
	MermaidNode     = types.MermaidNode
	MermaidEdge     = types.MermaidEdge
	MermaidSubgraph = types.MermaidSubgraph
	Direction       = types.Direction
	NodeShape       = types.NodeShape
	EdgeStyle       = types.EdgeStyle
)

// Direction constants
const (
	DirectionTD = types.DirectionTD
	DirectionTB = types.DirectionTB
	DirectionLR = types.DirectionLR
	DirectionBT = types.DirectionBT
	DirectionRL = types.DirectionRL
)

// Node shape constants
const (
	ShapeRectangle        = types.ShapeRectangle
	ShapeRounded          = types.ShapeRounded
	ShapeDiamond          = types.ShapeDiamond
	ShapeStadium          = types.ShapeStadium
	ShapeCircle           = types.ShapeCircle
	ShapeSubroutine       = types.ShapeSubroutine
	ShapeDoubleCircle     = types.ShapeDoubleCircle
	ShapeHexagon          = types.ShapeHexagon
	ShapeCylinder         = types.ShapeCylinder
	ShapeAsymmetric       = types.ShapeAsymmetric
	ShapeTrapezoid        = types.ShapeTrapezoid
	ShapeTrapezoidAlt     = types.ShapeTrapezoidAlt
	ShapeParallelogram    = types.ShapeParallelogram
	ShapeParallelogramAlt = types.ShapeParallelogramAlt
	ShapeStateStart       = types.ShapeStateStart
	ShapeStateEnd         = types.ShapeStateEnd
)

// Edge style constants
const (
	EdgeStyleSolid  = types.EdgeStyleSolid
	EdgeStyleDotted = types.EdgeStyleDotted
	EdgeStyleThick  = types.EdgeStyleThick
)

// Positioned types
type (
	PositionedGraph = types.PositionedGraph
	PositionedNode  = types.PositionedNode
	PositionedEdge  = types.PositionedEdge
	PositionedGroup = types.PositionedGroup
	Point           = types.Point
)

// Sequence diagram types
type (
	SequenceDiagram = types.SequenceDiagram
	Actor           = types.Actor
	ActorType       = types.ActorType
	Message         = types.Message
	LineStyle       = types.LineStyle
	ArrowHead       = types.ArrowHead
	Block           = types.Block
	BlockType       = types.BlockType
	BlockDivider    = types.BlockDivider
	Note            = types.Note
	NotePosition    = types.NotePosition
)

// Sequence diagram constants
const (
	ActorTypeParticipant = types.ActorTypeParticipant
	ActorTypeActor       = types.ActorTypeActor
	LineStyleSolid       = types.LineStyleSolid
	LineStyleDashed      = types.LineStyleDashed
	ArrowHeadFilled      = types.ArrowHeadFilled
	ArrowHeadOpen        = types.ArrowHeadOpen
	BlockTypeLoop        = types.BlockTypeLoop
	BlockTypeAlt         = types.BlockTypeAlt
	BlockTypeOpt         = types.BlockTypeOpt
	BlockTypePar         = types.BlockTypePar
	BlockTypeCritical    = types.BlockTypeCritical
	BlockTypeBreak       = types.BlockTypeBreak
	BlockTypeRect        = types.BlockTypeRect
	NotePositionLeft     = types.NotePositionLeft
	NotePositionRight    = types.NotePositionRight
	NotePositionOver     = types.NotePositionOver
)

// Class diagram types
type (
	ClassDiagram      = types.ClassDiagram
	ClassNode         = types.ClassNode
	ClassMember       = types.ClassMember
	ClassVisibility   = types.ClassVisibility
	ClassRelationship = types.ClassRelationship
	ClassRelationType = types.ClassRelationType
	MarkerPosition    = types.MarkerPosition
	ClassNamespace    = types.ClassNamespace
)

// Class diagram constants
const (
	ClassVisibilityPublic    = types.ClassVisibilityPublic
	ClassVisibilityPrivate   = types.ClassVisibilityPrivate
	ClassVisibilityProtected = types.ClassVisibilityProtected
	ClassVisibilityPackage   = types.ClassVisibilityPackage
	ClassVisibilityNone      = types.ClassVisibilityNone
	ClassRelationInheritance = types.ClassRelationInheritance
	ClassRelationComposition = types.ClassRelationComposition
	ClassRelationAggregation = types.ClassRelationAggregation
	ClassRelationAssociation = types.ClassRelationAssociation
	ClassRelationDependency  = types.ClassRelationDependency
	ClassRelationRealization = types.ClassRelationRealization
	MarkerAtFrom             = types.MarkerAtFrom
	MarkerAtTo               = types.MarkerAtTo
)

// ER diagram types
type (
	ErDiagram      = types.ErDiagram
	ErEntity       = types.ErEntity
	ErAttribute    = types.ErAttribute
	ErKeyType      = types.ErKeyType
	ErRelationship = types.ErRelationship
	ErCardinality  = types.ErCardinality
)

// ER diagram constants
const (
	ErKeyPrimary          = types.ErKeyPrimary
	ErKeyForeign          = types.ErKeyForeign
	ErKeyUnique           = types.ErKeyUnique
	ErCardinalityOne      = types.ErCardinalityOne
	ErCardinalityZeroOne  = types.ErCardinalityZeroOne
	ErCardinalityMany     = types.ErCardinalityMany
	ErCardinalityZeroMany = types.ErCardinalityZeroMany
)

// NewMermaidGraph creates a new graph with initialized maps.
func NewMermaidGraph() *MermaidGraph {
	return types.NewMermaidGraph()
}
