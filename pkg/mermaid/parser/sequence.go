package parser

import (
	"regexp"
	"strings"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// ============================================================================
// Sequence diagram parser
//
// Parses Mermaid sequenceDiagram syntax into a SequenceDiagram structure.
//
// Supported syntax:
//   participant A as Alice
//   actor B as Bob
//   A->>B: Solid arrow
//   A-->>B: Dashed arrow
//   A-)B: Open arrow
//   A--)B: Dashed open arrow
//   A->>+B: Activate target
//   A-->>-B: Deactivate source
//   loop Label ... end
//   alt Label ... else Label ... end
//   opt Label ... end
//   par Label ... and Label ... end
//   Note left of A: Text
//   Note right of A: Text
//   Note over A,B: Text
// ============================================================================

// Regular expressions for sequence diagram parsing
var (
	actorDeclRe    = regexp.MustCompile(`^(participant|actor)\s+(\S+?)(?:\s+as\s+(.+))?$`)
	noteRe         = regexp.MustCompile(`(?i)^Note\s+(left of|right of|over)\s+([^:]+):\s*(.+)$`)
	blockStartRe   = regexp.MustCompile(`^(loop|alt|opt|par|critical|break|rect)\s*(.*)$`)
	blockDividerRe = regexp.MustCompile(`^(else|and)\s*(.*)$`)
	messageRe      = regexp.MustCompile(`^(\S+?)\s*(--?>?>|--?[)x]|--?>>|--?>)\s*([+-]?)(\S+?)\s*:\s*(.+)$`)
	simpleMsgRe    = regexp.MustCompile(`^(\S+?)\s*(->>|-->>|-\)|--\)|-x|--x|->|-->)\s*([+-]?)(\S+?)\s*:\s*(.+)$`)
)

// ParseSequenceDiagram parses a Mermaid sequence diagram.
// Expects the first line to be "sequenceDiagram".
func ParseSequenceDiagram(lines []string) *types.SequenceDiagram {
	diagram := &types.SequenceDiagram{
		Actors:   make([]*types.Actor, 0),
		Messages: make([]*types.Message, 0),
		Blocks:   make([]*types.Block, 0),
		Notes:    make([]*types.Note, 0),
	}

	// Track actor IDs to auto-create actors referenced in messages
	actorIDs := make(map[string]bool)

	// Track block nesting with a stack
	type blockEntry struct {
		blockType types.BlockType
		label     string
		startIdx  int
		dividers  []*types.BlockDivider
	}
	var blockStack []blockEntry

	for i := 1; i < len(lines); i++ {
		line := lines[i]

		// --- Participant / Actor declaration ---
		if m := actorDeclRe.FindStringSubmatch(line); m != nil {
			actorType := types.ActorTypeParticipant
			if m[1] == "actor" {
				actorType = types.ActorTypeActor
			}
			id := m[2]
			label := id
			if len(m) > 3 && m[3] != "" {
				label = strings.TrimSpace(m[3])
			}
			if !actorIDs[id] {
				actorIDs[id] = true
				diagram.Actors = append(diagram.Actors, &types.Actor{
					ID:    id,
					Label: label,
					Type:  actorType,
				})
			}
			continue
		}

		// --- Note ---
		if m := noteRe.FindStringSubmatch(line); m != nil {
			posStr := strings.ToLower(m[1])
			actorsStr := strings.TrimSpace(m[2])
			text := strings.TrimSpace(m[3])

			noteActorIDs := strings.Split(actorsStr, ",")
			for i := range noteActorIDs {
				noteActorIDs[i] = strings.TrimSpace(noteActorIDs[i])
				ensureActor(diagram, actorIDs, noteActorIDs[i])
			}

			position := types.NotePositionOver
			if posStr == "left of" {
				position = types.NotePositionLeft
			} else if posStr == "right of" {
				position = types.NotePositionRight
			}

			diagram.Notes = append(diagram.Notes, &types.Note{
				ActorIDs:   noteActorIDs,
				Text:       text,
				Position:   position,
				AfterIndex: len(diagram.Messages) - 1,
			})
			continue
		}

		// --- Block start: loop, alt, opt, par, critical, break, rect ---
		if m := blockStartRe.FindStringSubmatch(line); m != nil {
			blockType := parseBlockType(m[1])
			label := ""
			if len(m) > 2 {
				label = strings.TrimSpace(m[2])
			}
			blockStack = append(blockStack, blockEntry{
				blockType: blockType,
				label:     label,
				startIdx:  len(diagram.Messages),
				dividers:  make([]*types.BlockDivider, 0),
			})
			continue
		}

		// --- Block divider: else, and ---
		if m := blockDividerRe.FindStringSubmatch(line); m != nil && len(blockStack) > 0 {
			label := ""
			if len(m) > 2 {
				label = strings.TrimSpace(m[2])
			}
			blockStack[len(blockStack)-1].dividers = append(
				blockStack[len(blockStack)-1].dividers,
				&types.BlockDivider{
					Index: len(diagram.Messages),
					Label: label,
				},
			)
			continue
		}

		// --- Block end ---
		if line == "end" && len(blockStack) > 0 {
			completed := blockStack[len(blockStack)-1]
			blockStack = blockStack[:len(blockStack)-1]

			endIdx := len(diagram.Messages) - 1
			if endIdx < completed.startIdx {
				endIdx = completed.startIdx
			}

			diagram.Blocks = append(diagram.Blocks, &types.Block{
				Type:       completed.blockType,
				Label:      completed.label,
				StartIndex: completed.startIdx,
				EndIndex:   endIdx,
				Dividers:   completed.dividers,
			})
			continue
		}

		// --- Message ---
		if m := messageRe.FindStringSubmatch(line); m != nil {
			parseMessage(diagram, actorIDs, m)
			continue
		}

		// --- Simplified message format (fallback with more relaxed regex) ---
		if m := simpleMsgRe.FindStringSubmatch(line); m != nil {
			parseMessage(diagram, actorIDs, m)
			continue
		}

		// --- activate / deactivate explicit commands ---
		// These are handled implicitly via +/- on messages but can also appear standalone
		// For now, we skip explicit activate/deactivate lines (they affect rendering only)
	}

	return diagram
}

func parseBlockType(s string) types.BlockType {
	switch s {
	case "loop":
		return types.BlockTypeLoop
	case "alt":
		return types.BlockTypeAlt
	case "opt":
		return types.BlockTypeOpt
	case "par":
		return types.BlockTypePar
	case "critical":
		return types.BlockTypeCritical
	case "break":
		return types.BlockTypeBreak
	case "rect":
		return types.BlockTypeRect
	default:
		return types.BlockTypeLoop
	}
}

func parseMessage(diagram *types.SequenceDiagram, actorIDs map[string]bool, m []string) {
	from := m[1]
	arrow := m[2]
	activationMark := ""
	if len(m) > 3 {
		activationMark = m[3]
	}
	to := m[4]
	label := strings.TrimSpace(m[5])

	// Ensure both actors exist
	ensureActor(diagram, actorIDs, from)
	ensureActor(diagram, actorIDs, to)

	// Determine line style and arrow head from the arrow operator
	lineStyle := types.LineStyleSolid
	if strings.HasPrefix(arrow, "--") {
		lineStyle = types.LineStyleDashed
	}

	// ">>" = filled arrow, ")" or ">" alone = open arrow, "x" = cross (treat as filled)
	arrowHead := types.ArrowHeadOpen
	if strings.Contains(arrow, ">>") || strings.Contains(arrow, "x") {
		arrowHead = types.ArrowHeadFilled
	}

	msg := &types.Message{
		From:      from,
		To:        to,
		Label:     label,
		LineStyle: lineStyle,
		ArrowHead: arrowHead,
	}

	// Activation/deactivation via +/- prefix on target
	if activationMark == "+" {
		msg.Activate = true
	}
	if activationMark == "-" {
		msg.Deactivate = true
	}

	diagram.Messages = append(diagram.Messages, msg)
}

// ensureActor ensures an actor exists, creating a default participant if not.
func ensureActor(diagram *types.SequenceDiagram, actorIDs map[string]bool, id string) {
	if !actorIDs[id] {
		actorIDs[id] = true
		diagram.Actors = append(diagram.Actors, &types.Actor{
			ID:    id,
			Label: id,
			Type:  types.ActorTypeParticipant,
		})
	}
}
