package ascii

import (
	"strings"
	"testing"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

func TestRenderErAscii_EmptyDiagram(t *testing.T) {
	diagram := &types.ErDiagram{
		Entities:      []*types.ErEntity{},
		Relationships: []*types.ErRelationship{},
	}

	result := RenderErAscii(diagram, nil)

	if result != "\n" {
		t.Errorf("Empty diagram should return newline, got: %q", result)
	}
}

func TestRenderErAscii_SingleEntity(t *testing.T) {
	diagram := &types.ErDiagram{
		Entities: []*types.ErEntity{
			{
				ID:    "CUSTOMER",
				Label: "CUSTOMER",
				Attributes: []*types.ErAttribute{
					{Name: "id", Type: "string", Keys: []types.ErKeyType{types.ErKeyPrimary}},
					{Name: "name", Type: "string"},
					{Name: "email", Type: "string"},
				},
			},
		},
		Relationships: []*types.ErRelationship{},
	}

	result := RenderErAscii(diagram, nil)

	// Check for entity name
	if !strings.Contains(result, "CUSTOMER") {
		t.Error("Output should contain entity name 'CUSTOMER'")
	}

	// Check for attributes
	if !strings.Contains(result, "id") {
		t.Error("Output should contain attribute 'id'")
	}
	if !strings.Contains(result, "name") {
		t.Error("Output should contain attribute 'name'")
	}

	// Check for PK indicator
	if !strings.Contains(result, "PK") {
		t.Error("Output should contain 'PK' key indicator")
	}

	// Check for box drawing characters
	if !strings.Contains(result, "┌") && !strings.Contains(result, "+") {
		t.Error("Output should contain box drawing characters")
	}
}

func TestRenderErAscii_AsciiMode(t *testing.T) {
	diagram := &types.ErDiagram{
		Entities: []*types.ErEntity{
			{
				ID:    "TEST",
				Label: "TEST",
			},
		},
		Relationships: []*types.ErRelationship{},
	}

	result := RenderErAscii(diagram, &ErRenderOptions{UseAscii: true})

	// Check for ASCII box drawing characters
	if !strings.Contains(result, "+") {
		t.Error("ASCII mode should use '+' for corners")
	}
	if !strings.Contains(result, "-") {
		t.Error("ASCII mode should use '-' for horizontal lines")
	}
	if !strings.Contains(result, "|") {
		t.Error("ASCII mode should use '|' for vertical lines")
	}
}

func TestRenderErAscii_TwoEntitiesWithRelationship(t *testing.T) {
	diagram := &types.ErDiagram{
		Entities: []*types.ErEntity{
			{ID: "CUSTOMER", Label: "CUSTOMER"},
			{ID: "ORDER", Label: "ORDER"},
		},
		Relationships: []*types.ErRelationship{
			{
				Entity1:      "CUSTOMER",
				Entity2:      "ORDER",
				Cardinality1: types.ErCardinalityOne,
				Cardinality2: types.ErCardinalityMany,
				Label:        "places",
			},
		},
	}

	result := RenderErAscii(diagram, nil)

	// Check for both entities
	if !strings.Contains(result, "CUSTOMER") {
		t.Error("Output should contain 'CUSTOMER'")
	}
	if !strings.Contains(result, "ORDER") {
		t.Error("Output should contain 'ORDER'")
	}

	// Check for relationship label
	if !strings.Contains(result, "places") {
		t.Error("Output should contain relationship label 'places'")
	}
}

func TestRenderErAscii_VerticalLayout(t *testing.T) {
	// Three entities should use vertical layout
	diagram := &types.ErDiagram{
		Entities: []*types.ErEntity{
			{ID: "A", Label: "A"},
			{ID: "B", Label: "B"},
			{ID: "C", Label: "C"},
		},
		Relationships: []*types.ErRelationship{
			{Entity1: "A", Entity2: "B"},
		},
	}

	result := RenderErAscii(diagram, nil)

	// Check all entities present
	if !strings.Contains(result, "A") {
		t.Error("Output should contain 'A'")
	}
	if !strings.Contains(result, "B") {
		t.Error("Output should contain 'B'")
	}
	if !strings.Contains(result, "C") {
		t.Error("Output should contain 'C'")
	}
}

func TestRenderErAscii_EmptyAttributes(t *testing.T) {
	diagram := &types.ErDiagram{
		Entities: []*types.ErEntity{
			{
				ID:         "EMPTY",
				Label:      "EMPTY",
				Attributes: []*types.ErAttribute{},
			},
		},
		Relationships: []*types.ErRelationship{},
	}

	result := RenderErAscii(diagram, nil)

	// Should still render the entity box
	if !strings.Contains(result, "EMPTY") {
		t.Error("Output should contain entity name")
	}
}

func TestFormatErAttribute(t *testing.T) {
	tests := []struct {
		name     string
		attr     *types.ErAttribute
		expected string
	}{
		{
			name:     "simple attribute",
			attr:     &types.ErAttribute{Name: "name", Type: "string"},
			expected: "string name",
		},
		{
			name:     "with PK",
			attr:     &types.ErAttribute{Name: "id", Type: "int", Keys: []types.ErKeyType{types.ErKeyPrimary}},
			expected: "PK int id",
		},
		{
			name:     "with FK",
			attr:     &types.ErAttribute{Name: "customer_id", Type: "int", Keys: []types.ErKeyType{types.ErKeyForeign}},
			expected: "FK int customer_id",
		},
		{
			name:     "with multiple keys",
			attr:     &types.ErAttribute{Name: "id", Type: "int", Keys: []types.ErKeyType{types.ErKeyPrimary, types.ErKeyUnique}},
			expected: "PK UK int id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatErAttribute(tt.attr)
			if result != tt.expected {
				t.Errorf("formatErAttribute() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestCardinalityToAscii(t *testing.T) {
	tests := []struct {
		name     string
		card     types.ErCardinality
		useAscii bool
		expected string
	}{
		{
			name:     "one unicode",
			card:     types.ErCardinalityOne,
			useAscii: false,
			expected: "║",
		},
		{
			name:     "one ascii",
			card:     types.ErCardinalityOne,
			useAscii: true,
			expected: "||",
		},
		{
			name:     "zero-one unicode",
			card:     types.ErCardinalityZeroOne,
			useAscii: false,
			expected: "○│",
		},
		{
			name:     "zero-one ascii",
			card:     types.ErCardinalityZeroOne,
			useAscii: true,
			expected: "o|",
		},
		{
			name:     "many unicode",
			card:     types.ErCardinalityMany,
			useAscii: false,
			expected: "╢",
		},
		{
			name:     "many ascii",
			card:     types.ErCardinalityMany,
			useAscii: true,
			expected: "><",
		},
		{
			name:     "zero-many unicode",
			card:     types.ErCardinalityZeroMany,
			useAscii: false,
			expected: "○╢",
		},
		{
			name:     "zero-many ascii",
			card:     types.ErCardinalityZeroMany,
			useAscii: true,
			expected: "o<",
		},
		{
			name:     "unknown",
			card:     types.ErCardinality("unknown"),
			useAscii: false,
			expected: "--",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cardinalityToAscii(tt.card, tt.useAscii)
			if result != tt.expected {
				t.Errorf("cardinalityToAscii() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestBuildRelationshipLine(t *testing.T) {
	rel := &types.ErRelationship{
		Cardinality1: types.ErCardinalityOne,
		Cardinality2: types.ErCardinalityMany,
	}

	// Test Unicode mode
	result := buildRelationshipLine(rel, 10, false)
	if !strings.Contains(result, "─") {
		t.Error("Unicode mode should use '─' for line")
	}

	// Test ASCII mode
	result = buildRelationshipLine(rel, 10, true)
	if !strings.Contains(result, "-") {
		t.Error("ASCII mode should use '-' for line")
	}
}
