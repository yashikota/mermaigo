package parser

import (
	"testing"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

func TestParseSequenceDiagram_BasicMessage(t *testing.T) {
	tests := []struct {
		name          string
		input         []string
		wantActors    int
		wantMessages  int
		wantFromID    string
		wantToID      string
		wantLabel     string
		wantLineStyle types.LineStyle
		wantArrowHead types.ArrowHead
	}{
		{
			name:          "solid arrow filled",
			input:         []string{"sequenceDiagram", "Alice->>Bob: Hello"},
			wantActors:    2,
			wantMessages:  1,
			wantFromID:    "Alice",
			wantToID:      "Bob",
			wantLabel:     "Hello",
			wantLineStyle: types.LineStyleSolid,
			wantArrowHead: types.ArrowHeadFilled,
		},
		{
			name:          "dashed arrow filled",
			input:         []string{"sequenceDiagram", "Alice-->>Bob: Response"},
			wantActors:    2,
			wantMessages:  1,
			wantFromID:    "Alice",
			wantToID:      "Bob",
			wantLabel:     "Response",
			wantLineStyle: types.LineStyleDashed,
			wantArrowHead: types.ArrowHeadFilled,
		},
		{
			name:          "solid arrow open",
			input:         []string{"sequenceDiagram", "Alice-)Bob: Open arrow"},
			wantActors:    2,
			wantMessages:  1,
			wantFromID:    "Alice",
			wantToID:      "Bob",
			wantLabel:     "Open arrow",
			wantLineStyle: types.LineStyleSolid,
			wantArrowHead: types.ArrowHeadOpen,
		},
		{
			name:          "dashed arrow open",
			input:         []string{"sequenceDiagram", "Alice--)Bob: Dashed open"},
			wantActors:    2,
			wantMessages:  1,
			wantFromID:    "Alice",
			wantToID:      "Bob",
			wantLabel:     "Dashed open",
			wantLineStyle: types.LineStyleDashed,
			wantArrowHead: types.ArrowHeadOpen,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagram := ParseSequenceDiagram(tt.input)

			if len(diagram.Actors) != tt.wantActors {
				t.Errorf("len(Actors) = %d, want %d", len(diagram.Actors), tt.wantActors)
			}

			if len(diagram.Messages) != tt.wantMessages {
				t.Errorf("len(Messages) = %d, want %d", len(diagram.Messages), tt.wantMessages)
			}

			if len(diagram.Messages) > 0 {
				msg := diagram.Messages[0]
				if msg.From != tt.wantFromID {
					t.Errorf("From = %q, want %q", msg.From, tt.wantFromID)
				}
				if msg.To != tt.wantToID {
					t.Errorf("To = %q, want %q", msg.To, tt.wantToID)
				}
				if msg.Label != tt.wantLabel {
					t.Errorf("Label = %q, want %q", msg.Label, tt.wantLabel)
				}
				if msg.LineStyle != tt.wantLineStyle {
					t.Errorf("LineStyle = %v, want %v", msg.LineStyle, tt.wantLineStyle)
				}
				if msg.ArrowHead != tt.wantArrowHead {
					t.Errorf("ArrowHead = %v, want %v", msg.ArrowHead, tt.wantArrowHead)
				}
			}
		})
	}
}

func TestParseSequenceDiagram_ActorDeclaration(t *testing.T) {
	tests := []struct {
		name        string
		input       []string
		wantActors  int
		actorIdx    int
		wantID      string
		wantLabel   string
		wantType    types.ActorType
	}{
		{
			name:       "participant without alias",
			input:      []string{"sequenceDiagram", "participant Alice"},
			wantActors: 1,
			actorIdx:   0,
			wantID:     "Alice",
			wantLabel:  "Alice",
			wantType:   types.ActorTypeParticipant,
		},
		{
			name:       "participant with alias",
			input:      []string{"sequenceDiagram", "participant A as Alice"},
			wantActors: 1,
			actorIdx:   0,
			wantID:     "A",
			wantLabel:  "Alice",
			wantType:   types.ActorTypeParticipant,
		},
		{
			name:       "actor without alias",
			input:      []string{"sequenceDiagram", "actor Bob"},
			wantActors: 1,
			actorIdx:   0,
			wantID:     "Bob",
			wantLabel:  "Bob",
			wantType:   types.ActorTypeActor,
		},
		{
			name:       "actor with alias",
			input:      []string{"sequenceDiagram", "actor B as Bob"},
			wantActors: 1,
			actorIdx:   0,
			wantID:     "B",
			wantLabel:  "Bob",
			wantType:   types.ActorTypeActor,
		},
		{
			name:       "multiple participants",
			input:      []string{"sequenceDiagram", "participant A as Alice", "participant B as Bob"},
			wantActors: 2,
			actorIdx:   1,
			wantID:     "B",
			wantLabel:  "Bob",
			wantType:   types.ActorTypeParticipant,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagram := ParseSequenceDiagram(tt.input)

			if len(diagram.Actors) != tt.wantActors {
				t.Errorf("len(Actors) = %d, want %d", len(diagram.Actors), tt.wantActors)
			}

			if len(diagram.Actors) > tt.actorIdx {
				actor := diagram.Actors[tt.actorIdx]
				if actor.ID != tt.wantID {
					t.Errorf("ID = %q, want %q", actor.ID, tt.wantID)
				}
				if actor.Label != tt.wantLabel {
					t.Errorf("Label = %q, want %q", actor.Label, tt.wantLabel)
				}
				if actor.Type != tt.wantType {
					t.Errorf("Type = %v, want %v", actor.Type, tt.wantType)
				}
			}
		})
	}
}

func TestParseSequenceDiagram_SelfMessage(t *testing.T) {
	input := []string{"sequenceDiagram", "Alice->>Alice: Self call"}
	diagram := ParseSequenceDiagram(input)

	if len(diagram.Messages) != 1 {
		t.Fatalf("len(Messages) = %d, want 1", len(diagram.Messages))
	}

	msg := diagram.Messages[0]
	if msg.From != "Alice" || msg.To != "Alice" {
		t.Errorf("Self message: From=%q, To=%q, want both to be 'Alice'", msg.From, msg.To)
	}

	if msg.Label != "Self call" {
		t.Errorf("Label = %q, want 'Self call'", msg.Label)
	}
}

func TestParseSequenceDiagram_Activation(t *testing.T) {
	tests := []struct {
		name           string
		input          []string
		wantActivate   bool
		wantDeactivate bool
	}{
		{
			name:           "activate target",
			input:          []string{"sequenceDiagram", "Alice->>+Bob: Activate"},
			wantActivate:   true,
			wantDeactivate: false,
		},
		{
			name:           "deactivate source",
			input:          []string{"sequenceDiagram", "Alice->>-Bob: Deactivate"},
			wantActivate:   false,
			wantDeactivate: true,
		},
		{
			name:           "no activation markers",
			input:          []string{"sequenceDiagram", "Alice->>Bob: Normal"},
			wantActivate:   false,
			wantDeactivate: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagram := ParseSequenceDiagram(tt.input)

			if len(diagram.Messages) != 1 {
				t.Fatalf("len(Messages) = %d, want 1", len(diagram.Messages))
			}

			msg := diagram.Messages[0]
			if msg.Activate != tt.wantActivate {
				t.Errorf("Activate = %v, want %v", msg.Activate, tt.wantActivate)
			}
			if msg.Deactivate != tt.wantDeactivate {
				t.Errorf("Deactivate = %v, want %v", msg.Deactivate, tt.wantDeactivate)
			}
		})
	}
}

func TestParseSequenceDiagram_Blocks(t *testing.T) {
	tests := []struct {
		name          string
		input         []string
		wantBlocks    int
		wantBlockType types.BlockType
		wantLabel     string
	}{
		{
			name: "loop block",
			input: []string{
				"sequenceDiagram",
				"loop Every minute",
				"Alice->>Bob: Ping",
				"end",
			},
			wantBlocks:    1,
			wantBlockType: types.BlockTypeLoop,
			wantLabel:     "Every minute",
		},
		{
			name: "alt block",
			input: []string{
				"sequenceDiagram",
				"alt Success",
				"Alice->>Bob: OK",
				"else Failure",
				"Alice->>Bob: Error",
				"end",
			},
			wantBlocks:    1,
			wantBlockType: types.BlockTypeAlt,
			wantLabel:     "Success",
		},
		{
			name: "opt block",
			input: []string{
				"sequenceDiagram",
				"opt If available",
				"Alice->>Bob: Request",
				"end",
			},
			wantBlocks:    1,
			wantBlockType: types.BlockTypeOpt,
			wantLabel:     "If available",
		},
		{
			name: "par block",
			input: []string{
				"sequenceDiagram",
				"par Parallel1",
				"Alice->>Bob: Call1",
				"and Parallel2",
				"Alice->>Bob: Call2",
				"end",
			},
			wantBlocks:    1,
			wantBlockType: types.BlockTypePar,
			wantLabel:     "Parallel1",
		},
		{
			name: "critical block",
			input: []string{
				"sequenceDiagram",
				"critical Critical section",
				"Alice->>Bob: Critical call",
				"end",
			},
			wantBlocks:    1,
			wantBlockType: types.BlockTypeCritical,
			wantLabel:     "Critical section",
		},
		{
			name: "break block",
			input: []string{
				"sequenceDiagram",
				"break On error",
				"Alice->>Bob: Break",
				"end",
			},
			wantBlocks:    1,
			wantBlockType: types.BlockTypeBreak,
			wantLabel:     "On error",
		},
		{
			name: "rect block",
			input: []string{
				"sequenceDiagram",
				"rect rgb(0, 255, 0)",
				"Alice->>Bob: Highlighted",
				"end",
			},
			wantBlocks:    1,
			wantBlockType: types.BlockTypeRect,
			wantLabel:     "rgb(0, 255, 0)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagram := ParseSequenceDiagram(tt.input)

			if len(diagram.Blocks) != tt.wantBlocks {
				t.Errorf("len(Blocks) = %d, want %d", len(diagram.Blocks), tt.wantBlocks)
			}

			if len(diagram.Blocks) > 0 {
				block := diagram.Blocks[0]
				if block.Type != tt.wantBlockType {
					t.Errorf("Type = %v, want %v", block.Type, tt.wantBlockType)
				}
				if block.Label != tt.wantLabel {
					t.Errorf("Label = %q, want %q", block.Label, tt.wantLabel)
				}
			}
		})
	}
}

func TestParseSequenceDiagram_BlockDividers(t *testing.T) {
	input := []string{
		"sequenceDiagram",
		"alt Case A",
		"Alice->>Bob: A",
		"else Case B",
		"Alice->>Bob: B",
		"else Case C",
		"Alice->>Bob: C",
		"end",
	}

	diagram := ParseSequenceDiagram(input)

	if len(diagram.Blocks) != 1 {
		t.Fatalf("len(Blocks) = %d, want 1", len(diagram.Blocks))
	}

	block := diagram.Blocks[0]
	if len(block.Dividers) != 2 {
		t.Errorf("len(Dividers) = %d, want 2", len(block.Dividers))
	}

	if len(block.Dividers) >= 2 {
		if block.Dividers[0].Label != "Case B" {
			t.Errorf("Dividers[0].Label = %q, want 'Case B'", block.Dividers[0].Label)
		}
		if block.Dividers[1].Label != "Case C" {
			t.Errorf("Dividers[1].Label = %q, want 'Case C'", block.Dividers[1].Label)
		}
	}
}

func TestParseSequenceDiagram_Notes(t *testing.T) {
	tests := []struct {
		name         string
		input        []string
		wantNotes    int
		wantPosition types.NotePosition
		wantActorIDs []string
		wantText     string
	}{
		{
			name: "note left of",
			input: []string{
				"sequenceDiagram",
				"participant Alice",
				"Note left of Alice: This is a note",
			},
			wantNotes:    1,
			wantPosition: types.NotePositionLeft,
			wantActorIDs: []string{"Alice"},
			wantText:     "This is a note",
		},
		{
			name: "note right of",
			input: []string{
				"sequenceDiagram",
				"participant Bob",
				"Note right of Bob: Right side note",
			},
			wantNotes:    1,
			wantPosition: types.NotePositionRight,
			wantActorIDs: []string{"Bob"},
			wantText:     "Right side note",
		},
		{
			name: "note over single",
			input: []string{
				"sequenceDiagram",
				"participant Alice",
				"Note over Alice: Over note",
			},
			wantNotes:    1,
			wantPosition: types.NotePositionOver,
			wantActorIDs: []string{"Alice"},
			wantText:     "Over note",
		},
		{
			name: "note over multiple",
			input: []string{
				"sequenceDiagram",
				"participant Alice",
				"participant Bob",
				"Note over Alice, Bob: Spanning note",
			},
			wantNotes:    1,
			wantPosition: types.NotePositionOver,
			wantActorIDs: []string{"Alice", "Bob"},
			wantText:     "Spanning note",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagram := ParseSequenceDiagram(tt.input)

			if len(diagram.Notes) != tt.wantNotes {
				t.Errorf("len(Notes) = %d, want %d", len(diagram.Notes), tt.wantNotes)
			}

			if len(diagram.Notes) > 0 {
				note := diagram.Notes[0]
				if note.Position != tt.wantPosition {
					t.Errorf("Position = %v, want %v", note.Position, tt.wantPosition)
				}
				if note.Text != tt.wantText {
					t.Errorf("Text = %q, want %q", note.Text, tt.wantText)
				}
				if len(note.ActorIDs) != len(tt.wantActorIDs) {
					t.Errorf("len(ActorIDs) = %d, want %d", len(note.ActorIDs), len(tt.wantActorIDs))
				} else {
					for i, id := range note.ActorIDs {
						if id != tt.wantActorIDs[i] {
							t.Errorf("ActorIDs[%d] = %q, want %q", i, id, tt.wantActorIDs[i])
						}
					}
				}
			}
		})
	}
}

func TestParseSequenceDiagram_AutoCreateActors(t *testing.T) {
	// Actors referenced in messages should be auto-created
	input := []string{"sequenceDiagram", "Alice->>Bob: Hello", "Bob->>Charlie: Forward"}

	diagram := ParseSequenceDiagram(input)

	if len(diagram.Actors) != 3 {
		t.Errorf("len(Actors) = %d, want 3 (Alice, Bob, Charlie should be auto-created)", len(diagram.Actors))
	}

	// Check that all actors exist
	actorIDs := make(map[string]bool)
	for _, actor := range diagram.Actors {
		actorIDs[actor.ID] = true
	}

	for _, expected := range []string{"Alice", "Bob", "Charlie"} {
		if !actorIDs[expected] {
			t.Errorf("Actor %q not found (should be auto-created)", expected)
		}
	}
}

func TestParseSequenceDiagram_NestedBlocks(t *testing.T) {
	input := []string{
		"sequenceDiagram",
		"loop Outer loop",
		"Alice->>Bob: Outer msg",
		"opt Optional",
		"Alice->>Bob: Inner msg",
		"end",
		"end",
	}

	diagram := ParseSequenceDiagram(input)

	if len(diagram.Blocks) != 2 {
		t.Errorf("len(Blocks) = %d, want 2", len(diagram.Blocks))
	}
}

func TestParseSequenceDiagram_EmptyDiagram(t *testing.T) {
	input := []string{"sequenceDiagram"}
	diagram := ParseSequenceDiagram(input)

	if len(diagram.Actors) != 0 {
		t.Errorf("len(Actors) = %d, want 0", len(diagram.Actors))
	}
	if len(diagram.Messages) != 0 {
		t.Errorf("len(Messages) = %d, want 0", len(diagram.Messages))
	}
	if len(diagram.Blocks) != 0 {
		t.Errorf("len(Blocks) = %d, want 0", len(diagram.Blocks))
	}
	if len(diagram.Notes) != 0 {
		t.Errorf("len(Notes) = %d, want 0", len(diagram.Notes))
	}
}

func TestParseSequenceDiagram_MultipleMessages(t *testing.T) {
	input := []string{
		"sequenceDiagram",
		"Alice->>Bob: First",
		"Bob->>Alice: Second",
		"Alice->>Bob: Third",
	}

	diagram := ParseSequenceDiagram(input)

	if len(diagram.Messages) != 3 {
		t.Fatalf("len(Messages) = %d, want 3", len(diagram.Messages))
	}

	expected := []struct {
		from  string
		to    string
		label string
	}{
		{"Alice", "Bob", "First"},
		{"Bob", "Alice", "Second"},
		{"Alice", "Bob", "Third"},
	}

	for i, exp := range expected {
		msg := diagram.Messages[i]
		if msg.From != exp.from {
			t.Errorf("Messages[%d].From = %q, want %q", i, msg.From, exp.from)
		}
		if msg.To != exp.to {
			t.Errorf("Messages[%d].To = %q, want %q", i, msg.To, exp.to)
		}
		if msg.Label != exp.label {
			t.Errorf("Messages[%d].Label = %q, want %q", i, msg.Label, exp.label)
		}
	}
}
