package compiler

import (
	"strings"
	"testing"
)

func TestEmitStringLiteral_JSONNotInterpolated(t *testing.T) {
	tr := NewTranspiler()
	src := `{"name": "Verdant", "version": 1.2}`
	out := emitStringLiteral(src, tr)
	if strings.Contains(out, "to_str(") {
		t.Fatalf("JSON must not be split into interpolation, got: %s", out)
	}
	if !strings.Contains(out, "Verdant") {
		t.Fatalf("expected JSON content in quoted string, got: %s", out)
	}
}

func TestEmitStringLiteral_Interpolation(t *testing.T) {
	tr := NewTranspiler()
	out := emitStringLiteral("Hello {name}", tr)
	if !strings.Contains(out, "name") || !strings.Contains(out, "+") {
		t.Fatalf("expected interpolation expression, got: %s", out)
	}
}

func TestEmitStringLiteral_EscapedNewline(t *testing.T) {
	tr := NewTranspiler()
	out := emitStringLiteral("line one\nline two", tr)
	if !strings.Contains(out, `\n`) {
		t.Fatalf("expected escaped newline in Go string, got: %s", out)
	}
}

func TestEmitStringLiteral_EscapedBraces(t *testing.T) {
	tr := NewTranspiler()
	out := emitStringLiteral("use {{ and }} for literal braces", tr)
	if strings.Contains(out, " + ") {
		t.Fatalf("double braces should not interpolate, got: %s", out)
	}
	if !strings.Contains(out, "{") {
		t.Fatalf("expected literal brace in output, got: %s", out)
	}
}
