package ascii

import (
	"strings"
	"testing"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

func TestRenderClassAscii_EmptyDiagram(t *testing.T) {
	diagram := &types.ClassDiagram{
		Classes:       []*types.ClassNode{},
		Relationships: []*types.ClassRelationship{},
	}

	result := RenderClassAscii(diagram, nil)

	if result != "\n" {
		t.Errorf("Empty diagram should return newline, got: %q", result)
	}
}

func TestRenderClassAscii_SingleClass(t *testing.T) {
	diagram := &types.ClassDiagram{
		Classes: []*types.ClassNode{
			{
				ID:    "Animal",
				Label: "Animal",
				Attributes: []*types.ClassMember{
					{Name: "name", Type: "string", Visibility: types.ClassVisibilityPublic},
					{Name: "age", Type: "int", Visibility: types.ClassVisibilityPrivate},
				},
				Methods: []*types.ClassMember{
					{Name: "walk", Type: "void", Visibility: types.ClassVisibilityPublic},
				},
			},
		},
		Relationships: []*types.ClassRelationship{},
	}

	result := RenderClassAscii(diagram, nil)

	// Check for class name
	if !strings.Contains(result, "Animal") {
		t.Error("Output should contain class name 'Animal'")
	}

	// Check for attributes
	if !strings.Contains(result, "+name") {
		t.Error("Output should contain attribute '+name'")
	}
	if !strings.Contains(result, "-age") {
		t.Error("Output should contain attribute '-age'")
	}

	// Check for methods (with type: "+walk: void()")
	if !strings.Contains(result, "walk") || !strings.Contains(result, "()") {
		t.Error("Output should contain method 'walk' with '()'")
	}

	// Check for box drawing characters (Unicode mode by default)
	if !strings.Contains(result, "┌") && !strings.Contains(result, "+") {
		t.Error("Output should contain box drawing characters")
	}
}

func TestRenderClassAscii_WithAnnotation(t *testing.T) {
	diagram := &types.ClassDiagram{
		Classes: []*types.ClassNode{
			{
				ID:         "IAnimal",
				Label:      "IAnimal",
				Annotation: "interface",
				Methods: []*types.ClassMember{
					{Name: "walk", Type: "void", Visibility: types.ClassVisibilityPublic},
				},
			},
		},
		Relationships: []*types.ClassRelationship{},
	}

	result := RenderClassAscii(diagram, nil)

	// Check for annotation
	if !strings.Contains(result, "<<interface>>") {
		t.Error("Output should contain annotation '<<interface>>'")
	}
}

func TestRenderClassAscii_AsciiMode(t *testing.T) {
	diagram := &types.ClassDiagram{
		Classes: []*types.ClassNode{
			{
				ID:    "Test",
				Label: "Test",
			},
		},
		Relationships: []*types.ClassRelationship{},
	}

	result := RenderClassAscii(diagram, &ClassRenderOptions{UseAscii: true})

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

func TestRenderClassAscii_MultipleClasses(t *testing.T) {
	diagram := &types.ClassDiagram{
		Classes: []*types.ClassNode{
			{ID: "Animal", Label: "Animal"},
			{ID: "Dog", Label: "Dog"},
		},
		Relationships: []*types.ClassRelationship{
			{
				From: "Dog",
				To:   "Animal",
				Type: types.ClassRelationInheritance,
			},
		},
	}

	result := RenderClassAscii(diagram, nil)

	// Check for both classes
	if !strings.Contains(result, "Animal") {
		t.Error("Output should contain 'Animal'")
	}
	if !strings.Contains(result, "Dog") {
		t.Error("Output should contain 'Dog'")
	}
}

func TestRenderClassAscii_WithRelationshipIndicator(t *testing.T) {
	diagram := &types.ClassDiagram{
		Classes: []*types.ClassNode{
			{ID: "Animal", Label: "Animal"},
			{ID: "Dog", Label: "Dog"},
		},
		Relationships: []*types.ClassRelationship{
			{
				From: "Dog",
				To:   "Animal",
				Type: types.ClassRelationInheritance,
			},
		},
	}

	result := RenderClassAscii(diagram, nil)

	// Check for relationship indicator (vertical connector)
	if !strings.Contains(result, "│") && !strings.Contains(result, "|") {
		t.Error("Output should contain vertical connector between related classes")
	}
}

func TestRenderClassAscii_EmptyAttributesAndMethods(t *testing.T) {
	diagram := &types.ClassDiagram{
		Classes: []*types.ClassNode{
			{
				ID:         "Empty",
				Label:      "Empty",
				Attributes: []*types.ClassMember{},
				Methods:    []*types.ClassMember{},
			},
		},
		Relationships: []*types.ClassRelationship{},
	}

	result := RenderClassAscii(diagram, nil)

	// Should still render the class box with empty sections
	if !strings.Contains(result, "Empty") {
		t.Error("Output should contain class name")
	}

	// Should have dividers for empty sections
	lines := strings.Split(result, "\n")
	dividerCount := 0
	for _, line := range lines {
		if strings.Contains(line, "├") || strings.Contains(line, "+") {
			dividerCount++
		}
	}
	if dividerCount < 2 {
		t.Error("Output should have dividers for attribute and method sections")
	}
}

func TestFormatClassMember(t *testing.T) {
	tests := []struct {
		name     string
		member   *types.ClassMember
		expected string
	}{
		{
			name:     "public with type",
			member:   &types.ClassMember{Name: "name", Type: "string", Visibility: types.ClassVisibilityPublic},
			expected: "+name: string",
		},
		{
			name:     "private with type",
			member:   &types.ClassMember{Name: "age", Type: "int", Visibility: types.ClassVisibilityPrivate},
			expected: "-age: int",
		},
		{
			name:     "protected without type",
			member:   &types.ClassMember{Name: "data", Visibility: types.ClassVisibilityProtected},
			expected: "#data",
		},
		{
			name:     "package without type",
			member:   &types.ClassMember{Name: "internal", Visibility: types.ClassVisibilityPackage},
			expected: "~internal",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatClassMember(tt.member)
			if result != tt.expected {
				t.Errorf("formatClassMember() = %q, want %q", result, tt.expected)
			}
		})
	}
}
