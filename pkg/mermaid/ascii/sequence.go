// Package ascii provides ASCII/Unicode rendering for Mermaid diagrams.
// This file implements sequence diagram rendering.
package ascii

import (
	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// SequenceRenderOptions contains options for sequence diagram ASCII rendering.
type SequenceRenderOptions struct {
	UseAscii bool // Use ASCII-only characters instead of Unicode
}

// AsciiSequenceDiagram represents the ASCII rendering state for a sequence diagram.
type AsciiSequenceDiagram struct {
	Actors    []AsciiActor
	Messages  []AsciiMessage
	ActorMap  map[string]int // actor ID -> index
	Width     int
	Height    int
	UseAscii  bool
}

// AsciiActor represents an actor in ASCII rendering.
type AsciiActor struct {
	ID       string
	Label    string
	X        int // X coordinate (character position)
	Width    int // Box width
}

// AsciiMessage represents a message in ASCII rendering.
type AsciiMessage struct {
	FromIdx  int
	ToIdx    int
	Label    string
	Y        int  // Y coordinate (row)
	IsDashed bool // Dashed line (return message)
	IsSelf   bool // Self-referencing message
}

// RenderSequenceAscii renders a sequence diagram to ASCII/Unicode text.
func RenderSequenceAscii(diagram *types.SequenceDiagram, opts *SequenceRenderOptions) string {
	useAscii := opts != nil && opts.UseAscii

	// Build ASCII diagram structure
	asciiDiagram := &AsciiSequenceDiagram{
		Actors:   make([]AsciiActor, 0),
		Messages: make([]AsciiMessage, 0),
		ActorMap: make(map[string]int),
		UseAscii: useAscii,
	}

	// Layout actors horizontally
	layoutActors(asciiDiagram, diagram.Actors)

	// Layout messages vertically
	layoutMessages(asciiDiagram, diagram.Messages)

	// Create canvas and draw
	canvas := NewCanvas(asciiDiagram.Width, asciiDiagram.Height)
	drawSequenceDiagram(asciiDiagram, canvas)

	return canvas.String()
}

// layoutActors positions actors horizontally.
func layoutActors(diagram *AsciiSequenceDiagram, actors []*types.Actor) {
	if len(actors) == 0 {
		diagram.Width = 20
		diagram.Height = 5
		return
	}

	// Calculate widths and positions
	actorSpacing := 10 // Minimum space between actor centers
	currentX := 1      // Start with some padding

	for i, actor := range actors {
		label := actor.Label
		if label == "" {
			label = actor.ID
		}

		// Box width = label + padding + borders
		boxWidth := len(label) + 4
		if boxWidth < 9 {
			boxWidth = 9 // Minimum width
		}

		// Center X position
		centerX := currentX + boxWidth/2

		diagram.Actors = append(diagram.Actors, AsciiActor{
			ID:    actor.ID,
			Label: label,
			X:     centerX,
			Width: boxWidth,
		})
		diagram.ActorMap[actor.ID] = i

		// Move to next actor position
		currentX += boxWidth + actorSpacing
	}

	// Set diagram width
	if len(diagram.Actors) > 0 {
		lastActor := diagram.Actors[len(diagram.Actors)-1]
		diagram.Width = lastActor.X + lastActor.Width/2 + 2
	}
}

// layoutMessages positions messages vertically.
func layoutMessages(diagram *AsciiSequenceDiagram, messages []*types.Message) {
	startY := 5 // After actor boxes (box height 3 + some spacing)
	currentY := startY
	messageSpacing := 3 // Space between messages

	// Track extra width needed for self-messages
	extraWidthRight := 0
	selfLoopWidth := 8 // loopWidth (6) + corner (1) + padding (1)

	for _, msg := range messages {
		fromIdx, fromOk := diagram.ActorMap[msg.From]
		toIdx, toOk := diagram.ActorMap[msg.To]

		if !fromOk || !toOk {
			continue
		}

		isSelf := fromIdx == toIdx
		isDashed := msg.LineStyle == types.LineStyleDashed

		asciiMsg := AsciiMessage{
			FromIdx:  fromIdx,
			ToIdx:    toIdx,
			Label:    msg.Label,
			Y:        currentY,
			IsDashed: isDashed,
			IsSelf:   isSelf,
		}
		diagram.Messages = append(diagram.Messages, asciiMsg)

		// Calculate extra width for self-messages (loop + label)
		if isSelf && len(diagram.Actors) > 0 {
			actor := diagram.Actors[fromIdx]
			// Self-message needs: actor.X + selfLoopWidth + label length + padding
			neededWidth := actor.X + selfLoopWidth + len(msg.Label) + 3
			if neededWidth > diagram.Width+extraWidthRight {
				extraWidthRight = neededWidth - diagram.Width
			}
			currentY += messageSpacing + 1 // Self-messages need more space
		} else {
			currentY += messageSpacing
		}
	}

	// Update diagram width to accommodate self-messages
	if extraWidthRight > 0 {
		diagram.Width += extraWidthRight
	}

	// Set diagram height
	diagram.Height = currentY + 2
	if diagram.Height < 10 {
		diagram.Height = 10
	}
}

// drawSequenceDiagram draws all elements onto the canvas.
func drawSequenceDiagram(diagram *AsciiSequenceDiagram, canvas *Canvas) {
	// Draw actor boxes at the top
	drawActorBoxes(diagram, canvas)

	// Draw lifelines (vertical lines)
	drawLifelines(diagram, canvas)

	// Draw messages
	drawMessages(diagram, canvas)
}

// drawActorBoxes draws the actor boxes at the top of the diagram.
func drawActorBoxes(diagram *AsciiSequenceDiagram, canvas *Canvas) {
	useAscii := diagram.UseAscii

	var topLeft, topRight, bottomLeft, bottomRight, horizontal, vertical rune
	if useAscii {
		topLeft, topRight = '+', '+'
		bottomLeft, bottomRight = '+', '+'
		horizontal, vertical = '-', '|'
	} else {
		topLeft, topRight = '┌', '┐'
		bottomLeft, bottomRight = '└', '┘'
		horizontal, vertical = '─', '│'
	}

	for _, actor := range diagram.Actors {
		x := actor.X - actor.Width/2
		y := 0
		w := actor.Width
		h := 3

		// Draw box corners
		canvas.Set(x, y, topLeft)
		canvas.Set(x+w-1, y, topRight)
		canvas.Set(x, y+h-1, bottomLeft)
		canvas.Set(x+w-1, y+h-1, bottomRight)

		// Draw horizontal lines
		for i := 1; i < w-1; i++ {
			canvas.Set(x+i, y, horizontal)
			canvas.Set(x+i, y+h-1, horizontal)
		}

		// Draw vertical lines
		for i := 1; i < h-1; i++ {
			canvas.Set(x, y+i, vertical)
			canvas.Set(x+w-1, y+i, vertical)
		}

		// Draw label centered
		labelX := x + (w-len(actor.Label))/2
		for i, ch := range actor.Label {
			canvas.Set(labelX+i, y+1, ch)
		}
	}
}

// drawLifelines draws the vertical lifelines under each actor.
func drawLifelines(diagram *AsciiSequenceDiagram, canvas *Canvas) {
	var lifelineChar rune
	if diagram.UseAscii {
		lifelineChar = '|'
	} else {
		lifelineChar = '│'
	}

	startY := 3 // Below actor boxes
	endY := diagram.Height - 1

	for _, actor := range diagram.Actors {
		x := actor.X
		for y := startY; y <= endY; y++ {
			// Don't overwrite message arrows
			if canvas.Get(x, y) == ' ' {
				canvas.Set(x, y, lifelineChar)
			}
		}
	}
}

// drawMessages draws all message arrows and labels.
func drawMessages(diagram *AsciiSequenceDiagram, canvas *Canvas) {
	for _, msg := range diagram.Messages {
		if msg.IsSelf {
			drawSelfMessage(diagram, canvas, msg)
		} else {
			drawNormalMessage(diagram, canvas, msg)
		}
	}
}

// drawNormalMessage draws a message arrow between two different actors.
func drawNormalMessage(diagram *AsciiSequenceDiagram, canvas *Canvas, msg AsciiMessage) {
	fromActor := diagram.Actors[msg.FromIdx]
	toActor := diagram.Actors[msg.ToIdx]

	fromX := fromActor.X
	toX := toActor.X
	y := msg.Y

	// Determine direction
	leftToRight := toX > fromX
	var startX, endX int
	if leftToRight {
		startX = fromX + 1
		endX = toX - 1
	} else {
		startX = toX + 1
		endX = fromX - 1
	}

	// Choose arrow characters
	var lineChar, arrowChar rune
	if msg.IsDashed {
		if diagram.UseAscii {
			lineChar = '-'
		} else {
			lineChar = '╌'
		}
	} else {
		if diagram.UseAscii {
			lineChar = '-'
		} else {
			lineChar = '─'
		}
	}

	if leftToRight {
		arrowChar = '>'
	} else {
		arrowChar = '<'
	}

	// Draw the arrow line
	if leftToRight {
		for x := startX; x < endX; x++ {
			canvas.Set(x, y, lineChar)
		}
		canvas.Set(endX, y, arrowChar)
	} else {
		canvas.Set(startX, y, arrowChar)
		for x := startX + 1; x <= endX; x++ {
			canvas.Set(x, y, lineChar)
		}
	}

	// Draw label above the arrow
	if msg.Label != "" {
		labelY := y - 1
		midX := (fromX + toX) / 2
		labelX := midX - len(msg.Label)/2

		// Ensure label doesn't go off the left edge
		if labelX < 1 {
			labelX = 1
		}

		for i, ch := range msg.Label {
			canvas.Set(labelX+i, labelY, ch)
		}
	}
}

// drawSelfMessage draws a self-referencing message (loops back to the same actor).
func drawSelfMessage(diagram *AsciiSequenceDiagram, canvas *Canvas, msg AsciiMessage) {
	actor := diagram.Actors[msg.FromIdx]
	x := actor.X
	y := msg.Y

	var horizontal, vertical, cornerTR, cornerBR, arrow rune
	if diagram.UseAscii {
		horizontal = '-'
		vertical = '|'
		cornerTR = '+'
		cornerBR = '+'
		arrow = '>'
	} else {
		horizontal = '─'
		vertical = '│'
		cornerTR = '┐'
		cornerBR = '┘'
		arrow = '>'
	}

	// Draw the self-loop: extends to the right and comes back
	loopWidth := 6

	// Top horizontal line
	for i := 1; i <= loopWidth; i++ {
		canvas.Set(x+i, y, horizontal)
	}
	canvas.Set(x+loopWidth+1, y, cornerTR)

	// Vertical line down
	canvas.Set(x+loopWidth+1, y+1, vertical)

	// Bottom horizontal line with arrow
	for i := 2; i <= loopWidth; i++ {
		canvas.Set(x+i, y+2, horizontal)
	}
	canvas.Set(x+1, y+2, arrow)
	canvas.Set(x+loopWidth+1, y+2, cornerBR)

	// Draw label above the self-loop
	if msg.Label != "" {
		labelY := y - 1
		labelX := x + 2
		for i, ch := range msg.Label {
			canvas.Set(labelX+i, labelY, ch)
		}
	}
}
