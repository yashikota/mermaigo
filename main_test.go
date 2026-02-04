package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// resetFlags resets the flag.CommandLine for each test
func resetFlags() {
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
}

func TestGetVersion(t *testing.T) {
	version := getVersion()

	// Version should not be empty
	if version == "" {
		t.Error("getVersion() should return a non-empty string")
	}
}

func TestRun_NoInput(t *testing.T) {
	resetFlags()

	// Save original args and stdin
	oldArgs := os.Args
	oldStdin := os.Stdin

	// Restore after test
	defer func() {
		os.Args = oldArgs
		os.Stdin = oldStdin
	}()

	// Create empty stdin
	r, w, _ := os.Pipe()
	w.Close() // Close immediately to simulate empty stdin
	os.Stdin = r

	os.Args = []string{"mermaigo"}

	err := run()

	if err == nil {
		t.Error("run() should return error with no input")
	}
	if err != nil && !strings.Contains(err.Error(), "no input") {
		t.Errorf("Expected 'no input' error, got: %v", err)
	}
}

func TestRun_WithInputFile(t *testing.T) {
	resetFlags()

	// Create a temporary input file
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "test.mmd")
	outputFile := filepath.Join(tmpDir, "output.svg")

	input := "graph TD\n  A --> B"
	if err := os.WriteFile(inputFile, []byte(input), 0644); err != nil {
		t.Fatalf("Failed to create input file: %v", err)
	}

	// Save original args
	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()

	os.Args = []string{"mermaigo", "-f", inputFile, "-o", outputFile}

	err := run()

	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	// Check output file exists and contains SVG
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	if !strings.Contains(string(output), "<svg") {
		t.Error("Output should contain SVG")
	}
}

func TestRun_TextFormat(t *testing.T) {
	resetFlags()

	// Create a temporary input file
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "test.mmd")
	outputFile := filepath.Join(tmpDir, "output.txt")

	input := "graph TD\n  A --> B"
	if err := os.WriteFile(inputFile, []byte(input), 0644); err != nil {
		t.Fatalf("Failed to create input file: %v", err)
	}

	// Save original args
	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()

	os.Args = []string{"mermaigo", "-f", inputFile, "-o", outputFile, "-format", "text"}

	err := run()

	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	// Check output file exists
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	// Text output should contain ASCII/Unicode characters
	if len(output) == 0 {
		t.Error("Output should not be empty")
	}
}

func TestRun_AsciiFormat(t *testing.T) {
	resetFlags()

	// Create a temporary input file
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "test.mmd")
	outputFile := filepath.Join(tmpDir, "output.txt")

	input := "graph TD\n  A --> B"
	if err := os.WriteFile(inputFile, []byte(input), 0644); err != nil {
		t.Fatalf("Failed to create input file: %v", err)
	}

	// Save original args
	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()

	os.Args = []string{"mermaigo", "-f", inputFile, "-o", outputFile, "-format", "ascii"}

	err := run()

	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	// Check output file exists
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	// ASCII output should not contain Unicode box drawing characters
	content := string(output)
	if strings.Contains(content, "┌") || strings.Contains(content, "│") {
		t.Error("ASCII format should not contain Unicode box drawing characters")
	}
}

func TestRun_WithTheme(t *testing.T) {
	resetFlags()

	// Create a temporary input file
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "test.mmd")
	outputFile := filepath.Join(tmpDir, "output.svg")

	input := "graph TD\n  A --> B"
	if err := os.WriteFile(inputFile, []byte(input), 0644); err != nil {
		t.Fatalf("Failed to create input file: %v", err)
	}

	// Save original args
	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()

	os.Args = []string{"mermaigo", "-f", inputFile, "-o", outputFile, "-theme", "tokyo-night"}

	err := run()

	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	// Check output contains tokyo-night colors
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	// tokyo-night background color
	if !strings.Contains(string(output), "#1a1b26") {
		t.Error("Output should contain tokyo-night background color")
	}
}

func TestRun_WithCustomColors(t *testing.T) {
	resetFlags()

	// Create a temporary input file
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "test.mmd")
	outputFile := filepath.Join(tmpDir, "output.svg")

	input := "graph TD\n  A --> B"
	if err := os.WriteFile(inputFile, []byte(input), 0644); err != nil {
		t.Fatalf("Failed to create input file: %v", err)
	}

	// Save original args
	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()

	os.Args = []string{"mermaigo", "-f", inputFile, "-o", outputFile, "-bg", "#ff0000", "-fg", "#00ff00"}

	err := run()

	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	// Check output contains custom colors
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	if !strings.Contains(string(output), "#ff0000") {
		t.Error("Output should contain custom background color")
	}
	if !strings.Contains(string(output), "#00ff00") {
		t.Error("Output should contain custom foreground color")
	}
}

func TestRun_TransparentBackground(t *testing.T) {
	resetFlags()

	// Create a temporary input file
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "test.mmd")
	outputFile := filepath.Join(tmpDir, "output.svg")

	input := "graph TD\n  A --> B"
	if err := os.WriteFile(inputFile, []byte(input), 0644); err != nil {
		t.Fatalf("Failed to create input file: %v", err)
	}

	// Save original args
	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()

	os.Args = []string{"mermaigo", "-f", inputFile, "-o", outputFile, "-transparent"}

	err := run()

	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	// Check output file exists
	_, err = os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
}

func TestRun_InvalidInputFile(t *testing.T) {
	resetFlags()

	// Save original args
	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()

	os.Args = []string{"mermaigo", "-f", "/nonexistent/file.mmd"}

	err := run()

	if err == nil {
		t.Error("run() should return error for nonexistent input file")
	}
}

func TestRun_SequenceDiagram(t *testing.T) {
	resetFlags()

	// Create a temporary input file
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "test.mmd")
	outputFile := filepath.Join(tmpDir, "output.svg")

	input := "sequenceDiagram\n  Alice->>Bob: Hello"
	if err := os.WriteFile(inputFile, []byte(input), 0644); err != nil {
		t.Fatalf("Failed to create input file: %v", err)
	}

	// Save original args
	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()

	os.Args = []string{"mermaigo", "-f", inputFile, "-o", outputFile}

	err := run()

	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	// Check output contains SVG
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	if !strings.Contains(string(output), "<svg") {
		t.Error("Output should contain SVG")
	}
}
