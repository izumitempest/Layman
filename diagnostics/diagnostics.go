// Package diagnostics analyzes DVN source and returns errors and deprecation warnings.
package diagnostics

import (
	"fmt"
	"layman/compiler"
	"layman/lexer"
	"layman/parser"
	"path/filepath"
)

// Severity matches LSP DiagnosticSeverity where possible.
type Severity int

const (
	SeverityError Severity = 1
	SeverityWarning Severity = 2
	SeverityHint Severity = 3
)

// Diagnostic is a single compile-time issue with 1-based line/column (DVN source).
type Diagnostic struct {
	Line     int
	Column   int
	EndLine  int
	EndColumn int
	Message  string
	Severity Severity
	Code     string
}

// AnalyzeOptions controls how deep analysis runs.
type AnalyzeOptions struct {
	// FilePath enables link + transpile checks when set (must exist on disk for imports).
	FilePath string
	// FullProgram runs linker and transpiler when FilePath is set.
	FullProgram bool
}

// Analyze returns lexer/parser issues, deprecation warnings, and optional link/transpile errors.
func Analyze(content string, opts AnalyzeOptions) []Diagnostic {
	var out []Diagnostic

	l := lexer.NewLexer(content)
	tokens, err := l.Tokenize()
	out = append(out, lexerWarningsToDiagnostics(l.Warnings())...)
	if err != nil {
		out = append(out, Diagnostic{
			Line: 1, Column: 1,
			Message: err.Error(),
			Severity: SeverityError,
			Code: "lexer-error",
		})
		return out
	}

	p := parser.NewParser(tokens)
	_, err = p.Parse()
	if err != nil {
		out = append(out, Diagnostic{
			Line: 1, Column: 1,
			Message: err.Error(),
			Severity: SeverityError,
			Code: "parse-error",
		})
		return out
	}

	if opts.FullProgram && opts.FilePath != "" {
		linker := compiler.NewLinker()
		ast, err := linker.Link(opts.FilePath)
		if err != nil {
			out = append(out, Diagnostic{
				Line: 1, Column: 1,
				Message: err.Error(),
				Severity: SeverityError,
				Code: "link-error",
			})
			return out
		}
		tr := compiler.NewTranspiler()
		if _, err := tr.Transpile(ast); err != nil {
			out = append(out, Diagnostic{
				Line: 1, Column: 1,
				Message: err.Error(),
				Severity: SeverityError,
				Code: "transpile-error",
			})
		}
	}

	return out
}

func lexerWarningsToDiagnostics(warns []lexer.Warning) []Diagnostic {
	out := make([]Diagnostic, 0, len(warns))
	for _, w := range warns {
		out = append(out, Diagnostic{
			Line: w.Line, Column: w.Column,
			EndLine: w.Line, EndColumn: w.Column + len(w.Alias),
			Message: w.Message,
			Severity: SeverityWarning,
			Code: "deprecated-syntax",
		})
	}
	return out
}

// FormatErrorLine returns a human-readable location prefix for CLI output.
func FormatErrorLine(d Diagnostic, file string) string {
	if file == "" {
		file = "<input>"
	}
	return fmt.Sprintf("%s:%d:%d: %s", filepath.Base(file), d.Line, d.Column, d.Message)
}
