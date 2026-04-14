package main

import (
	"os"
	"testing"
)

func TestDetectTerminalCmux(t *testing.T) {
	os.Setenv("CMUX_WORKSPACE_ID", "test-id")
	defer os.Unsetenv("CMUX_WORKSPACE_ID")

	if got := DetectTerminal(); got != TermCmux {
		t.Errorf("DetectTerminal() = %q, want %q", got, TermCmux)
	}
}

func TestDetectTerminalITerm(t *testing.T) {
	os.Unsetenv("CMUX_WORKSPACE_ID")
	orig := os.Getenv("TERM_PROGRAM")
	os.Setenv("TERM_PROGRAM", "iTerm.app")
	defer os.Setenv("TERM_PROGRAM", orig)

	if got := DetectTerminal(); got != TermITerm {
		t.Errorf("DetectTerminal() = %q, want %q", got, TermITerm)
	}
}

func TestDetectTerminalGeneric(t *testing.T) {
	os.Unsetenv("CMUX_WORKSPACE_ID")
	orig := os.Getenv("TERM_PROGRAM")
	os.Setenv("TERM_PROGRAM", "xterm")
	defer os.Setenv("TERM_PROGRAM", orig)

	if got := DetectTerminal(); got != TermGeneric {
		t.Errorf("DetectTerminal() = %q, want %q", got, TermGeneric)
	}
}

func TestTermHashColor(t *testing.T) {
	color := TermHashColor("myproject")
	if color[0] != '#' || len(color) != 7 {
		t.Errorf("TermHashColor() = %q, want #xxxxxx format", color)
	}

	// Same input should always produce same output
	if color2 := TermHashColor("myproject"); color != color2 {
		t.Errorf("TermHashColor not consistent: %q != %q", color, color2)
	}

	// Different input should produce different output
	if color3 := TermHashColor("other"); color == color3 {
		t.Errorf("different names produced same color: %q", color)
	}
}
