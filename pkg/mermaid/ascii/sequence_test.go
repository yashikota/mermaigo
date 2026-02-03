package ascii

import (
	"strings"
	"testing"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

func TestRenderSequenceAscii_BasicMessage(t *testing.T) {
	diagram := &types.SequenceDiagram{
		Actors: []*types.Actor{
			{ID: "Alice", Label: "Alice", Type: types.ActorTypeParticipant},
			{ID: "Bob", Label: "Bob", Type: types.ActorTypeParticipant},
		},
		Messages: []*types.Message{
			{From: "Alice", To: "Bob", Label: "Hello", LineStyle: types.LineStyleSolid, ArrowHead: types.ArrowHeadFilled},
		},
	}

	result := RenderSequenceAscii(diagram, nil)

	// Check that actor boxes are present
	if !strings.Contains(result, "Alice") {
		t.Error("Expected 'Alice' in output")
	}
	if !strings.Contains(result, "Bob") {
		t.Error("Expected 'Bob' in output")
	}

	// Check that message label is present
	if !strings.Contains(result, "Hello") {
		t.Error("Expected 'Hello' message in output")
	}

	// Check for arrow
	if !strings.Contains(result, ">") {
		t.Error("Expected arrow '>' in output")
	}
}

func TestRenderSequenceAscii_DashedMessage(t *testing.T) {
	diagram := &types.SequenceDiagram{
		Actors: []*types.Actor{
			{ID: "A", Label: "A", Type: types.ActorTypeParticipant},
			{ID: "B", Label: "B", Type: types.ActorTypeParticipant},
		},
		Messages: []*types.Message{
			{From: "B", To: "A", Label: "Reply", LineStyle: types.LineStyleDashed, ArrowHead: types.ArrowHeadOpen},
		},
	}

	// Unicode mode
	result := RenderSequenceAscii(diagram, &SequenceRenderOptions{UseAscii: false})
	if !strings.Contains(result, "╌") {
		t.Error("Expected dashed line character '╌' in Unicode output")
	}

	// ASCII mode
	resultAscii := RenderSequenceAscii(diagram, &SequenceRenderOptions{UseAscii: true})
	if !strings.Contains(resultAscii, "-") {
		t.Error("Expected dashed line character '-' in ASCII output")
	}
}

func TestRenderSequenceAscii_SelfMessage(t *testing.T) {
	diagram := &types.SequenceDiagram{
		Actors: []*types.Actor{
			{ID: "Alice", Label: "Alice", Type: types.ActorTypeParticipant},
		},
		Messages: []*types.Message{
			{From: "Alice", To: "Alice", Label: "Think", LineStyle: types.LineStyleSolid, ArrowHead: types.ArrowHeadFilled},
		},
	}

	result := RenderSequenceAscii(diagram, nil)

	// Check that self-loop corners are present (Unicode)
	if !strings.Contains(result, "┐") || !strings.Contains(result, "┘") {
		t.Error("Expected self-loop corners '┐' and '┘' in output")
	}

	// Check label
	if !strings.Contains(result, "Think") {
		t.Error("Expected 'Think' label in output")
	}
}

func TestRenderSequenceAscii_MultipleActors(t *testing.T) {
	diagram := &types.SequenceDiagram{
		Actors: []*types.Actor{
			{ID: "A", Label: "Alice", Type: types.ActorTypeParticipant},
			{ID: "B", Label: "Bob", Type: types.ActorTypeParticipant},
			{ID: "C", Label: "Carol", Type: types.ActorTypeParticipant},
		},
		Messages: []*types.Message{
			{From: "A", To: "B", Label: "Hello", LineStyle: types.LineStyleSolid},
			{From: "B", To: "C", Label: "Forward", LineStyle: types.LineStyleSolid},
		},
	}

	result := RenderSequenceAscii(diagram, nil)

	// All actors should be present
	if !strings.Contains(result, "Alice") {
		t.Error("Expected 'Alice' in output")
	}
	if !strings.Contains(result, "Bob") {
		t.Error("Expected 'Bob' in output")
	}
	if !strings.Contains(result, "Carol") {
		t.Error("Expected 'Carol' in output")
	}

	// Messages should be present
	if !strings.Contains(result, "Hello") {
		t.Error("Expected 'Hello' message in output")
	}
	if !strings.Contains(result, "Forward") {
		t.Error("Expected 'Forward' message in output")
	}
}

func TestRenderSequenceAscii_AsciiMode(t *testing.T) {
	diagram := &types.SequenceDiagram{
		Actors: []*types.Actor{
			{ID: "A", Label: "Test", Type: types.ActorTypeParticipant},
		},
		Messages: []*types.Message{},
	}

	// ASCII mode should use +, -, | instead of Unicode box drawing
	result := RenderSequenceAscii(diagram, &SequenceRenderOptions{UseAscii: true})

	if !strings.Contains(result, "+") {
		t.Error("Expected '+' corners in ASCII mode")
	}
	if !strings.Contains(result, "-") {
		t.Error("Expected '-' horizontal lines in ASCII mode")
	}
	if !strings.Contains(result, "|") {
		t.Error("Expected '|' vertical lines in ASCII mode")
	}

	// Should NOT contain Unicode box drawing characters
	if strings.Contains(result, "┌") || strings.Contains(result, "─") || strings.Contains(result, "│") {
		t.Error("ASCII mode should not contain Unicode box drawing characters")
	}
}

func TestRenderSequenceAscii_UnicodeMode(t *testing.T) {
	diagram := &types.SequenceDiagram{
		Actors: []*types.Actor{
			{ID: "A", Label: "Test", Type: types.ActorTypeParticipant},
		},
		Messages: []*types.Message{},
	}

	// Unicode mode (default)
	result := RenderSequenceAscii(diagram, &SequenceRenderOptions{UseAscii: false})

	if !strings.Contains(result, "┌") {
		t.Error("Expected '┌' corner in Unicode mode")
	}
	if !strings.Contains(result, "─") {
		t.Error("Expected '─' horizontal lines in Unicode mode")
	}
	if !strings.Contains(result, "│") {
		t.Error("Expected '│' vertical lines in Unicode mode")
	}
}

func TestRenderSequenceAscii_EmptyDiagram(t *testing.T) {
	diagram := &types.SequenceDiagram{
		Actors:   []*types.Actor{},
		Messages: []*types.Message{},
	}

	// Should not panic
	result := RenderSequenceAscii(diagram, nil)

	// Result should be empty or minimal
	if result == "" {
		// Empty is acceptable
		return
	}
	// At minimum, should not contain actor boxes
	if strings.Contains(result, "┌") {
		t.Error("Empty diagram should not have actor boxes")
	}
}

func TestRenderSequenceAscii_ReverseMessage(t *testing.T) {
	diagram := &types.SequenceDiagram{
		Actors: []*types.Actor{
			{ID: "A", Label: "A", Type: types.ActorTypeParticipant},
			{ID: "B", Label: "B", Type: types.ActorTypeParticipant},
		},
		Messages: []*types.Message{
			{From: "B", To: "A", Label: "Reply", LineStyle: types.LineStyleSolid},
		},
	}

	result := RenderSequenceAscii(diagram, nil)

	// Check for left-pointing arrow
	if !strings.Contains(result, "<") {
		t.Error("Expected left-pointing arrow '<' for reverse message")
	}
}
