package parser

import (
	"regexp"
	"strings"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// ============================================================================
// Class diagram parser
//
// Parses Mermaid classDiagram syntax into a ClassDiagram structure.
//
// Supported syntax:
//   class Animal { +String name; +eat() void }
//   class Shape { <<abstract>> }
//   Animal <|-- Dog           (inheritance)
//   Car *-- Engine            (composition)
//   Car o-- Wheel             (aggregation)
//   A --> B                   (association)
//   A ..> B                   (dependency)
//   A ..|> B                  (realization)
//   A "1" --> "*" B : label   (with cardinality + label)
//   Animal : +String name     (inline attribute)
//   namespace MyNamespace { class A { } }
// ============================================================================

// Regular expressions for class diagram parsing
var (
	namespaceStartRe    = regexp.MustCompile(`^namespace\s+(\S+)\s*\{$`)
	classBlockStartRe   = regexp.MustCompile(`^class\s+(\S+?)(?:\s*~(\w+)~)?\s*\{$`)
	classOnlyRe         = regexp.MustCompile(`^class\s+(\S+?)(?:\s*~(\w+)~)?\s*$`)
	inlineAnnotRe       = regexp.MustCompile(`^class\s+(\S+?)\s*\{\s*<<(\w+)>>\s*\}$`)
	annotationRe        = regexp.MustCompile(`^<<(\w+)>>$`)
	inlineAttrRe        = regexp.MustCompile(`^(\S+?)\s*:\s*(.+)$`)
	classRelationshipRe = regexp.MustCompile(`^(\S+?)\s+(?:"([^"]*?)"\s+)?(<\|--|<\|\.\.|\*--|o--|-->|--\*|--o|--|\.\.>|\.\.\|>|--)\s+(?:"([^"]*?)"\s+)?(\S+?)(?:\s*:\s*(.+))?$`)
	memberMethodRe      = regexp.MustCompile(`^(.+?)\(([^)]*)\)(?:\s*(.+))?$`)
)

// ParseClassDiagram parses a Mermaid class diagram.
// Expects the first line to be "classDiagram".
func ParseClassDiagram(lines []string) *types.ClassDiagram {
	diagram := &types.ClassDiagram{
		Classes:       make([]*types.ClassNode, 0),
		Relationships: make([]*types.ClassRelationship, 0),
		Namespaces:    make([]*types.ClassNamespace, 0),
	}

	// Track classes by ID for deduplication
	classMap := make(map[string]*types.ClassNode)
	// Track namespace nesting
	var currentNamespace *types.ClassNamespace
	// Track class body parsing
	var currentClass *types.ClassNode
	braceDepth := 0

	for i := 1; i < len(lines); i++ {
		line := lines[i]

		// --- Inside a class body block ---
		if currentClass != nil && braceDepth > 0 {
			if line == "}" {
				braceDepth--
				if braceDepth == 0 {
					currentClass = nil
				}
				continue
			}

			// Check for annotation like <<interface>>
			if m := annotationRe.FindStringSubmatch(line); m != nil {
				currentClass.Annotation = m[1]
				continue
			}

			// Parse member: visibility, name, type, optional parens for method
			member, isMethod := parseMember(line)
			if member != nil {
				if isMethod {
					currentClass.Methods = append(currentClass.Methods, member)
				} else {
					currentClass.Attributes = append(currentClass.Attributes, member)
				}
			}
			continue
		}

		// --- Namespace block start ---
		if m := namespaceStartRe.FindStringSubmatch(line); m != nil {
			currentNamespace = &types.ClassNamespace{
				Name:     m[1],
				ClassIDs: make([]string, 0),
			}
			continue
		}

		// --- Namespace end ---
		if line == "}" && currentNamespace != nil {
			diagram.Namespaces = append(diagram.Namespaces, currentNamespace)
			currentNamespace = nil
			continue
		}

		// --- Class block start: `class ClassName {` or `class ClassName~Generic~ {` ---
		if m := classBlockStartRe.FindStringSubmatch(line); m != nil {
			id := m[1]
			generic := ""
			if len(m) > 2 {
				generic = m[2]
			}
			cls := ensureClass(classMap, id)
			if generic != "" {
				cls.Label = id + "<" + generic + ">"
			}
			currentClass = cls
			braceDepth = 1
			if currentNamespace != nil {
				currentNamespace.ClassIDs = append(currentNamespace.ClassIDs, id)
			}
			continue
		}

		// --- Standalone class declaration (no body): `class ClassName` ---
		if m := classOnlyRe.FindStringSubmatch(line); m != nil {
			id := m[1]
			generic := ""
			if len(m) > 2 {
				generic = m[2]
			}
			cls := ensureClass(classMap, id)
			if generic != "" {
				cls.Label = id + "<" + generic + ">"
			}
			if currentNamespace != nil {
				currentNamespace.ClassIDs = append(currentNamespace.ClassIDs, id)
			}
			continue
		}

		// --- Inline annotation: `class ClassName { <<interface>> }` (single line) ---
		if m := inlineAnnotRe.FindStringSubmatch(line); m != nil {
			cls := ensureClass(classMap, m[1])
			cls.Annotation = m[2]
			continue
		}

		// --- Inline attribute: `ClassName : +String name` ---
		if m := inlineAttrRe.FindStringSubmatch(line); m != nil {
			rest := m[2]
			// Make sure this isn't a relationship line (those have arrows)
			if !strings.Contains(rest, "<|--") && !strings.Contains(rest, "*--") &&
				!strings.Contains(rest, "o--") && !strings.Contains(rest, "-->") &&
				!strings.Contains(rest, "..>") && !strings.Contains(rest, "..|>") {
				cls := ensureClass(classMap, m[1])
				member, isMethod := parseMember(rest)
				if member != nil {
					if isMethod {
						cls.Methods = append(cls.Methods, member)
					} else {
						cls.Attributes = append(cls.Attributes, member)
					}
				}
				continue
			}
		}

		// --- Relationship ---
		if rel := parseClassRelationship(line); rel != nil {
			// Ensure both classes exist
			ensureClass(classMap, rel.From)
			ensureClass(classMap, rel.To)
			diagram.Relationships = append(diagram.Relationships, rel)
			continue
		}
	}

	// Collect all classes from the map
	for _, cls := range classMap {
		diagram.Classes = append(diagram.Classes, cls)
	}

	return diagram
}

// ensureClass ensures a class exists in the map, creating a default if needed.
func ensureClass(classMap map[string]*types.ClassNode, id string) *types.ClassNode {
	if cls, ok := classMap[id]; ok {
		return cls
	}
	cls := &types.ClassNode{
		ID:         id,
		Label:      id,
		Attributes: make([]*types.ClassMember, 0),
		Methods:    make([]*types.ClassMember, 0),
	}
	classMap[id] = cls
	return cls
}

// parseMember parses a class member line (attribute or method).
func parseMember(line string) (*types.ClassMember, bool) {
	trimmed := strings.TrimSuffix(strings.TrimSpace(line), ";")
	if trimmed == "" {
		return nil, false
	}

	// Extract visibility prefix
	var visibility types.ClassVisibility
	rest := trimmed
	if len(rest) > 0 && (rest[0] == '+' || rest[0] == '-' || rest[0] == '#' || rest[0] == '~') {
		visibility = types.ClassVisibility(string(rest[0]))
		rest = strings.TrimSpace(rest[1:])
	}

	// Check if it's a method (has parentheses)
	if m := memberMethodRe.FindStringSubmatch(rest); m != nil {
		name := strings.TrimSpace(m[1])
		memberType := ""
		if len(m) > 3 {
			memberType = strings.TrimSpace(m[3])
		}

		// Check for static ($) or abstract (*) markers
		isStatic := strings.HasSuffix(name, "$") || strings.Contains(rest, "$")
		isAbstract := strings.HasSuffix(name, "*") || strings.Contains(rest, "*")
		name = strings.TrimSuffix(strings.TrimSuffix(name, "$"), "*")

		return &types.ClassMember{
			Visibility: visibility,
			Name:       name,
			Type:       memberType,
			IsStatic:   isStatic,
			IsAbstract: isAbstract,
		}, true
	}

	// It's an attribute: [Type] name or name Type
	parts := strings.Fields(rest)
	var name, memberType string

	if len(parts) >= 2 {
		// "Type name" pattern
		memberType = parts[0]
		name = strings.Join(parts[1:], " ")
	} else if len(parts) == 1 {
		name = parts[0]
	} else {
		name = rest
	}

	isStatic := strings.HasSuffix(name, "$")
	isAbstract := strings.HasSuffix(name, "*")
	name = strings.TrimSuffix(strings.TrimSuffix(name, "$"), "*")

	return &types.ClassMember{
		Visibility: visibility,
		Name:       name,
		Type:       memberType,
		IsStatic:   isStatic,
		IsAbstract: isAbstract,
	}, false
}

// parseClassRelationship parses a relationship line into a ClassRelationship.
func parseClassRelationship(line string) *types.ClassRelationship {
	m := classRelationshipRe.FindStringSubmatch(line)
	if m == nil {
		return nil
	}

	from := m[1]
	fromCardinality := m[2]
	arrow := strings.TrimSpace(m[3])
	toCardinality := m[4]
	to := m[5]
	label := ""
	if len(m) > 6 {
		label = strings.TrimSpace(m[6])
	}

	relType, markerAt := parseArrow(arrow)
	if relType == "" {
		return nil
	}

	return &types.ClassRelationship{
		From:            from,
		To:              to,
		Type:            relType,
		MarkerAt:        markerAt,
		Label:           label,
		FromCardinality: fromCardinality,
		ToCardinality:   toCardinality,
	}
}

// parseArrow maps arrow syntax to relationship type and marker placement side.
func parseArrow(arrow string) (types.ClassRelationType, types.MarkerPosition) {
	switch arrow {
	case "<|--":
		return types.ClassRelationInheritance, types.MarkerAtFrom
	case "<|..":
		return types.ClassRelationRealization, types.MarkerAtFrom
	case "*--":
		return types.ClassRelationComposition, types.MarkerAtFrom
	case "--*":
		return types.ClassRelationComposition, types.MarkerAtTo
	case "o--":
		return types.ClassRelationAggregation, types.MarkerAtFrom
	case "--o":
		return types.ClassRelationAggregation, types.MarkerAtTo
	case "-->":
		return types.ClassRelationAssociation, types.MarkerAtTo
	case "..>":
		return types.ClassRelationDependency, types.MarkerAtTo
	case "..|>":
		return types.ClassRelationRealization, types.MarkerAtTo
	case "--":
		return types.ClassRelationAssociation, types.MarkerAtTo
	default:
		return "", ""
	}
}
