// Package parser provides Mermaid diagram parsers.
package parser

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/yashikota/mermaigo/pkg/mermaid/types"
)

// ============================================================================
// Mermaid parser — flowcharts and state diagrams
//
// Supports:
//   Flowcharts: graph TD / flowchart LR
//   State diagrams: stateDiagram-v2
//
// Line-by-line regex approach — the grammar is regular enough
// that we don't need a grammar generator or full parser combinator.
// ============================================================================

// Regular expressions for parsing
var (
	headerRe          = regexp.MustCompile(`(?i)^(?:graph|flowchart)\s+(TD|TB|LR|BT|RL)\s*$`)
	stateDiagramRe    = regexp.MustCompile(`(?i)^stateDiagram(-v2)?\s*$`)
	classDefRe        = regexp.MustCompile(`^classDef\s+(\w+)\s+(.+)$`)
	classAssignRe     = regexp.MustCompile(`^class\s+([\w,-]+)\s+(\w+)$`)
	styleRe           = regexp.MustCompile(`^style\s+([\w,-]+)\s+(.+)$`)
	directionRe       = regexp.MustCompile(`(?i)^direction\s+(TD|TB|LR|BT|RL)\s*$`)
	subgraphRe        = regexp.MustCompile(`^subgraph\s+(.+)$`)
	subgraphBracketRe = regexp.MustCompile(`^([\w-]+)\s*\[(.+)\]$`)
	compositeStateRe  = regexp.MustCompile(`^state\s+(?:"([^"]+)"\s+as\s+)?(\w+)\s*\{$`)
	stateAliasRe      = regexp.MustCompile(`^state\s+"([^"]+)"\s+as\s+(\w+)\s*$`)
	transitionRe      = regexp.MustCompile(`^(\[\*\]|[\w-]+)\s*(-->)\s*(\[\*\]|[\w-]+)(?:\s*:\s*(.+))?$`)
	stateDescRe       = regexp.MustCompile(`^([\w-]+)\s*:\s*(.+)$`)
)

// Arrow regex — matches all arrow operators with optional labels.
//
// Supported operators:
//   -->  ---       solid arrow / solid line
//   -.-> -.-       dotted arrow / dotted line
//   ==>  ===       thick arrow / thick line
//   <--> <-.-> <==>  bidirectional variants
//
// Optional label: -->|label text|
var arrowRe = regexp.MustCompile(`^(<)?(-->|-.->|==>|---|-\.-|===)(?:\|([^|]*)\|)?`)

// Node shape patterns — ordered from most specific delimiters to least.
// Multi-char delimiters must be tried before single-char to avoid false matches.
var nodePatterns = []struct {
	regex *regexp.Regexp
	shape types.NodeShape
}{
	// Triple delimiters (must be first)
	{regexp.MustCompile(`^([\w-]+)\(\(\((.+?)\)\)\)`), types.ShapeDoubleCircle}, // A(((text)))

	// Double delimiters with mixed brackets
	{regexp.MustCompile(`^([\w-]+)\(\[(.+?)\]\)`), types.ShapeStadium},    // A([text])
	{regexp.MustCompile(`^([\w-]+)\(\((.+?)\)\)`), types.ShapeCircle},     // A((text))
	{regexp.MustCompile(`^([\w-]+)\[\[(.+?)\]\]`), types.ShapeSubroutine}, // A[[text]]
	{regexp.MustCompile(`^([\w-]+)\[\((.+?)\)\]`), types.ShapeCylinder},   // A[(text)]

	// Trapezoid variants — must come before plain [text]
	{regexp.MustCompile(`^([\w-]+)\[/(.+?)\\]`), types.ShapeTrapezoid},    // A[/text\]
	{regexp.MustCompile(`^([\w-]+)\[\\(.+?)/]`), types.ShapeTrapezoidAlt}, // A[\text/]

	// Asymmetric flag shape
	{regexp.MustCompile(`^([\w-]+)>(.+?)\]`), types.ShapeAsymmetric}, // A>text]

	// Double curly braces (hexagon) — must come before single {text}
	{regexp.MustCompile(`^([\w-]+)\{\{(.+?)\}\}`), types.ShapeHexagon}, // A{{text}}

	// Single-char delimiters (last — most common, least specific)
	{regexp.MustCompile(`^([\w-]+)\[(.+?)\]`), types.ShapeRectangle}, // A[text]
	{regexp.MustCompile(`^([\w-]+)\((.+?)\)`), types.ShapeRounded},   // A(text)
	{regexp.MustCompile(`^([\w-]+)\{(.+?)\}`), types.ShapeDiamond},   // A{text}
}

// Regex for a bare node reference (just an ID, no shape brackets)
// Uses [\w]+(?:-[\w]+)* to avoid matching trailing hyphens (e.g., "A--" should match only "A")
var bareNodeRe = regexp.MustCompile(`^([\w]+(?:-[\w]+)*)`)

// Regex for ::: class shorthand suffix — matches :::className immediately after a node
var classShorthandRe = regexp.MustCompile(`^:::([\w][\w-]*)`)

// ParseMermaid parses Mermaid text into a logical graph structure.
// Auto-detects diagram type (flowchart or state diagram).
func ParseMermaid(text string) (*types.MermaidGraph, error) {
	lines := preprocessLines(text)

	if len(lines) == 0 {
		return nil, fmt.Errorf("empty mermaid diagram")
	}

	header := lines[0]

	// State diagram: "stateDiagram-v2" or "stateDiagram"
	if stateDiagramRe.MatchString(header) {
		return parseStateDiagram(lines)
	}

	// Flowchart: "graph TD" or "flowchart LR"
	return parseFlowchart(lines)
}

// preprocessLines splits text by newlines and semicolons, trims whitespace,
// and filters out empty lines and comments.
func preprocessLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		for _, part := range strings.Split(line, ";") {
			part = strings.TrimSpace(part)
			if part != "" && !strings.HasPrefix(part, "%%") {
				lines = append(lines, part)
			}
		}
	}
	return lines
}

// ============================================================================
// Flowchart parser
// ============================================================================

func parseFlowchart(lines []string) (*types.MermaidGraph, error) {
	match := headerRe.FindStringSubmatch(lines[0])
	if match == nil {
		return nil, fmt.Errorf(`invalid mermaid header: "%s". Expected "graph TD", "flowchart LR", "stateDiagram-v2", etc.`, lines[0])
	}

	direction := types.Direction(strings.ToUpper(match[1]))

	graph := types.NewMermaidGraph()
	graph.Direction = direction

	// Subgraph stack for nested subgraphs
	var subgraphStack []*types.MermaidSubgraph

	for i := 1; i < len(lines); i++ {
		line := lines[i]

		// --- classDef: `classDef name prop:val,prop:val` ---
		if m := classDefRe.FindStringSubmatch(line); m != nil {
			name := m[1]
			propsStr := m[2]
			props := parseStyleProps(propsStr)
			graph.ClassDefs[name] = props
			continue
		}

		// --- class assignment: `class A,B className` ---
		if m := classAssignRe.FindStringSubmatch(line); m != nil {
			nodeIds := strings.Split(m[1], ",")
			className := m[2]
			for _, id := range nodeIds {
				graph.ClassAssignments[strings.TrimSpace(id)] = className
			}
			continue
		}

		// --- style statement: `style A,B fill:#f00,stroke:#333` ---
		if m := styleRe.FindStringSubmatch(line); m != nil {
			nodeIds := strings.Split(m[1], ",")
			props := parseStyleProps(m[2])
			for _, id := range nodeIds {
				id = strings.TrimSpace(id)
				if graph.NodeStyles[id] == nil {
					graph.NodeStyles[id] = make(map[string]string)
				}
				for k, v := range props {
					graph.NodeStyles[id][k] = v
				}
			}
			continue
		}

		// --- direction override inside subgraph: `direction LR` ---
		if m := directionRe.FindStringSubmatch(line); m != nil && len(subgraphStack) > 0 {
			subgraphStack[len(subgraphStack)-1].Direction = types.Direction(strings.ToUpper(m[1]))
			continue
		}

		// --- subgraph start: `subgraph Label` or `subgraph id [Label]` ---
		if m := subgraphRe.FindStringSubmatch(line); m != nil {
			rest := strings.TrimSpace(m[1])
			var id, label string

			// Check for "subgraph id [Label]" form
			if bm := subgraphBracketRe.FindStringSubmatch(rest); bm != nil {
				id = bm[1]
				label = bm[2]
			} else {
				// Use the label text as id (slugified)
				label = rest
				id = slugify(rest)
			}

			sg := &types.MermaidSubgraph{
				ID:       id,
				Label:    label,
				NodeIDs:  []string{},
				Children: []*types.MermaidSubgraph{},
			}
			subgraphStack = append(subgraphStack, sg)
			continue
		}

		// --- subgraph end ---
		if line == "end" {
			if len(subgraphStack) > 0 {
				completed := subgraphStack[len(subgraphStack)-1]
				subgraphStack = subgraphStack[:len(subgraphStack)-1]

				if len(subgraphStack) > 0 {
					subgraphStack[len(subgraphStack)-1].Children = append(
						subgraphStack[len(subgraphStack)-1].Children, completed)
				} else {
					graph.Subgraphs = append(graph.Subgraphs, completed)
				}
			}
			continue
		}

		// --- Edge/node definitions ---
		parseEdgeLine(line, graph, subgraphStack)
	}

	return graph, nil
}

// ============================================================================
// State diagram parser
//
// Supported syntax:
//   stateDiagram-v2
//   s1 : Description
//   state "Description" as s1
//   s1 --> s2 : label
//   [*] --> s1            (start pseudostate)
//   s1 --> [*]            (end pseudostate)
//   state CompositeState {
//     inner1 --> inner2
//   }
// ============================================================================

func parseStateDiagram(lines []string) (*types.MermaidGraph, error) {
	graph := types.NewMermaidGraph()
	graph.Direction = types.DirectionTD

	// Track composite state nesting (like subgraphs)
	var compositeStack []*types.MermaidSubgraph
	// Counter for unique [*] pseudostate IDs
	startCount := 0
	endCount := 0

	for i := 1; i < len(lines); i++ {
		line := lines[i]

		// --- direction override ---
		if m := directionRe.FindStringSubmatch(line); m != nil {
			dir := types.Direction(strings.ToUpper(m[1]))
			if len(compositeStack) > 0 {
				compositeStack[len(compositeStack)-1].Direction = dir
			} else {
				graph.Direction = dir
			}
			continue
		}

		// --- composite state start: `state CompositeState {` ---
		if m := compositeStateRe.FindStringSubmatch(line); m != nil {
			label := m[1]
			if label == "" {
				label = m[2]
			}
			id := m[2]
			sg := &types.MermaidSubgraph{
				ID:       id,
				Label:    label,
				NodeIDs:  []string{},
				Children: []*types.MermaidSubgraph{},
			}
			compositeStack = append(compositeStack, sg)
			continue
		}

		// --- composite state end ---
		if line == "}" {
			if len(compositeStack) > 0 {
				completed := compositeStack[len(compositeStack)-1]
				compositeStack = compositeStack[:len(compositeStack)-1]

				if len(compositeStack) > 0 {
					compositeStack[len(compositeStack)-1].Children = append(
						compositeStack[len(compositeStack)-1].Children, completed)
				} else {
					graph.Subgraphs = append(graph.Subgraphs, completed)
				}
			}
			continue
		}

		// --- state alias: `state "Description" as s1` (without brace) ---
		if m := stateAliasRe.FindStringSubmatch(line); m != nil {
			label := m[1]
			id := m[2]
			registerStateNode(graph, compositeStack, &types.MermaidNode{
				ID:    id,
				Label: label,
				Shape: types.ShapeRounded,
			})
			continue
		}

		// --- transition: `s1 --> s2` or `s1 --> s2 : label` or `[*] --> s1` ---
		if m := transitionRe.FindStringSubmatch(line); m != nil {
			sourceID := m[1]
			targetID := m[3]
			edgeLabel := ""
			if len(m) > 4 && m[4] != "" {
				edgeLabel = strings.TrimSpace(m[4])
			}

			// Handle [*] pseudostates — each occurrence gets a unique ID
			if sourceID == "[*]" {
				startCount++
				if startCount > 1 {
					sourceID = fmt.Sprintf("_start%d", startCount)
				} else {
					sourceID = "_start"
				}
				registerStateNode(graph, compositeStack, &types.MermaidNode{
					ID:    sourceID,
					Label: "",
					Shape: types.ShapeStateStart,
				})
			} else {
				ensureStateNode(graph, compositeStack, sourceID)
			}

			if targetID == "[*]" {
				endCount++
				if endCount > 1 {
					targetID = fmt.Sprintf("_end%d", endCount)
				} else {
					targetID = "_end"
				}
				registerStateNode(graph, compositeStack, &types.MermaidNode{
					ID:    targetID,
					Label: "",
					Shape: types.ShapeStateEnd,
				})
			} else {
				ensureStateNode(graph, compositeStack, targetID)
			}

			graph.Edges = append(graph.Edges, &types.MermaidEdge{
				Source:        sourceID,
				Target:        targetID,
				Label:         edgeLabel,
				Style:         types.EdgeStyleSolid,
				HasArrowStart: false,
				HasArrowEnd:   true,
			})
			continue
		}

		// --- state description: `s1 : Description` ---
		if m := stateDescRe.FindStringSubmatch(line); m != nil {
			id := m[1]
			label := strings.TrimSpace(m[2])
			registerStateNode(graph, compositeStack, &types.MermaidNode{
				ID:    id,
				Label: label,
				Shape: types.ShapeRounded,
			})
			continue
		}
	}

	return graph, nil
}

// registerStateNode registers a state node and tracks it in composite state if applicable.
func registerStateNode(
	graph *types.MermaidGraph,
	compositeStack []*types.MermaidSubgraph,
	node *types.MermaidNode,
) {
	if _, exists := graph.Nodes[node.ID]; !exists {
		graph.Nodes[node.ID] = node
	}
	if len(compositeStack) > 0 {
		current := compositeStack[len(compositeStack)-1]
		if !contains(current.NodeIDs, node.ID) {
			current.NodeIDs = append(current.NodeIDs, node.ID)
		}
	}
}

// ensureStateNode ensures a state node exists with default rounded shape.
func ensureStateNode(
	graph *types.MermaidGraph,
	compositeStack []*types.MermaidSubgraph,
	id string,
) {
	if _, exists := graph.Nodes[id]; !exists {
		registerStateNode(graph, compositeStack, &types.MermaidNode{
			ID:    id,
			Label: id,
			Shape: types.ShapeRounded,
		})
	} else {
		// Track in composite if applicable
		if len(compositeStack) > 0 {
			current := compositeStack[len(compositeStack)-1]
			if !contains(current.NodeIDs, id) {
				current.NodeIDs = append(current.NodeIDs, id)
			}
		}
	}
}

// ============================================================================
// Shared utilities
// ============================================================================

// parseStyleProps parses "fill:#f00,stroke:#333" style property strings into a map.
func parseStyleProps(propsStr string) map[string]string {
	props := make(map[string]string)
	for _, pair := range strings.Split(propsStr, ",") {
		colonIdx := strings.Index(pair, ":")
		if colonIdx > 0 {
			key := strings.TrimSpace(pair[:colonIdx])
			val := strings.TrimSpace(pair[colonIdx+1:])
			if key != "" && val != "" {
				props[key] = val
			}
		}
	}
	return props
}

// slugify converts a string to a slug (lowercase, replace spaces with underscores).
func slugify(s string) string {
	s = strings.ReplaceAll(s, " ", "_")
	var result strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// contains checks if a slice contains a string.
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// ============================================================================
// Flowchart edge line parser
//
// Handles chained edges like: A[Label] --> B(Label) -.-> C{Label}
// Also handles & parallel links: A & B --> C & D
// ============================================================================

// parseEdgeLine parses a line that contains node definitions and edges.
// Handles chaining: A --> B --> C produces edges A→B and B→C.
// Handles parallel links: A & B --> C & D produces 4 edges.
func parseEdgeLine(
	line string,
	graph *types.MermaidGraph,
	subgraphStack []*types.MermaidSubgraph,
) {
	remaining := strings.TrimSpace(line)

	// Parse the first node group (possibly with & separators)
	firstGroup := consumeNodeGroup(remaining, graph, subgraphStack)
	if firstGroup == nil || len(firstGroup.ids) == 0 {
		return
	}

	remaining = strings.TrimSpace(firstGroup.remaining)
	prevGroupIDs := firstGroup.ids

	// Parse arrow + node-group pairs until the line is exhausted
	for len(remaining) > 0 {
		m := arrowRe.FindStringSubmatch(remaining)
		if m == nil {
			break
		}

		hasArrowStart := m[1] == "<"
		arrowOp := m[2]
		edgeLabel := ""
		if len(m) > 3 {
			edgeLabel = strings.TrimSpace(m[3])
		}
		remaining = strings.TrimSpace(remaining[len(m[0]):])

		style := arrowStyleFromOp(arrowOp)
		hasArrowEnd := strings.HasSuffix(arrowOp, ">")

		// Parse the next node group
		nextGroup := consumeNodeGroup(remaining, graph, subgraphStack)
		if nextGroup == nil || len(nextGroup.ids) == 0 {
			break
		}

		remaining = strings.TrimSpace(nextGroup.remaining)

		// Emit Cartesian product of edges: every source × every target
		for _, sourceID := range prevGroupIDs {
			for _, targetID := range nextGroup.ids {
				graph.Edges = append(graph.Edges, &types.MermaidEdge{
					Source:        sourceID,
					Target:        targetID,
					Label:         edgeLabel,
					Style:         style,
					HasArrowStart: hasArrowStart,
					HasArrowEnd:   hasArrowEnd,
				})
			}
		}

		prevGroupIDs = nextGroup.ids
	}
}

type consumedNodeGroup struct {
	ids       []string
	remaining string
}

// consumeNodeGroup consumes one or more nodes separated by `&`.
// E.g. "A & B & C --> ..." returns ids: ['A', 'B', 'C']
func consumeNodeGroup(
	text string,
	graph *types.MermaidGraph,
	subgraphStack []*types.MermaidSubgraph,
) *consumedNodeGroup {
	first := consumeNode(text, graph, subgraphStack)
	if first == nil {
		return nil
	}

	ids := []string{first.id}
	remaining := strings.TrimSpace(first.remaining)

	// Check for & separators
	for strings.HasPrefix(remaining, "&") {
		remaining = strings.TrimSpace(remaining[1:])
		next := consumeNode(remaining, graph, subgraphStack)
		if next == nil {
			break
		}
		ids = append(ids, next.id)
		remaining = strings.TrimSpace(next.remaining)
	}

	return &consumedNodeGroup{ids: ids, remaining: remaining}
}

type consumedNode struct {
	id        string
	remaining string
}

// consumeNode tries to consume a node definition from the start of text.
// If the node has a shape+label (e.g. A[Text]), it's registered in the graph.
// If it's a bare reference (e.g. A), we look it up or create a default.
// Also handles ::: class shorthand suffix.
func consumeNode(
	text string,
	graph *types.MermaidGraph,
	subgraphStack []*types.MermaidSubgraph,
) *consumedNode {
	var id string
	remaining := text

	// Try each node pattern (shape-qualified)
	for _, np := range nodePatterns {
		if m := np.regex.FindStringSubmatch(text); m != nil {
			id = m[1]
			label := m[2]
			registerNode(graph, subgraphStack, &types.MermaidNode{
				ID:    id,
				Label: label,
				Shape: np.shape,
			})
			remaining = text[len(m[0]):]
			break
		}
	}

	// Bare node reference
	if id == "" {
		if m := bareNodeRe.FindStringSubmatch(text); m != nil {
			id = m[1]
			if _, exists := graph.Nodes[id]; !exists {
				registerNode(graph, subgraphStack, &types.MermaidNode{
					ID:    id,
					Label: id,
					Shape: types.ShapeRectangle,
				})
			} else {
				trackInSubgraph(subgraphStack, id)
			}
			remaining = text[len(m[0]):]
		}
	}

	if id == "" {
		return nil
	}

	// Check for ::: class shorthand suffix immediately after the node
	if m := classShorthandRe.FindStringSubmatch(remaining); m != nil {
		graph.ClassAssignments[id] = m[1]
		remaining = remaining[len(m[0]):]
	}

	return &consumedNode{id: id, remaining: remaining}
}

// registerNode registers a node in the graph and tracks it in the current subgraph.
func registerNode(
	graph *types.MermaidGraph,
	subgraphStack []*types.MermaidSubgraph,
	node *types.MermaidNode,
) {
	if _, exists := graph.Nodes[node.ID]; !exists {
		graph.Nodes[node.ID] = node
	}
	trackInSubgraph(subgraphStack, node.ID)
}

// trackInSubgraph adds node ID to the innermost subgraph if we're inside one.
func trackInSubgraph(subgraphStack []*types.MermaidSubgraph, nodeID string) {
	if len(subgraphStack) > 0 {
		current := subgraphStack[len(subgraphStack)-1]
		if !contains(current.NodeIDs, nodeID) {
			current.NodeIDs = append(current.NodeIDs, nodeID)
		}
	}
}

// arrowStyleFromOp maps arrow operator string to edge style (ignoring direction).
func arrowStyleFromOp(op string) types.EdgeStyle {
	switch op {
	case "-.->", "-.-":
		return types.EdgeStyleDotted
	case "==>", "===":
		return types.EdgeStyleThick
	default:
		// '-->' and '---' are both solid
		return types.EdgeStyleSolid
	}
}
