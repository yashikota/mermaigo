package parser

import (
	"testing"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

func TestParseClassDiagram_BasicClass(t *testing.T) {
	tests := []struct {
		name        string
		input       []string
		wantClasses int
		wantID      string
		wantLabel   string
	}{
		{
			name:        "standalone class",
			input:       []string{"classDiagram", "class Animal"},
			wantClasses: 1,
			wantID:      "Animal",
			wantLabel:   "Animal",
		},
		{
			name:        "class with block",
			input:       []string{"classDiagram", "class Animal {", "}"},
			wantClasses: 1,
			wantID:      "Animal",
			wantLabel:   "Animal",
		},
		{
			name:        "class with generic",
			input:       []string{"classDiagram", "class List~T~ {", "}"},
			wantClasses: 1,
			wantID:      "List",
			wantLabel:   "List<T>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagram := ParseClassDiagram(tt.input)

			if len(diagram.Classes) != tt.wantClasses {
				t.Errorf("len(Classes) = %d, want %d", len(diagram.Classes), tt.wantClasses)
			}

			if len(diagram.Classes) > 0 {
				class := diagram.Classes[0]
				if class.ID != tt.wantID {
					t.Errorf("ID = %q, want %q", class.ID, tt.wantID)
				}
				if class.Label != tt.wantLabel {
					t.Errorf("Label = %q, want %q", class.Label, tt.wantLabel)
				}
			}
		})
	}
}

func TestParseClassDiagram_ClassMembers(t *testing.T) {
	input := []string{
		"classDiagram",
		"class Animal {",
		"+String name",
		"-int age",
		"#String id",
		"~String internal",
		"}",
	}

	diagram := ParseClassDiagram(input)

	if len(diagram.Classes) != 1 {
		t.Fatalf("len(Classes) = %d, want 1", len(diagram.Classes))
	}

	class := diagram.Classes[0]
	if len(class.Attributes) != 4 {
		t.Errorf("len(Attributes) = %d, want 4", len(class.Attributes))
	}

	expected := []struct {
		visibility types.ClassVisibility
		name       string
		typeStr    string
	}{
		{types.ClassVisibilityPublic, "name", "String"},
		{types.ClassVisibilityPrivate, "age", "int"},
		{types.ClassVisibilityProtected, "id", "String"},
		{types.ClassVisibilityPackage, "internal", "String"},
	}

	for i, exp := range expected {
		if i >= len(class.Attributes) {
			break
		}
		attr := class.Attributes[i]
		if attr.Visibility != exp.visibility {
			t.Errorf("Attributes[%d].Visibility = %v, want %v", i, attr.Visibility, exp.visibility)
		}
		if attr.Name != exp.name {
			t.Errorf("Attributes[%d].Name = %q, want %q", i, attr.Name, exp.name)
		}
		if attr.Type != exp.typeStr {
			t.Errorf("Attributes[%d].Type = %q, want %q", i, attr.Type, exp.typeStr)
		}
	}
}

func TestParseClassDiagram_Methods(t *testing.T) {
	input := []string{
		"classDiagram",
		"class Animal {",
		"+eat() void",
		"-sleep()",
		"#run(int speed) bool",
		"}",
	}

	diagram := ParseClassDiagram(input)

	if len(diagram.Classes) != 1 {
		t.Fatalf("len(Classes) = %d, want 1", len(diagram.Classes))
	}

	class := diagram.Classes[0]
	if len(class.Methods) != 3 {
		t.Errorf("len(Methods) = %d, want 3", len(class.Methods))
	}

	expected := []struct {
		visibility types.ClassVisibility
		name       string
		typeStr    string
	}{
		{types.ClassVisibilityPublic, "eat", "void"},
		{types.ClassVisibilityPrivate, "sleep", ""},
		{types.ClassVisibilityProtected, "run", "bool"},
	}

	for i, exp := range expected {
		if i >= len(class.Methods) {
			break
		}
		method := class.Methods[i]
		if method.Visibility != exp.visibility {
			t.Errorf("Methods[%d].Visibility = %v, want %v", i, method.Visibility, exp.visibility)
		}
		if method.Name != exp.name {
			t.Errorf("Methods[%d].Name = %q, want %q", i, method.Name, exp.name)
		}
		if method.Type != exp.typeStr {
			t.Errorf("Methods[%d].Type = %q, want %q", i, method.Type, exp.typeStr)
		}
	}
}

func TestParseClassDiagram_Annotations(t *testing.T) {
	tests := []struct {
		name           string
		input          []string
		wantAnnotation string
	}{
		{
			name: "interface annotation",
			input: []string{
				"classDiagram",
				"class IAnimal {",
				"<<interface>>",
				"}",
			},
			wantAnnotation: "interface",
		},
		{
			name: "abstract annotation",
			input: []string{
				"classDiagram",
				"class AbstractClass {",
				"<<abstract>>",
				"}",
			},
			wantAnnotation: "abstract",
		},
		{
			name: "service annotation",
			input: []string{
				"classDiagram",
				"class MyService {",
				"<<service>>",
				"}",
			},
			wantAnnotation: "service",
		},
		{
			name: "enumeration annotation",
			input: []string{
				"classDiagram",
				"class Status {",
				"<<enumeration>>",
				"}",
			},
			wantAnnotation: "enumeration",
		},
		{
			name:           "inline annotation",
			input:          []string{"classDiagram", "class IAnimal { <<interface>> }"},
			wantAnnotation: "interface",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagram := ParseClassDiagram(tt.input)

			if len(diagram.Classes) != 1 {
				t.Fatalf("len(Classes) = %d, want 1", len(diagram.Classes))
			}

			class := diagram.Classes[0]
			if class.Annotation != tt.wantAnnotation {
				t.Errorf("Annotation = %q, want %q", class.Annotation, tt.wantAnnotation)
			}
		})
	}
}

func TestParseClassDiagram_Relationships(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		wantFrom string
		wantTo   string
		wantType types.ClassRelationType
	}{
		{
			name:     "inheritance",
			input:    []string{"classDiagram", "Animal <|-- Dog"},
			wantFrom: "Animal",
			wantTo:   "Dog",
			wantType: types.ClassRelationInheritance,
		},
		{
			name:     "composition",
			input:    []string{"classDiagram", "Car *-- Engine"},
			wantFrom: "Car",
			wantTo:   "Engine",
			wantType: types.ClassRelationComposition,
		},
		{
			name:     "aggregation",
			input:    []string{"classDiagram", "Department o-- Employee"},
			wantFrom: "Department",
			wantTo:   "Employee",
			wantType: types.ClassRelationAggregation,
		},
		{
			name:     "association",
			input:    []string{"classDiagram", "Customer --> Order"},
			wantFrom: "Customer",
			wantTo:   "Order",
			wantType: types.ClassRelationAssociation,
		},
		{
			name:     "dependency",
			input:    []string{"classDiagram", "Service ..> Repository"},
			wantFrom: "Service",
			wantTo:   "Repository",
			wantType: types.ClassRelationDependency,
		},
		{
			name:     "realization",
			input:    []string{"classDiagram", "MyClass ..|> Interface"},
			wantFrom: "MyClass",
			wantTo:   "Interface",
			wantType: types.ClassRelationRealization,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagram := ParseClassDiagram(tt.input)

			if len(diagram.Relationships) != 1 {
				t.Fatalf("len(Relationships) = %d, want 1", len(diagram.Relationships))
			}

			rel := diagram.Relationships[0]
			if rel.From != tt.wantFrom {
				t.Errorf("From = %q, want %q", rel.From, tt.wantFrom)
			}
			if rel.To != tt.wantTo {
				t.Errorf("To = %q, want %q", rel.To, tt.wantTo)
			}
			if rel.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", rel.Type, tt.wantType)
			}
		})
	}
}

func TestParseClassDiagram_RelationshipWithLabel(t *testing.T) {
	input := []string{"classDiagram", "Customer --> Order : places"}

	diagram := ParseClassDiagram(input)

	if len(diagram.Relationships) != 1 {
		t.Fatalf("len(Relationships) = %d, want 1", len(diagram.Relationships))
	}

	rel := diagram.Relationships[0]
	if rel.Label != "places" {
		t.Errorf("Label = %q, want 'places'", rel.Label)
	}
}

func TestParseClassDiagram_Cardinality(t *testing.T) {
	input := []string{"classDiagram", `Customer "1" --> "*" Order : places`}

	diagram := ParseClassDiagram(input)

	if len(diagram.Relationships) != 1 {
		t.Fatalf("len(Relationships) = %d, want 1", len(diagram.Relationships))
	}

	rel := diagram.Relationships[0]
	if rel.FromCardinality != "1" {
		t.Errorf("FromCardinality = %q, want '1'", rel.FromCardinality)
	}
	if rel.ToCardinality != "*" {
		t.Errorf("ToCardinality = %q, want '*'", rel.ToCardinality)
	}
}

func TestParseClassDiagram_InlineAttribute(t *testing.T) {
	input := []string{"classDiagram", "class Animal", "Animal : +String name"}

	diagram := ParseClassDiagram(input)

	if len(diagram.Classes) != 1 {
		t.Fatalf("len(Classes) = %d, want 1", len(diagram.Classes))
	}

	class := diagram.Classes[0]
	if len(class.Attributes) != 1 {
		t.Errorf("len(Attributes) = %d, want 1", len(class.Attributes))
	}

	if len(class.Attributes) > 0 {
		attr := class.Attributes[0]
		if attr.Visibility != types.ClassVisibilityPublic {
			t.Errorf("Visibility = %v, want %v", attr.Visibility, types.ClassVisibilityPublic)
		}
		if attr.Name != "name" {
			t.Errorf("Name = %q, want 'name'", attr.Name)
		}
		if attr.Type != "String" {
			t.Errorf("Type = %q, want 'String'", attr.Type)
		}
	}
}

func TestParseClassDiagram_Namespace(t *testing.T) {
	input := []string{
		"classDiagram",
		"namespace MyNamespace {",
		"class ClassA {",
		"}",
		"class ClassB {",
		"}",
		"}",
	}

	diagram := ParseClassDiagram(input)

	if len(diagram.Namespaces) != 1 {
		t.Fatalf("len(Namespaces) = %d, want 1", len(diagram.Namespaces))
	}

	ns := diagram.Namespaces[0]
	if ns.Name != "MyNamespace" {
		t.Errorf("Name = %q, want 'MyNamespace'", ns.Name)
	}
	if len(ns.ClassIDs) != 2 {
		t.Errorf("len(ClassIDs) = %d, want 2", len(ns.ClassIDs))
	}
}

func TestParseClassDiagram_AutoCreateClasses(t *testing.T) {
	// Classes referenced in relationships should be auto-created
	input := []string{"classDiagram", "Animal <|-- Dog", "Dog *-- Tail"}

	diagram := ParseClassDiagram(input)

	if len(diagram.Classes) != 3 {
		t.Errorf("len(Classes) = %d, want 3 (Animal, Dog, Tail should be auto-created)", len(diagram.Classes))
	}

	// Check that all classes exist
	classIDs := make(map[string]bool)
	for _, class := range diagram.Classes {
		classIDs[class.ID] = true
	}

	for _, expected := range []string{"Animal", "Dog", "Tail"} {
		if !classIDs[expected] {
			t.Errorf("Class %q not found (should be auto-created)", expected)
		}
	}
}

func TestParseClassDiagram_MarkerPosition(t *testing.T) {
	tests := []struct {
		name       string
		input      []string
		wantMarker types.MarkerPosition
	}{
		{
			name:       "inheritance marker at from",
			input:      []string{"classDiagram", "Animal <|-- Dog"},
			wantMarker: types.MarkerAtFrom,
		},
		{
			name:       "composition marker at from",
			input:      []string{"classDiagram", "Car *-- Engine"},
			wantMarker: types.MarkerAtFrom,
		},
		{
			name:       "composition marker at to",
			input:      []string{"classDiagram", "Car --* Engine"},
			wantMarker: types.MarkerAtTo,
		},
		{
			name:       "aggregation marker at from",
			input:      []string{"classDiagram", "Dept o-- Emp"},
			wantMarker: types.MarkerAtFrom,
		},
		{
			name:       "aggregation marker at to",
			input:      []string{"classDiagram", "Dept --o Emp"},
			wantMarker: types.MarkerAtTo,
		},
		{
			name:       "association marker at to",
			input:      []string{"classDiagram", "A --> B"},
			wantMarker: types.MarkerAtTo,
		},
		{
			name:       "dependency marker at to",
			input:      []string{"classDiagram", "A ..> B"},
			wantMarker: types.MarkerAtTo,
		},
		{
			name:       "realization marker at to",
			input:      []string{"classDiagram", "A ..|> B"},
			wantMarker: types.MarkerAtTo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagram := ParseClassDiagram(tt.input)

			if len(diagram.Relationships) != 1 {
				t.Fatalf("len(Relationships) = %d, want 1", len(diagram.Relationships))
			}

			rel := diagram.Relationships[0]
			if rel.MarkerAt != tt.wantMarker {
				t.Errorf("MarkerAt = %v, want %v", rel.MarkerAt, tt.wantMarker)
			}
		})
	}
}

func TestParseClassDiagram_MultipleClasses(t *testing.T) {
	input := []string{
		"classDiagram",
		"class Animal {",
		"+String name",
		"}",
		"class Dog {",
		"+String breed",
		"}",
		"Animal <|-- Dog",
	}

	diagram := ParseClassDiagram(input)

	if len(diagram.Classes) != 2 {
		t.Errorf("len(Classes) = %d, want 2", len(diagram.Classes))
	}

	if len(diagram.Relationships) != 1 {
		t.Errorf("len(Relationships) = %d, want 1", len(diagram.Relationships))
	}
}

func TestParseClassDiagram_EmptyDiagram(t *testing.T) {
	input := []string{"classDiagram"}
	diagram := ParseClassDiagram(input)

	if len(diagram.Classes) != 0 {
		t.Errorf("len(Classes) = %d, want 0", len(diagram.Classes))
	}
	if len(diagram.Relationships) != 0 {
		t.Errorf("len(Relationships) = %d, want 0", len(diagram.Relationships))
	}
	if len(diagram.Namespaces) != 0 {
		t.Errorf("len(Namespaces) = %d, want 0", len(diagram.Namespaces))
	}
}

func TestParseClassDiagram_StaticAndAbstractMembers(t *testing.T) {
	input := []string{
		"classDiagram",
		"class MyClass {",
		"+staticMethod()$ void",
		"+abstractMethod()* void",
		"+staticAttribute$ String",
		"}",
	}

	diagram := ParseClassDiagram(input)

	if len(diagram.Classes) != 1 {
		t.Fatalf("len(Classes) = %d, want 1", len(diagram.Classes))
	}

	class := diagram.Classes[0]

	// Check static method
	if len(class.Methods) < 2 {
		t.Fatalf("len(Methods) = %d, want >= 2", len(class.Methods))
	}

	staticMethod := class.Methods[0]
	if !staticMethod.IsStatic {
		t.Errorf("staticMethod.IsStatic = %v, want true", staticMethod.IsStatic)
	}

	abstractMethod := class.Methods[1]
	if !abstractMethod.IsAbstract {
		t.Errorf("abstractMethod.IsAbstract = %v, want true", abstractMethod.IsAbstract)
	}
}
