// mermaigo is a CLI tool for rendering Mermaid diagrams to SVG or ASCII.
//
// Usage:
//
//	echo "graph TD; A-->B" | mermaigo
//	mermaigo -f input.mmd -o output.svg
//	mermaigo -format text < input.mmd
//	mermaigo -theme tokyo-night < input.mmd
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"github.com/yashikota/mermaigo/pkg/mermaid"
)

var Version string

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Flags
	inputFile := flag.String("f", "", "Input file (default: stdin)")
	outputFile := flag.String("o", "", "Output file (default: stdout)")
	format := flag.String("format", "svg", "Output format: svg, text, ascii")
	theme := flag.String("theme", "", "Theme name (e.g., tokyo-night, github-dark)")
	bg := flag.String("bg", "", "Background color (e.g., #1a1b26)")
	fg := flag.String("fg", "", "Foreground color (e.g., #a9b1d6)")
	font := flag.String("font", "Inter", "Font family")
	transparent := flag.Bool("transparent", false, "Transparent background")
	listThemes := flag.Bool("list-themes", false, "List available themes")
	showVersion := flag.Bool("version", false, "Show version")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "mermaigo - Render Mermaid diagrams to SVG or ASCII\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  echo \"graph TD; A-->B\" | mermaigo\n")
		fmt.Fprintf(os.Stderr, "  mermaigo -f input.mmd -o output.svg\n")
		fmt.Fprintf(os.Stderr, "  mermaigo -format text < input.mmd\n")
		fmt.Fprintf(os.Stderr, "  mermaigo -theme tokyo-night < input.mmd\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	// Handle special flags
	if *showVersion {
		fmt.Printf("mermaigo %s\n", getVersion())
		return nil
	}

	if *listThemes {
		fmt.Println("Available themes:")
		for _, name := range mermaid.ThemeNames() {
			fmt.Printf("  %s\n", name)
		}
		return nil
	}

	// Read input
	var input string
	if *inputFile != "" {
		data, err := os.ReadFile(*inputFile)
		if err != nil {
			return fmt.Errorf("reading input file: %w", err)
		}
		input = string(data)
	} else {
		// Read from stdin
		reader := bufio.NewReader(os.Stdin)
		var sb strings.Builder
		for {
			line, err := reader.ReadString('\n')
			sb.WriteString(line)
			if err == io.EOF {
				break
			}
			if err != nil {
				return fmt.Errorf("reading stdin: %w", err)
			}
		}
		input = sb.String()
	}

	if strings.TrimSpace(input) == "" {
		return fmt.Errorf("no input provided")
	}

	// Build render options
	var result string
	var err error

	switch strings.ToLower(*format) {
	case "text":
		opts := &mermaid.TextRenderOptions{
			UseAscii: false,
		}
		result, err = mermaid.RenderText(input, opts)

	case "ascii":
		opts := &mermaid.TextRenderOptions{
			UseAscii: true,
		}
		result, err = mermaid.RenderText(input, opts)

	case "svg":
		fallthrough
	default:
		opts := &mermaid.RenderOptions{
			Font:        *font,
			Transparent: *transparent,
		}

		// Apply theme if specified
		if *theme != "" {
			themeColors := mermaid.GetTheme(*theme)
			opts.Bg = themeColors.Bg
			opts.Fg = themeColors.Fg
			opts.Line = themeColors.Line
			opts.Accent = themeColors.Accent
			opts.Muted = themeColors.Muted
			opts.Surface = themeColors.Surface
			opts.Border = themeColors.Border
		}

		// Override with explicit colors
		if *bg != "" {
			opts.Bg = *bg
		}
		if *fg != "" {
			opts.Fg = *fg
		}

		result, err = mermaid.Render(input, opts)
	}

	if err != nil {
		return fmt.Errorf("rendering: %w", err)
	}

	// Write output
	if *outputFile != "" {
		if err := os.WriteFile(*outputFile, []byte(result), 0644); err != nil {
			return fmt.Errorf("writing output file: %w", err)
		}
	} else {
		fmt.Print(result)
	}

	return nil
}

func getVersion() string {
	Version := ""
	if Version != "" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if info.Main.Version != "(devel)" {
			return info.Main.Version
		}
		if v, ok := getVCSBuildVersion(info); ok {
			return v
		}
	}
	return "(unset)"
}

func getVCSBuildVersion(info *debug.BuildInfo) (string, bool) {
	var (
		revision string
		dirty    string
	)
	for _, v := range info.Settings {
		switch v.Key {
		case "vcs.revision":
			revision = v.Value
		case "vcs.modified":
			dirty = " (dirty)"
		}
	}
	if revision == "" {
		return "", false
	}
	return revision + dirty, true
}
