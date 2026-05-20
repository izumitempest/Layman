package lsp

import (
	"context"
	"fmt"
	"layman/compiler"
	"layman/lexer"
	"layman/parser"
	"sync"
	"time"
)

type Workspace struct {
	mu        sync.RWMutex
	documents map[string]string
	cancels   map[string]context.CancelFunc
}

func NewWorkspace() *Workspace {
	return &Workspace{
		documents: make(map[string]string),
		cancels:   make(map[string]context.CancelFunc),
	}
}

func (w *Workspace) Put(uri string, text string) {
	w.mu.Lock()
	w.documents[uri] = text
	w.mu.Unlock()

	// Trigger real-time concurrent AST diagnostics
	w.TriggerDiagnostics(uri, text)
}

func (w *Workspace) Get(uri string) (string, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	val, ok := w.documents[uri]
	return val, ok
}

func (w *Workspace) Delete(uri string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.documents, uri)
	if cancel, ok := w.cancels[uri]; ok {
		cancel()
		delete(w.cancels, uri)
	}
}

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"` // 1 = Error
	Message  string `json:"message"`
}

type PublishDiagnosticsParams struct {
	URI         string       `json:"uri"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

func (w *Workspace) TriggerDiagnostics(uri string, text string) {
	w.mu.Lock()
	// Cancel any active stale parsing thread for this document
	if cancel, ok := w.cancels[uri]; ok {
		cancel()
	}

	ctx, cancel := context.WithCancel(context.Background())
	w.cancels[uri] = cancel
	w.mu.Unlock()

	// Run validation asynchronously in a goroutine
	go func() {
		// Small debounce to avoid choking CPU during continuous rapid keystrokes
		select {
		case <-time.After(50 * time.Millisecond):
		case <-ctx.Done():
			return
		}

		diagnostics := []Diagnostic{}

		// 1. Lexical Scanner
		l := lexer.NewLexer(text)
		tokens, err := l.Tokenize()
		if err != nil {
			diagnostics = append(diagnostics, parseErrorToDiagnostic(err, text))
		} else {
			// 2. Parser
			p := parser.NewParser(tokens)
			ast, err := p.Parse()
			if err != nil {
				diagnostics = append(diagnostics, parseErrorToDiagnostic(err, text))
			} else {
				// 3. TypeInferrer
				ti := compiler.NewTypeInferrer()
				err = ti.Infer(ast)
				if err != nil {
					diagnostics = append(diagnostics, parseErrorToDiagnostic(err, text))
				}
			}
		}

		// Double-check cancellation before writing to Stdout
		if ctx.Err() != nil {
			return
		}

		// Publish Diagnostics back to VS Code
		notification := Notification{
			JsonRPC: "2.0",
			Method:  "textDocument/publishDiagnostics",
			Params: PublishDiagnosticsParams{
				URI:         uri,
				Diagnostics: diagnostics,
			},
		}
		_ = WriteMessage(notification)
	}()
}

// parseErrorToDiagnostic extracts Line and Column from error strings and maps them to zero-indexed LSP ranges.
func parseErrorToDiagnostic(err error, text string) Diagnostic {
	msg := err.Error()
	line := 1
	col := 1

	// Extract standard compiler error coords: "at line X, col Y" or similar
	_, _ = fmt.Sscanf(msg, "Parser error: Expected newline after statement at line %d, col %d", &line, &col)
	_, _ = fmt.Sscanf(msg, "Lexer error: Unexpected character '%*c' at line %d, col %d", &line, &col)
	_, _ = fmt.Sscanf(msg, "Static Type Conflict: %*s at line %d, col %d", &line, &col)

	// Fallback regex scanner if Sscanf doesn't match perfectly
	if line == 1 && col == 1 {
		// Just parse first line/column mention
		var lParsed, cParsed int
		n, _ := fmt.Sscanf(msg, "%*s line %d, col %d", &lParsed, &cParsed)
		if n == 2 {
			line = lParsed
			col = cParsed
		}
	}

	// LSP coordinates are zero-indexed
	lspLine := line - 1
	if lspLine < 0 {
		lspLine = 0
	}
	lspCol := col - 1
	if lspCol < 0 {
		lspCol = 0
	}

	return Diagnostic{
		Range: Range{
			Start: Position{Line: lspLine, Character: lspCol},
			End:   Position{Line: lspLine, Character: lspCol + 5}, // Highlight 5 chars as a visual indicator
		},
		Severity: 1, // Error
		Message:  msg,
	}
}
