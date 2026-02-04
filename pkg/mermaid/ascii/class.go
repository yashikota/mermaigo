package ascii

import (
	"strings"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// ClassRenderOptions contains options for class diagram ASCII rendering.
type ClassRenderOptions struct {
	UseAscii bool
}

// RenderClassAscii renders a class diagram to ASCII/Unicode text.
func RenderClassAscii(diagram *types.ClassDiagram, opts *ClassRenderOptions) string {
	if len(diagram.Classes) == 0 {
		return "\n"
	}

	useAscii := opts != nil && opts.UseAscii

	// Box drawing characters
	var topLeft, topRight, bottomLeft, bottomRight, horizontal, vertical, teeRight, teeLeft rune
	if useAscii {
		topLeft, topRight = '+', '+'
		bottomLeft, bottomRight = '+', '+'
		horizontal, vertical = '-', '|'
		teeRight, teeLeft = '+', '+'
	} else {
		topLeft, topRight = '┌', '┐'
		bottomLeft, bottomRight = '└', '┘'
		horizontal, vertical = '─', '│'
		teeRight, teeLeft = '├', '┤'
	}

	// Calculate max width for each class
	type classBox struct {
		class    *types.ClassNode
		width    int
		lines    []string
		x, y     int
	}

	boxes := make([]*classBox, len(diagram.Classes))

	// Build class boxes
	for i, class := range diagram.Classes {
		var lines []string
		maxWidth := len(class.Label)

		// Annotation line
		if class.Annotation != "" {
			annotLine := "<<" + class.Annotation + ">>"
			if len(annotLine) > maxWidth {
				maxWidth = len(annotLine)
			}
		}

		// Check attribute widths
		for _, attr := range class.Attributes {
			memberLine := formatClassMember(attr)
			if len(memberLine) > maxWidth {
				maxWidth = len(memberLine)
			}
		}

		// Check method widths
		for _, method := range class.Methods {
			memberLine := formatClassMember(method) + "()"
			if len(memberLine) > maxWidth {
				maxWidth = len(memberLine)
			}
		}

		// Add padding
		boxWidth := maxWidth + 4 // 2 padding each side

		// Build box lines
		// Top border
		lines = append(lines, string(topLeft)+strings.Repeat(string(horizontal), boxWidth)+string(topRight))

		// Annotation (if present)
		if class.Annotation != "" {
			annotLine := "<<" + class.Annotation + ">>"
			lines = append(lines, string(vertical)+centerPad(annotLine, boxWidth)+string(vertical))
		}

		// Class name
		lines = append(lines, string(vertical)+centerPad(class.Label, boxWidth)+string(vertical))

		// Divider after header
		lines = append(lines, string(teeRight)+strings.Repeat(string(horizontal), boxWidth)+string(teeLeft))

		// Attributes (at least one empty line if none)
		if len(class.Attributes) == 0 {
			lines = append(lines, string(vertical)+strings.Repeat(" ", boxWidth)+string(vertical))
		} else {
			for _, attr := range class.Attributes {
				memberLine := formatClassMember(attr)
				lines = append(lines, string(vertical)+" "+leftPad(memberLine, boxWidth-2)+string(vertical))
			}
		}

		// Divider between attributes and methods
		lines = append(lines, string(teeRight)+strings.Repeat(string(horizontal), boxWidth)+string(teeLeft))

		// Methods (at least one empty line if none)
		if len(class.Methods) == 0 {
			lines = append(lines, string(vertical)+strings.Repeat(" ", boxWidth)+string(vertical))
		} else {
			for _, method := range class.Methods {
				memberLine := formatClassMember(method) + "()"
				lines = append(lines, string(vertical)+" "+leftPad(memberLine, boxWidth-2)+string(vertical))
			}
		}

		// Bottom border
		lines = append(lines, string(bottomLeft)+strings.Repeat(string(horizontal), boxWidth)+string(bottomRight))

		boxes[i] = &classBox{
			class: class,
			width: boxWidth + 2, // Include border characters
			lines: lines,
		}
	}

	// Simple vertical layout: stack classes with relationships indicated
	// For now, just stack them vertically
	var result []string

	for i, box := range boxes {
		result = append(result, box.lines...)

		// Add relationship connector if not last class
		if i < len(boxes)-1 {
			// Check if there's a relationship to next class
			hasRel := false
			for _, rel := range diagram.Relationships {
				if rel.From == box.class.ID || rel.To == box.class.ID {
					hasRel = true
					break
				}
			}
			if hasRel {
				// Add connector
				centerX := (box.width) / 2
				if useAscii {
					result = append(result, strings.Repeat(" ", centerX)+"|")
					result = append(result, strings.Repeat(" ", centerX)+"v")
				} else {
					result = append(result, strings.Repeat(" ", centerX)+"│")
					result = append(result, strings.Repeat(" ", centerX)+"▼")
				}
			}
			result = append(result, "") // Empty line between classes
		}
	}

	return strings.Join(result, "\n") + "\n"
}

// formatClassMember formats a class member as string.
func formatClassMember(member *types.ClassMember) string {
	result := string(member.Visibility) + member.Name
	if member.Type != "" {
		result += ": " + member.Type
	}
	return result
}

// centerPad centers text in a given width.
func centerPad(text string, width int) string {
	if len(text) >= width {
		return text
	}
	left := (width - len(text)) / 2
	right := width - len(text) - left
	return strings.Repeat(" ", left) + text + strings.Repeat(" ", right)
}

// leftPad left-aligns text in a given width.
func leftPad(text string, width int) string {
	if len(text) >= width {
		return text
	}
	return text + strings.Repeat(" ", width-len(text))
}
