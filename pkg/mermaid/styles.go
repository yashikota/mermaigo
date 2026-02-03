package mermaid

// Re-export style utilities and constants from the types package.
import "github.com/yashikota/mermaigo/pkg/mermaid/types"

// ============================================================================
// Font metrics — re-exported from types package
// ============================================================================

// EstimateTextWidth calculates the estimated width of text in pixels
// for proportional fonts (Inter).
var EstimateTextWidth = types.EstimateTextWidth

// EstimateMonoTextWidth calculates the estimated width of text in pixels
// for monospace fonts.
var EstimateMonoTextWidth = types.EstimateMonoTextWidth

// ============================================================================
// Font constants — re-exported from types package
// ============================================================================

// MonoFont is the monospace font family used for code-like text.
const MonoFont = types.MonoFont

// MonoFontStack is the full CSS fallback chain for monospace text.
const MonoFontStack = types.MonoFontStack

// FontSizes contains fixed font sizes used in the renderer (in px).
var FontSizes = types.FontSizes

// FontWeights contains font weights used per element type.
var FontWeights = types.FontWeights

// ============================================================================
// Spacing & sizing constants — re-exported from types package
// ============================================================================

// GroupHeaderContentPad is the vertical gap between a subgraph header band
// and the content area below it (in px).
const GroupHeaderContentPad = types.GroupHeaderContentPad

// NodePadding contains padding inside node shapes.
var NodePadding = types.NodePadding

// StrokeWidths contains stroke widths per element type (in px).
var StrokeWidths = types.StrokeWidths

// TextBaselineShift is the vertical shift applied to text elements for centering.
const TextBaselineShift = types.TextBaselineShift

// ArrowHeadDimensions contains arrow head dimensions.
var ArrowHeadDimensions = types.ArrowHeadDimensions

// ============================================================================
// XML/HTML utilities — re-exported from types package
// ============================================================================

// EscapeXML escapes special characters for XML/SVG output.
var EscapeXML = types.EscapeXML

// EscapeXMLAttribute escapes special characters for XML attribute values.
var EscapeXMLAttribute = types.EscapeXMLAttribute

// ============================================================================
// Math utilities — re-exported from types package
// ============================================================================

// Max returns the larger of two float64 values.
var Max = types.Max

// Min returns the smaller of two float64 values.
var Min = types.Min

// Clamp restricts a value to the range [min, max].
var Clamp = types.Clamp
