package parser

import (
	"regexp"
	"sort"
	"strings"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// ============================================================================
// ER diagram parser
//
// Parses Mermaid erDiagram syntax into an ErDiagram structure.
//
// Supported syntax:
//   CUSTOMER ||--o{ ORDER : places
//   CUSTOMER {
//     string name PK
//     int age
//     string email UK "user email"
//   }
//
// Cardinality notation:
//   ||  exactly one
//   o|  zero or one (also |o)
//   }|  one or more (also |{)
//   o{  zero or more (also {o)
//
// Line style:
//   --  identifying (solid line)
//   ..  non-identifying (dashed line)
// ============================================================================

// Regular expressions for ER diagram parsing
var (
	erEntityBlockRe    = regexp.MustCompile(`^(\S+)\s*\{$`)
	erAttributeRe      = regexp.MustCompile(`^(\S+)\s+(\S+)(?:\s+(.+))?$`)
	erRelationshipRe   = regexp.MustCompile(`^(\S+)\s+([|o}{]+(?:--|\.\.)[|o}{]+)\s+(\S+)\s*:\s*(.+)$`)
	erCardinalityRe    = regexp.MustCompile(`^([|o}{]+)(--|\.\.?)([|o}{]+)$`)
	erCommentRe        = regexp.MustCompile(`"([^"]*)"`)
)

// ParseErDiagram parses a Mermaid ER diagram.
// Expects the first line to be "erDiagram".
func ParseErDiagram(lines []string) *types.ErDiagram {
	diagram := &types.ErDiagram{
		Entities:      make([]*types.ErEntity, 0),
		Relationships: make([]*types.ErRelationship, 0),
	}

	// Track entities by ID for deduplication
	entityMap := make(map[string]*types.ErEntity)
	// Track entity body parsing
	var currentEntity *types.ErEntity

	for i := 1; i < len(lines); i++ {
		line := lines[i]

		// --- Inside entity body ---
		if currentEntity != nil {
			if line == "}" {
				currentEntity = nil
				continue
			}

			// Attribute line: type name [PK|FK|UK] ["comment"]
			attr := parseErAttribute(line)
			if attr != nil {
				currentEntity.Attributes = append(currentEntity.Attributes, attr)
			}
			continue
		}

		// --- Entity block start: `ENTITY_NAME {` ---
		if m := erEntityBlockRe.FindStringSubmatch(line); m != nil {
			id := m[1]
			entity := ensureErEntity(entityMap, id)
			currentEntity = entity
			continue
		}

		// --- Relationship: `ENTITY1 cardinality1--cardinality2 ENTITY2 : label` ---
		rel := parseErRelationshipLine(line)
		if rel != nil {
			// Ensure both entities exist
			ensureErEntity(entityMap, rel.Entity1)
			ensureErEntity(entityMap, rel.Entity2)
			diagram.Relationships = append(diagram.Relationships, rel)
			continue
		}
	}

	// Collect all entities from the map
	for _, entity := range entityMap {
		diagram.Entities = append(diagram.Entities, entity)
	}

	return diagram
}

// ensureErEntity ensures an entity exists in the map.
func ensureErEntity(entityMap map[string]*types.ErEntity, id string) *types.ErEntity {
	if entity, ok := entityMap[id]; ok {
		return entity
	}
	entity := &types.ErEntity{
		ID:         id,
		Label:      id,
		Attributes: make([]*types.ErAttribute, 0),
	}
	entityMap[id] = entity
	return entity
}

// parseErAttribute parses an attribute line inside an entity block.
func parseErAttribute(line string) *types.ErAttribute {
	// Format: type name [PK|FK|UK [...]] ["comment"]
	m := erAttributeRe.FindStringSubmatch(line)
	if m == nil {
		return nil
	}

	attrType := m[1]
	attrName := m[2]
	rest := ""
	if len(m) > 3 {
		rest = strings.TrimSpace(m[3])
	}

	// Extract key constraints (PK, FK, UK) and optional comment
	var keys []types.ErKeyType
	var comment string

	// Extract quoted comment first
	if cm := erCommentRe.FindStringSubmatch(rest); cm != nil {
		comment = cm[1]
	}

	// Extract key constraints
	restWithoutComment := erCommentRe.ReplaceAllString(rest, "")
	restWithoutComment = strings.TrimSpace(restWithoutComment)
	for _, part := range strings.Fields(restWithoutComment) {
		upper := strings.ToUpper(part)
		switch upper {
		case "PK":
			keys = append(keys, types.ErKeyPrimary)
		case "FK":
			keys = append(keys, types.ErKeyForeign)
		case "UK":
			keys = append(keys, types.ErKeyUnique)
		}
	}

	return &types.ErAttribute{
		Type:    attrType,
		Name:    attrName,
		Keys:    keys,
		Comment: comment,
	}
}

// parseErRelationshipLine parses a relationship line.
//
// Cardinality symbols on each side of the line style:
//   Left side (entity1):  ||  |o  o|  }|  |{  o{  {o
//   Line:                 --  (identifying) or  ..  (non-identifying)
//   Right side (entity2): ||  o|  |o  |{  }|  {o  o{
//
// Full pattern example: CUSTOMER ||--o{ ORDER : places
func parseErRelationshipLine(line string) *types.ErRelationship {
	// Match: ENTITY1 <cardinality_and_line> ENTITY2 : label
	m := erRelationshipRe.FindStringSubmatch(line)
	if m == nil {
		return nil
	}

	entity1 := m[1]
	cardinalityStr := m[2]
	entity2 := m[3]
	label := strings.TrimSpace(m[4])

	// Split the cardinality string into left side, line style, right side
	lm := erCardinalityRe.FindStringSubmatch(cardinalityStr)
	if lm == nil {
		return nil
	}

	leftStr := lm[1]
	lineStyle := lm[2]
	rightStr := lm[3]

	cardinality1 := parseErCardinality(leftStr)
	cardinality2 := parseErCardinality(rightStr)
	identifying := lineStyle == "--"

	if cardinality1 == "" || cardinality2 == "" {
		return nil
	}

	return &types.ErRelationship{
		Entity1:      entity1,
		Entity2:      entity2,
		Cardinality1: cardinality1,
		Cardinality2: cardinality2,
		Label:        label,
		Identifying:  identifying,
	}
}

// parseErCardinality parses a cardinality notation string into an ErCardinality type.
func parseErCardinality(str string) types.ErCardinality {
	// Normalize: sort the characters to handle both orders (e.g., |o and o|)
	chars := strings.Split(str, "")
	sort.Strings(chars)
	sorted := strings.Join(chars, "")

	switch sorted {
	case "||":
		return types.ErCardinalityOne
	case "|o":
		return types.ErCardinalityZeroOne
	case "|}":
		return types.ErCardinalityMany
	case "{|":
		return types.ErCardinalityMany
	case "{o":
		return types.ErCardinalityZeroMany
	case "o{":
		return types.ErCardinalityZeroMany
	default:
		return ""
	}
}
