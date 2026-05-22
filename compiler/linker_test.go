package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinker_ModuleResolutionAndIsolation(t *testing.T) {
	// Create a temporary directory for test modules
	tmpDir, err := os.MkdirTemp("", "layman_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create module A: math.dvn
	mathPath := filepath.Join(tmpDir, "math.dvn")
	mathCode := `let counter be 1.000000
to increment
    increase counter by 1.000000
    say counter
end`
	if err := os.WriteFile(mathPath, []byte(mathCode), 0644); err != nil {
		t.Fatalf("failed to write math.dvn: %v", err)
	}

	// Create module B: string_utils.dvn
	strPath := filepath.Join(tmpDir, "string_utils.dvn")
	strCode := `let counter be 100.000000
to print_counter
    say counter
end`
	if err := os.WriteFile(strPath, []byte(strCode), 0644); err != nil {
		t.Fatalf("failed to write string_utils.dvn: %v", err)
	}

	// Create main: main.dvn importing math and string_utils
	mainPath := filepath.Join(tmpDir, "main.dvn")
	mainCode := `use everything from "math.dvn"
use everything from "string_utils.dvn"
let counter be 5.000000
do increment
do print_counter
say counter`
	if err := os.WriteFile(mainPath, []byte(mainCode), 0644); err != nil {
		t.Fatalf("failed to write main.dvn: %v", err)
	}

	// Link modules
	linker := NewLinker()
	ast, err := linker.Link(mainPath)
	if err != nil {
		t.Fatalf("linking failed: %v", err)
	}

	// Transpile linked AST
	transpiler := NewTranspiler()
	goCode, err := transpiler.Transpile(ast)
	if err != nil {
		t.Fatalf("transpilation failed: %v", err)
	}

	// Verify that variable names are correctly isolated via namespaces
	expectedMangledVars := []string{
		"math_counter",
		"math_increment",
		"string_utils_counter",
		"string_utils_print_counter",
	}

	for _, v := range expectedMangledVars {
		if !strings.Contains(goCode, v) {
			t.Errorf("expected transpiled code to contain mangled variable %q, but it did not", v)
		}
	}

	// Main file variable 'counter' should not be mangled
	if !strings.Contains(goCode, "counter := 5.000000") {
		t.Errorf("expected transpiled code to contain local main counter variable declaration, but it did not")
	}
}

func TestLinker_CircularDependency(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "layman_test_cycle_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create module A: a.dvn importing b.dvn
	aPath := filepath.Join(tmpDir, "a.dvn")
	aCode := `use everything from "b.dvn"
let x be 1`
	if err := os.WriteFile(aPath, []byte(aCode), 0644); err != nil {
		t.Fatalf("failed to write a.dvn: %v", err)
	}

	// Create module B: b.dvn importing a.dvn
	bPath := filepath.Join(tmpDir, "b.dvn")
	bCode := `use everything from "a.dvn"
let y be 2`
	if err := os.WriteFile(bPath, []byte(bCode), 0644); err != nil {
		t.Fatalf("failed to write b.dvn: %v", err)
	}

	linker := NewLinker()
	_, err = linker.Link(aPath)
	if err == nil {
		t.Fatalf("expected error on circular dependency, but linking succeeded")
	}

	expectedErr := "Circular Dependency Detected"
	if !strings.Contains(err.Error(), expectedErr) {
		t.Errorf("expected error message to contain %q, but got %q", expectedErr, err.Error())
	}
}
