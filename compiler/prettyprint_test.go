package compiler

import (
	"layman/lexer"
	"layman/parser"
	"strings"
	"testing"
)

func TestPrettyPrintFactorialStyle(t *testing.T) {
	src := `how to f with n
if n is equal to 0 then
give back 1
finish
finish`
	l := lexer.NewLexer(src)
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	ast, err := parser.NewParser(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	out := PrettyPrint(ast)
	if !strings.Contains(out, "how to f with n") {
		t.Fatalf("expected function header, got:\n%s", out)
	}
	if !strings.Contains(out, "give back") {
		t.Fatalf("expected give back, got:\n%s", out)
	}
}

func TestFormatCodeUsesAST(t *testing.T) {
	src := `set x to 1
say x`
	out := FormatCode(src)
	if !strings.Contains(out, "set x to 1") {
		t.Fatalf("formatted output missing statement: %q", out)
	}
}
