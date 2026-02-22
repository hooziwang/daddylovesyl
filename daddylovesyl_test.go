package daddylovesyl

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderNoColorFallback(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	got := Render(&bytes.Buffer{})
	if got != "DADDYLOVESYL" {
		t.Fatalf("expected plain text fallback, got: %q", got)
	}
}

func TestRenderForceColor(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("FORCE_COLOR", "1")
	got := Render(&bytes.Buffer{})
	if !strings.Contains(got, "\x1b[") {
		t.Fatalf("expected ansi escape sequence, got: %q", got)
	}
}

func TestRenderTextCustom(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	got := RenderText(&bytes.Buffer{}, "HELLO")
	if got != "HELLO" {
		t.Fatalf("expected custom text fallback, got: %q", got)
	}
}
