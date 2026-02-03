package render

import (
	"fmt"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// ============================================================================
// Arrow marker definitions for different diagram types
// ============================================================================

// ClassDiagramMarkers returns marker definitions for class diagrams.
func ClassDiagramMarkers() string {
	return `  <!-- Inheritance: hollow triangle (end) -->
  <marker id="marker-inheritance" markerWidth="12" markerHeight="12" refX="12" refY="6" orient="auto">
    <polygon points="0 0, 12 6, 0 12" fill="var(--bg)" stroke="var(--_line)" stroke-width="1" />
  </marker>
  <!-- Inheritance: hollow triangle (start) -->
  <marker id="marker-inheritance-start" markerWidth="12" markerHeight="12" refX="0" refY="6" orient="auto-start-reverse">
    <polygon points="12 0, 0 6, 12 12" fill="var(--bg)" stroke="var(--_line)" stroke-width="1" />
  </marker>
  <!-- Composition: filled diamond (end) -->
  <marker id="marker-composition" markerWidth="12" markerHeight="8" refX="12" refY="4" orient="auto">
    <polygon points="0 4, 6 0, 12 4, 6 8" fill="var(--_line)" stroke="var(--_line)" stroke-width="1" />
  </marker>
  <!-- Composition: filled diamond (start) -->
  <marker id="marker-composition-start" markerWidth="12" markerHeight="8" refX="0" refY="4" orient="auto-start-reverse">
    <polygon points="12 4, 6 0, 0 4, 6 8" fill="var(--_line)" stroke="var(--_line)" stroke-width="1" />
  </marker>
  <!-- Aggregation: hollow diamond (end) -->
  <marker id="marker-aggregation" markerWidth="12" markerHeight="8" refX="12" refY="4" orient="auto">
    <polygon points="0 4, 6 0, 12 4, 6 8" fill="var(--bg)" stroke="var(--_line)" stroke-width="1" />
  </marker>
  <!-- Aggregation: hollow diamond (start) -->
  <marker id="marker-aggregation-start" markerWidth="12" markerHeight="8" refX="0" refY="4" orient="auto-start-reverse">
    <polygon points="12 4, 6 0, 0 4, 6 8" fill="var(--bg)" stroke="var(--_line)" stroke-width="1" />
  </marker>
  <!-- Association/Dependency: open arrow (end) -->
  <marker id="marker-arrow" markerWidth="10" markerHeight="8" refX="10" refY="4" orient="auto">
    <polyline points="0 0, 10 4, 0 8" fill="none" stroke="var(--_line)" stroke-width="1" />
  </marker>
  <!-- Association/Dependency: open arrow (start) -->
  <marker id="marker-arrow-start" markerWidth="10" markerHeight="8" refX="0" refY="4" orient="auto-start-reverse">
    <polyline points="10 0, 0 4, 10 8" fill="none" stroke="var(--_line)" stroke-width="1" />
  </marker>`
}

// ErDiagramMarkers returns marker definitions for ER diagrams.
func ErDiagramMarkers() string {
	return `  <!-- Crow's foot: one-or-more -->
  <marker id="crow-many" markerWidth="14" markerHeight="12" refX="14" refY="6" orient="auto">
    <line x1="0" y1="0" x2="14" y2="6" stroke="var(--_line)" stroke-width="1" />
    <line x1="0" y1="12" x2="14" y2="6" stroke="var(--_line)" stroke-width="1" />
    <line x1="10" y1="0" x2="10" y2="12" stroke="var(--_line)" stroke-width="1" />
  </marker>
  <!-- Crow's foot: zero-or-more -->
  <marker id="crow-zero-many" markerWidth="18" markerHeight="12" refX="18" refY="6" orient="auto">
    <circle cx="5" cy="6" r="4" fill="var(--bg)" stroke="var(--_line)" stroke-width="1" />
    <line x1="10" y1="0" x2="18" y2="6" stroke="var(--_line)" stroke-width="1" />
    <line x1="10" y1="12" x2="18" y2="6" stroke="var(--_line)" stroke-width="1" />
  </marker>
  <!-- One: single line -->
  <marker id="crow-one" markerWidth="8" markerHeight="12" refX="8" refY="6" orient="auto">
    <line x1="4" y1="0" x2="4" y2="12" stroke="var(--_line)" stroke-width="1" />
    <line x1="8" y1="0" x2="8" y2="12" stroke="var(--_line)" stroke-width="1" />
  </marker>
  <!-- Zero-or-one -->
  <marker id="crow-zero-one" markerWidth="12" markerHeight="12" refX="12" refY="6" orient="auto">
    <circle cx="5" cy="6" r="4" fill="var(--bg)" stroke="var(--_line)" stroke-width="1" />
    <line x1="10" y1="0" x2="10" y2="12" stroke="var(--_line)" stroke-width="1" />
  </marker>`
}

// SequenceDiagramMarkers returns marker definitions for sequence diagrams.
func SequenceDiagramMarkers() string {
	w := types.ArrowHeadDimensions.Width
	h := types.ArrowHeadDimensions.Height

	return fmt.Sprintf(`  <!-- Filled arrow -->
  <marker id="seq-arrow-filled" markerWidth="%.1f" markerHeight="%.1f" refX="%.1f" refY="%.1f" orient="auto">
    <polygon points="0 0, %.1f %.1f, 0 %.1f" fill="var(--_arrow)" />
  </marker>
  <!-- Open arrow -->
  <marker id="seq-arrow-open" markerWidth="%.1f" markerHeight="%.1f" refX="%.1f" refY="%.1f" orient="auto">
    <polyline points="0 0, %.1f %.1f, 0 %.1f" fill="none" stroke="var(--_arrow)" stroke-width="1" />
  </marker>
  <!-- X marker (async lost) -->
  <marker id="seq-arrow-x" markerWidth="10" markerHeight="10" refX="5" refY="5" orient="auto">
    <line x1="0" y1="0" x2="10" y2="10" stroke="var(--_arrow)" stroke-width="2" />
    <line x1="10" y1="0" x2="0" y2="10" stroke="var(--_arrow)" stroke-width="2" />
  </marker>`,
		w, h, w, h/2, w, h/2, h,
		w, h, w, h/2, w, h/2, h,
	)
}
