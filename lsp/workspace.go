package lsp

import (
	"context"
	"fmt"
	"layman/diagnostics"
	"net/url"
	"path/filepath"
	"strings"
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
	_ = WriteMessage(Notification{
		JsonRPC: "2.0",
		Method:  "textDocument/publishDiagnostics",
		Params: PublishDiagnosticsParams{
			URI:         uri,
			Diagnostics: []Diagnostic{},
		},
	})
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
	Severity int    `json:"severity"` // 1=Error, 2=Warning, 3=Hint
	Message  string `json:"message"`
	Code     string `json:"code,omitempty"`
	Source   string `json:"source,omitempty"`
}

type PublishDiagnosticsParams struct {
	URI         string       `json:"uri"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

func (w *Workspace) TriggerDiagnostics(uri string, text string) {
	w.mu.Lock()
	if cancel, ok := w.cancels[uri]; ok {
		cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.cancels[uri] = cancel
	w.mu.Unlock()

	go func() {
		select {
		case <-time.After(80 * time.Millisecond):
		case <-ctx.Done():
			return
		}

		filePath := uriToFilePath(uri)
		opts := diagnostics.AnalyzeOptions{FilePath: filePath}
		if filePath != "" {
			opts.FullProgram = true
		}
		issues := diagnostics.Analyze(text, opts)
		if ctx.Err() != nil {
			return
		}

		lspDiags := make([]Diagnostic, 0, len(issues))
		for _, d := range issues {
			lspDiags = append(lspDiags, laymanToLSPDiagnostic(d, text))
		}

		_ = WriteMessage(Notification{
			JsonRPC: "2.0",
			Method:  "textDocument/publishDiagnostics",
			Params: PublishDiagnosticsParams{
				URI:         uri,
				Diagnostics: lspDiags,
			},
		})
	}()
}

func uriToFilePath(uri string) string {
	if strings.HasPrefix(uri, "file://") {
		u, err := url.Parse(uri)
		if err != nil {
			return ""
		}
		p, err := url.PathUnescape(u.Path)
		if err != nil {
			return ""
		}
		return filepath.FromSlash(p)
	}
	return ""
}

func laymanToLSPDiagnostic(d diagnostics.Diagnostic, text string) Diagnostic {
	line := d.Line - 1
	if line < 0 {
		line = 0
	}
	col := d.Column - 1
	if col < 0 {
		col = 0
	}

	endLine := d.EndLine - 1
	if endLine < line {
		endLine = line
	}
	endCol := d.EndColumn - 1
	if endCol <= col {
		endCol = col + 8
	}

	lines := strings.Split(text, "\n")
	if line < len(lines) && endCol > len(lines[line]) {
		endCol = len(lines[line])
	}

	severity := 1
	switch d.Severity {
	case diagnostics.SeverityWarning:
		severity = 2
	case diagnostics.SeverityHint:
		severity = 3
	}

	return Diagnostic{
		Range: Range{
			Start: Position{Line: line, Character: col},
			End:   Position{Line: endLine, Character: endCol},
		},
		Severity: severity,
		Message:  d.Message,
		Code:     d.Code,
		Source:   "layman",
	}
}

// parseErrorToDiagnostic maps legacy error strings to LSP ranges (kept for compatibility).
func parseErrorToDiagnostic(err error, text string) Diagnostic {
	msg := err.Error()
	line := 1
	col := 1
	_, _ = fmt.Sscanf(msg, "Parser error: Expected newline after statement at line %d, col %d", &line, &col)
	_, _ = fmt.Sscanf(msg, "Unexpected character '%*c' at line %d, col %d", &line, &col)
	return laymanToLSPDiagnostic(diagnostics.Diagnostic{
		Line: line, Column: col,
		Message: msg,
		Severity: diagnostics.SeverityError,
		Code: "parse-error",
	}, text)
}
