package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTranspileHelloGolden(t *testing.T) {
	root := filepath.Join("..", "tests")
	path := filepath.Join(root, "hello.dvn")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read hello.dvn: %v", err)
	}

	lk := NewLinker()
	ast, err := lk.Link(path)
	if err != nil {
		t.Fatalf("link: %v", err)
	}
	tr := NewTranspiler()
	goCode, err := tr.Transpile(ast)
	if err != nil {
		t.Fatalf("transpile: %v", err)
	}

	mustContain := []string{
		"package main",
		`fmt.Println`,
		"Hello, World!",
	}
	for _, sub := range mustContain {
		if !strings.Contains(goCode, sub) {
			t.Errorf("transpiled hello.dvn missing %q", sub)
		}
	}
	_ = content
}

func TestTranspileJSONStringNotBroken(t *testing.T) {
	path := filepath.Join("..", "tests", "test_async_json.dvn")
	lk := NewLinker()
	ast, err := lk.Link(path)
	if err != nil {
		t.Fatalf("link: %v", err)
	}
	tr := NewTranspiler()
	goCode, err := tr.Transpile(ast)
	if err != nil {
		t.Fatalf("transpile: %v", err)
	}
	if strings.Contains(goCode, `to_str("name"`) {
		t.Error("JSON in string literal must not be parsed as interpolation")
	}
	if !strings.Contains(goCode, "Verdant") {
		t.Error("expected JSON string content in generated Go")
	}
}

func TestTranspileFactorialGolden(t *testing.T) {
	path := filepath.Join("..", "tests", "test_factorial.dvn")
	lk := NewLinker()
	ast, err := lk.Link(path)
	if err != nil {
		t.Fatalf("link: %v", err)
	}
	tr := NewTranspiler()
	goCode, err := tr.Transpile(ast)
	if err != nil {
		t.Fatalf("transpile: %v", err)
	}
	if !strings.Contains(goCode, "factorial") {
		t.Error("expected factorial function in generated Go")
	}
}
