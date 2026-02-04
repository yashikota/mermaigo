package layout

import (
	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// ============================================================================
// Sequence diagram layout — timeline-based layout for sequence diagrams
//
// Unlike graph-based diagrams, sequence diagrams use a timeline layout:
//   - Actors are arranged horizontally at the top
//   - Messages are stacked vertically in chronological order
//   - Lifelines extend from actors to the bottom
// ============================================================================

// PositionedSequenceDiagram represents a sequence diagram with computed positions.
type PositionedSequenceDiagram struct {
	Width       float64
	Height      float64
	Actors      []*PositionedActor
	Lifelines   []*Lifeline
	Messages    []*PositionedMessage
	Activations []*Activation
	Blocks      []*PositionedBlock
	Notes       []*PositionedNote
}

// PositionedActor represents an actor with computed position.
type PositionedActor struct {
	ID     string
	Label  string
	Type   types.ActorType
	X      float64 // Center x
	Y      float64 // Top y
	Width  float64
	Height float64
}

// Lifeline represents a vertical dashed line from actor to bottom.
type Lifeline struct {
	ActorID string
	X       float64
	TopY    float64
	BottomY float64
}

// PositionedMessage represents a message with computed position.
type PositionedMessage struct {
	From      string
	To        string
	Label     string
	LineStyle types.LineStyle
	ArrowHead types.ArrowHead
	X1        float64 // Start x
	X2        float64 // End x
	Y         float64 // Vertical position
	IsSelf    bool    // Self-message (same actor)
}

// Activation represents a narrow rectangle on a lifeline.
type Activation struct {
	ActorID string
	X       float64
	TopY    float64
	BottomY float64
	Width   float64
}

// PositionedBlock represents a structural block with computed position.
type PositionedBlock struct {
	Type     types.BlockType
	Label    string
	X        float64
	Y        float64
	Width    float64
	Height   float64
	Dividers []BlockDivider
}

// BlockDivider represents a divider within a positioned block.
type BlockDivider struct {
	Y     float64
	Label string
}

// PositionedNote represents a note with computed position.
type PositionedNote struct {
	Text   string
	X      float64
	Y      float64
	Width  float64
	Height float64
}

// SequenceLayoutOptions configures sequence diagram layout.
type SequenceLayoutOptions struct {
	Padding         float64 // Canvas padding
	ActorWidth      float64 // Width of actor boxes
	ActorHeight     float64 // Height of actor boxes
	ActorSpacing    float64 // Horizontal spacing between actors
	MessageHeight   float64 // Vertical space per message
	ActivationWidth float64 // Width of activation boxes
}

// DefaultSequenceLayoutOptions returns default sequence layout options.
func DefaultSequenceLayoutOptions() SequenceLayoutOptions {
	return SequenceLayoutOptions{
		Padding:         40,
		ActorWidth:      100,
		ActorHeight:     50,
		ActorSpacing:    150,
		MessageHeight:   40,
		ActivationWidth: 10,
	}
}

// LayoutSequenceDiagram computes positions for a sequence diagram.
func LayoutSequenceDiagram(diagram *types.SequenceDiagram, opts *SequenceLayoutOptions) *PositionedSequenceDiagram {
	if opts == nil {
		defaultOpts := DefaultSequenceLayoutOptions()
		opts = &defaultOpts
	}

	result := &PositionedSequenceDiagram{
		Actors:      make([]*PositionedActor, 0),
		Lifelines:   make([]*Lifeline, 0),
		Messages:    make([]*PositionedMessage, 0),
		Activations: make([]*Activation, 0),
		Blocks:      make([]*PositionedBlock, 0),
		Notes:       make([]*PositionedNote, 0),
	}

	if len(diagram.Actors) == 0 {
		result.Width = opts.Padding * 2
		result.Height = opts.Padding * 2
		return result
	}

	// Build actor position map
	actorX := make(map[string]float64)

	// Position actors horizontally
	for i, actor := range diagram.Actors {
		x := opts.Padding + float64(i)*(opts.ActorWidth+opts.ActorSpacing) + opts.ActorWidth/2
		actorX[actor.ID] = x

		result.Actors = append(result.Actors, &PositionedActor{
			ID:     actor.ID,
			Label:  actor.Label,
			Type:   actor.Type,
			X:      x,
			Y:      opts.Padding,
			Width:  opts.ActorWidth,
			Height: opts.ActorHeight,
		})
	}

	// Calculate content height
	messagesStartY := opts.Padding + opts.ActorHeight + 20
	currentY := messagesStartY

	// Track activations
	activeActors := make(map[string]float64) // actor -> activation start Y

	// Position messages
	for _, msg := range diagram.Messages {
		fromX := actorX[msg.From]
		toX := actorX[msg.To]

		isSelf := msg.From == msg.To

		y := currentY

		result.Messages = append(result.Messages, &PositionedMessage{
			From:      msg.From,
			To:        msg.To,
			Label:     msg.Label,
			LineStyle: msg.LineStyle,
			ArrowHead: msg.ArrowHead,
			X1:        fromX,
			X2:        toX,
			Y:         y,
			IsSelf:    isSelf,
		})

		// Handle activations
		if msg.Activate {
			activeActors[msg.To] = y
		}
		if msg.Deactivate {
			if startY, ok := activeActors[msg.From]; ok {
				result.Activations = append(result.Activations, &Activation{
					ActorID: msg.From,
					X:       actorX[msg.From] - opts.ActivationWidth/2,
					TopY:    startY,
					BottomY: y,
					Width:   opts.ActivationWidth,
				})
				delete(activeActors, msg.From)
			}
		}

		currentY += opts.MessageHeight
	}

	// Close any remaining activations
	for actorID, startY := range activeActors {
		result.Activations = append(result.Activations, &Activation{
			ActorID: actorID,
			X:       actorX[actorID] - opts.ActivationWidth/2,
			TopY:    startY,
			BottomY: currentY,
			Width:   opts.ActivationWidth,
		})
	}

	// Calculate final height
	bottomY := currentY + opts.Padding

	// Create lifelines
	for _, actor := range result.Actors {
		result.Lifelines = append(result.Lifelines, &Lifeline{
			ActorID: actor.ID,
			X:       actor.X,
			TopY:    actor.Y + actor.Height,
			BottomY: bottomY,
		})
	}

	// Position blocks
	for _, block := range diagram.Blocks {
		// Calculate block bounds from message indices
		startY := messagesStartY
		endY := currentY

		if block.StartIndex >= 0 && block.StartIndex < len(result.Messages) {
			startY = result.Messages[block.StartIndex].Y - 10
		}
		if block.EndIndex >= 0 && block.EndIndex < len(result.Messages) {
			endY = result.Messages[block.EndIndex].Y + 20
		}

		// Find leftmost and rightmost actors involved
		minX := opts.Padding
		maxX := opts.Padding + float64(len(diagram.Actors))*(opts.ActorWidth+opts.ActorSpacing)

		posBlock := &PositionedBlock{
			Type:   block.Type,
			Label:  block.Label,
			X:      minX,
			Y:      startY,
			Width:  maxX - minX,
			Height: endY - startY,
		}

		// Add dividers
		for _, div := range block.Dividers {
			divY := messagesStartY + float64(div.Index)*opts.MessageHeight
			posBlock.Dividers = append(posBlock.Dividers, BlockDivider{
				Y:     divY,
				Label: div.Label,
			})
		}

		result.Blocks = append(result.Blocks, posBlock)
	}

	// Position notes
	for _, note := range diagram.Notes {
		noteWidth := types.EstimateTextWidth(note.Text, types.FontSizes.EdgeLabel, types.FontWeights.EdgeLabel) + 20
		noteHeight := types.FontSizes.EdgeLabel + 16

		noteY := messagesStartY
		if note.AfterIndex >= 0 && note.AfterIndex < len(result.Messages) {
			noteY = result.Messages[note.AfterIndex].Y + opts.MessageHeight/2
		}

		var noteX float64
		if len(note.ActorIDs) > 0 {
			noteX = actorX[note.ActorIDs[0]]
			switch note.Position {
			case types.NotePositionLeft:
				noteX -= noteWidth/2 + opts.ActorWidth/2 + 10
			case types.NotePositionRight:
				noteX += noteWidth/2 + opts.ActorWidth/2 + 10
			case types.NotePositionOver:
				// Center over the actor(s)
				if len(note.ActorIDs) > 1 {
					lastX := actorX[note.ActorIDs[len(note.ActorIDs)-1]]
					noteX = (noteX + lastX) / 2
				}
			}
		}

		result.Notes = append(result.Notes, &PositionedNote{
			Text:   note.Text,
			X:      noteX - noteWidth/2,
			Y:      noteY,
			Width:  noteWidth,
			Height: noteHeight,
		})
	}

	// Calculate final dimensions
	result.Width = opts.Padding*2 + float64(len(diagram.Actors))*(opts.ActorWidth+opts.ActorSpacing)
	result.Height = bottomY

	return result
}
