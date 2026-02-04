package ascii

import (
	"strings"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// ErRenderOptions contains options for ER diagram ASCII rendering.
type ErRenderOptions struct {
	UseAscii bool
}

// erEntityBox represents a rendered entity box.
type erEntityBox struct {
	entity *types.ErEntity
	width  int
	lines  []string
}

// RenderErAscii renders an ER diagram to ASCII/Unicode text.
func RenderErAscii(diagram *types.ErDiagram, opts *ErRenderOptions) string {
	if len(diagram.Entities) == 0 {
		return "\n"
	}

	useAscii := opts != nil && opts.UseAscii

	// Box drawing characters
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

	boxes := make([]*erEntityBox, len(diagram.Entities))

	for i, entity := range diagram.Entities {
		var lines []string
		maxWidth := len(entity.Label)

		// Check attribute widths
		for _, attr := range entity.Attributes {
			attrLine := formatErAttribute(attr)
			if len(attrLine) > maxWidth {
				maxWidth = len(attrLine)
			}
		}

		// Add padding
		boxWidth := maxWidth + 4 // 2 padding each side

		// Build box lines
		// Top border (header)
		lines = append(lines, string(topLeft)+strings.Repeat(string(horizontal), boxWidth)+string(topRight))

		// Entity name (header)
		lines = append(lines, string(vertical)+centerPad(entity.Label, boxWidth)+string(vertical))

		// Divider
		lines = append(lines, string(vertical)+strings.Repeat(string(horizontal), boxWidth)+string(vertical))

		// Attributes
		if len(entity.Attributes) == 0 {
			lines = append(lines, string(vertical)+strings.Repeat(" ", boxWidth)+string(vertical))
		} else {
			for _, attr := range entity.Attributes {
				attrLine := formatErAttribute(attr)
				lines = append(lines, string(vertical)+" "+leftPad(attrLine, boxWidth-2)+string(vertical))
			}
		}

		// Bottom border
		lines = append(lines, string(bottomLeft)+strings.Repeat(string(horizontal), boxWidth)+string(bottomRight))

		boxes[i] = &erEntityBox{
			entity: entity,
			width:  boxWidth + 2,
			lines:  lines,
		}
	}

	// Layout: if we have relationships, try to lay out side by side
	// For simplicity, we'll do a basic horizontal layout for 2 entities with relationship
	// Otherwise, vertical stack

	if len(diagram.Entities) == 2 && len(diagram.Relationships) > 0 {
		// Side by side layout
		return renderSideBySide(boxes, diagram.Relationships, useAscii)
	}

	// Vertical stack layout
	var result []string

	for i, box := range boxes {
		result = append(result, box.lines...)

		// Add relationship indicator if not last
		if i < len(boxes)-1 {
			// Check if there's a relationship
			hasRel := false
			for _, rel := range diagram.Relationships {
				if rel.Entity1 == box.entity.ID || rel.Entity2 == box.entity.ID {
					hasRel = true
					break
				}
			}
			if hasRel {
				centerX := box.width / 2
				if useAscii {
					result = append(result, strings.Repeat(" ", centerX)+"|")
				} else {
					result = append(result, strings.Repeat(" ", centerX)+"│")
				}
			}
			result = append(result, "")
		}
	}

	return strings.Join(result, "\n") + "\n"
}

// renderSideBySide renders two entity boxes side by side with relationship line.
func renderSideBySide(boxes []*erEntityBox, relationships []*types.ErRelationship, useAscii bool) string {
	if len(boxes) < 2 {
		return "\n"
	}

	box1 := boxes[0]
	box2 := boxes[1]

	// Find relationship between the two entities
	var rel *types.ErRelationship
	for _, r := range relationships {
		if (r.Entity1 == box1.entity.ID && r.Entity2 == box2.entity.ID) ||
			(r.Entity1 == box2.entity.ID && r.Entity2 == box1.entity.ID) {
			rel = r
			break
		}
	}

	// Calculate spacing
	gap := 8

	// Get max height
	maxLines := len(box1.lines)
	if len(box2.lines) > maxLines {
		maxLines = len(box2.lines)
	}

	var result []string

	// Draw line by line
	for i := 0; i < maxLines; i++ {
		var line1, line2 string

		if i < len(box1.lines) {
			line1 = box1.lines[i]
		} else {
			line1 = strings.Repeat(" ", box1.width)
		}

		if i < len(box2.lines) {
			line2 = box2.lines[i]
		} else {
			line2 = strings.Repeat(" ", box2.width)
		}

		// Add connector in the middle row
		middleRow := maxLines / 2
		if i == middleRow && rel != nil {
			// Build relationship line with cardinality markers
			relLine := buildRelationshipLine(rel, gap, useAscii)
			result = append(result, line1+relLine+line2)
		} else {
			result = append(result, line1+strings.Repeat(" ", gap)+line2)
		}
	}

	// Add relationship label below
	if rel != nil && rel.Label != "" {
		labelOffset := box1.width + gap/2 - len(rel.Label)/2
		if labelOffset < 0 {
			labelOffset = 0
		}
		result = append(result, "")
		result = append(result, strings.Repeat(" ", labelOffset)+rel.Label)
	}

	return strings.Join(result, "\n") + "\n"
}

// buildRelationshipLine builds the relationship connector with cardinality markers.
func buildRelationshipLine(rel *types.ErRelationship, width int, useAscii bool) string {
	var line, dash string
	if useAscii {
		dash = "-"
	} else {
		dash = "─"
	}

	// Build cardinality markers
	card1 := cardinalityToAscii(rel.Cardinality1, useAscii)
	card2 := cardinalityToAscii(rel.Cardinality2, useAscii)

	lineWidth := width - len(card1) - len(card2)
	if lineWidth < 1 {
		lineWidth = 1
	}

	line = card1 + strings.Repeat(dash, lineWidth) + card2

	return line
}

// cardinalityToAscii converts cardinality to ASCII representation.
func cardinalityToAscii(card types.ErCardinality, useAscii bool) string {
	switch card {
	case types.ErCardinalityOne:
		if useAscii {
			return "||"
		}
		return "║"
	case types.ErCardinalityZeroOne:
		if useAscii {
			return "o|"
		}
		return "○│"
	case types.ErCardinalityMany:
		if useAscii {
			return "><"
		}
		return "╢"
	case types.ErCardinalityZeroMany:
		if useAscii {
			return "o<"
		}
		return "○╢"
	default:
		return "--"
	}
}

// formatErAttribute formats an ER attribute as string.
func formatErAttribute(attr *types.ErAttribute) string {
	var parts []string

	// Key indicators
	for _, key := range attr.Keys {
		parts = append(parts, string(key))
	}

	// Type and name
	parts = append(parts, attr.Type+" "+attr.Name)

	return strings.Join(parts, " ")
}
