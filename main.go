package main

import (
	"fmt"
	"layman/compiler"
	"layman/lexer"
	"layman/lsp"
	"layman/parser"
	"layman/testrunner"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	command := os.Args[1]

	switch command {
	case "run":
		if len(os.Args) < 3 {
			fmt.Println("Error: Missing file path for 'run' command.")
			fmt.Println("Usage: layman run <script.dvn>")
			os.Exit(1)
		}
		runScript(os.Args[2])

	case "build":
		if len(os.Args) < 3 {
			fmt.Println("Error: Missing file path for 'build' command.")
			fmt.Println("Usage: layman build <script.dvn>")
			os.Exit(1)
		}
		buildScript(os.Args[2])

	case "fmt", "format":
		if len(os.Args) < 3 {
			fmt.Println("Error: Missing file path for 'fmt' command.")
			fmt.Println("Usage: layman fmt <script.dvn> [-w/--write]")
			os.Exit(1)
		}
		writeBack := false
		if len(os.Args) >= 4 && (os.Args[3] == "-w" || os.Args[3] == "--write") {
			writeBack = true
		}
		formatScript(os.Args[2], writeBack)

	case "lsp":
		startLSP()

	case "test":
		runTests()

	case "help":
		printHelp()

	default:
		fmt.Printf("Error: Unknown command '%s'\n", command)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("⚡ The Layman Language Toolchain (Go-Powered)")
	fmt.Println("Usage: layman <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  run <script.dvn>           Transpiles, compiles, and executes script immediately")
	fmt.Println("  build <script.dvn>         Transpiles and compiles script into a native standalone binary")
	fmt.Println("  fmt <script.dvn> [-w]      Formats and colorizes code (pass -w/--write to overwrite file)")
	fmt.Println("  lsp                        Starts the native Language Server over standard I/O")
	fmt.Println("  test                       Run .dvn scripts in tests/ (see tests/test_manifest.json)")
	fmt.Println("  help                       Displays this help menu")
}

func findTestsDir() string {
	wd, err := os.Getwd()
	if err != nil {
		return "tests"
	}
	for _, rel := range []string{"tests", filepath.Join("..", "tests")} {
		p := filepath.Join(wd, rel)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return filepath.Join(wd, "tests")
}

func runTests() {
	requireGoToolchain()
	testsDir := findTestsDir()
	laymanBin, err := os.Executable()
	if err != nil {
		laymanBin = "./layman"
	}

	manifest, err := testrunner.LoadManifest(testsDir)
	if err != nil {
		fmt.Printf("Failed to load test manifest: %v\n", err)
		os.Exit(1)
	}

	results, err := testrunner.Run(testsDir, laymanBin, manifest)
	if err != nil {
		fmt.Printf("Test runner error: %v\n", err)
		os.Exit(1)
	}

	passed := 0
	for _, r := range results {
		if r.OK {
			passed++
			fmt.Printf("  ok  %s\n", r.Script)
		} else {
			fmt.Printf("  FAIL %s\n", r.Script)
			if r.Err != "" {
				fmt.Printf("       %s\n", r.Err)
			}
		}
	}

	failed := testrunner.Failed(results)
	fmt.Printf("\n%d passed, %d failed (%d skipped)\n", passed, len(failed), len(manifest.Skip))
	if len(failed) > 0 {
		os.Exit(1)
	}
}

func requireGoToolchain() {
	if _, err := exec.LookPath("go"); err != nil {
		fmt.Println("Error: Go is not installed or not on PATH.")
		fmt.Println("Install Go from https://go.dev/dl/ — layman run and layman build transpile to Go and invoke the Go toolchain.")
		os.Exit(1)
	}
}

func runScript(filePath string) {
	requireGoToolchain()
	goCode, err := compileToGo(filePath)
	if err != nil {
		fmt.Printf("Compilation failed: %v\n", err)
		os.Exit(1)
	}

	tmpFile, err := os.CreateTemp("", "layman_run_*.go")
	if err != nil {
		fmt.Printf("Failed to create temporary Go build file: %v\n", err)
		os.Exit(1)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)
	if _, err = tmpFile.Write([]byte(goCode)); err != nil {
		fmt.Printf("Failed to write temporary Go build file: %v\n", err)
		os.Exit(1)
	}
	if err = tmpFile.Close(); err != nil {
		fmt.Printf("Failed to close temporary Go build file: %v\n", err)
		os.Exit(1)
	}

	// Execute go run
	cmd := exec.Command("go", "run", tmpPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	err = cmd.Run()
	if err != nil {
		os.Exit(1)
	}
}

func buildScript(filePath string) {
	requireGoToolchain()
	goCode, err := compileToGo(filePath)
	if err != nil {
		fmt.Printf("Compilation failed: %v\n", err)
		os.Exit(1)
	}

	baseName := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	goFile := baseName + ".layman.go"

	err = os.WriteFile(goFile, []byte(goCode), 0644)
	if err != nil {
		fmt.Printf("Failed to write Go source file: %v\n", err)
		os.Exit(1)
	}
	defer os.Remove(goFile)

	fmt.Printf("Compiling native machine binary '%s'...\n", baseName)
	cmd := exec.Command("go", "build", "-o", baseName, goFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Run()
	if err != nil {
		fmt.Println("Native machine compilation failed.")
		os.Exit(1)
	}

	fmt.Printf("Successfully built standalone executable: ./%s\n", baseName)
}

func compileToGo(filePath string) (string, error) {
	// Step 1: Recursively link and merge files into a unified AST
	linker := compiler.NewLinker()
	ast, err := linker.Link(filePath)
	if err != nil {
		return "", err
	}

	// Step 2: Go transpilation & static type inference check
	transpiler := compiler.NewTranspiler()
	goCode, err := transpiler.Transpile(ast)
	if err != nil {
		return "", fmt.Errorf("Transpilation error: %w", err)
	}

	return goCode, nil
}

func startLSP() {
	server := lsp.NewServer(os.Stdin)
	err := server.Start()
	if err != nil {
		fmt.Fprintf(os.Stderr, "LSP server error: %v\n", err)
		os.Exit(1)
	}
}

func formatScript(filePath string, writeBack bool) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Failed to read file: %v\n", err)
		os.Exit(1)
	}

	// Validate syntax via Lexer and Parser first to avoid corrupting files on syntax errors
	l := lexer.NewLexer(string(content))
	tokens, err := l.Tokenize()
	if err != nil {
		fmt.Printf("Formatting aborted: Lexer error: %v\n", err)
		os.Exit(1)
	}
	p := parser.NewParser(tokens)
	_, err = p.Parse()
	if err != nil {
		fmt.Printf("Formatting aborted: Parser error: %v\n", err)
		os.Exit(1)
	}

	formatted := compiler.FormatCode(string(content))

	if writeBack {
		tmpPath := filePath + ".tmp"
		err = os.WriteFile(tmpPath, []byte(formatted), 0644)
		if err != nil {
			fmt.Printf("Failed to write temporary formatting file: %v\n", err)
			os.Exit(1)
		}
		err = os.Rename(tmpPath, filePath)
		if err != nil {
			fmt.Printf("Failed to apply formatting atomically: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Successfully formatted: %s\n", filePath)
	} else {
		colorized := compiler.ColorizeCode(formatted)
		fmt.Print(colorized)
	}
}
