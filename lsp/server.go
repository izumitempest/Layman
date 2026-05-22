package lsp

import (
	"encoding/json"
	"fmt"
	"io"
	"layman/compiler"
	"layman/lexer"
	"layman/parser"
	"strings"
)

type Server struct {
	conn      *Connection
	workspace *Workspace
}

func NewServer(r io.Reader) *Server {
	return &Server{
		conn:      NewConnection(r),
		workspace: NewWorkspace(),
	}
}

// Start runs the JSON-RPC main listener loop.
func (s *Server) Start() error {
	for {
		req, err := s.conn.ReadMessage()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		err = s.handleRequest(req)
		if err != nil {
			// Write error response if id is present
			if req.ID != nil {
				resp := Response{
					JsonRPC: "2.0",
					ID:      req.ID,
					Error: &RPCError{
						Code:    -32603,
						Message: err.Error(),
					},
				}
				_ = WriteMessage(resp)
			}
		}
	}
}

type TextDocumentItem struct {
	URI  string `json:"uri"`
	Text string `json:"text"`
}

type DidOpenTextDocumentParams struct {
	TextDocument TextDocumentItem `json:"textDocument"`
}

type TextDocumentContentChangeEvent struct {
	Text string `json:"text"`
}

type DidChangeTextDocumentParams struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	ContentChanges []TextDocumentContentChangeEvent `json:"contentChanges"`
}

type DidCloseTextDocumentParams struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
}

type HoverParams struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	Position Position `json:"position"`
}

type HoverResult struct {
	Contents MarkupContent `json:"contents"`
}

type MarkupContent struct {
	Kind  string `json:"kind"` // "markdown"
	Value string `json:"value"`
}

func (s *Server) handleRequest(req *Request) error {
	switch req.Method {
	case "initialize":
		result := map[string]interface{}{
			"capabilities": map[string]interface{}{
				"textDocumentSync":             1,
				"hoverProvider":                true,
				"documentFormattingProvider":   true,
				"completionProvider": map[string]interface{}{
					"triggerCharacters": []string{" ", ".", "'"},
				},
				"definitionProvider": true,
			},
		}
		resp := Response{
			JsonRPC: "2.0",
			ID:      req.ID,
			Result:  result,
		}
		return WriteMessage(resp)

	case "initialized":
		return nil

	case "textDocument/didOpen":
		var params DidOpenTextDocumentParams
		err := json.Unmarshal(req.Params, &params)
		if err != nil {
			return err
		}
		s.workspace.Put(params.TextDocument.URI, params.TextDocument.Text)
		return nil

	case "textDocument/didChange":
		var params DidChangeTextDocumentParams
		err := json.Unmarshal(req.Params, &params)
		if err != nil {
			return err
		}
		if len(params.ContentChanges) > 0 {
			s.workspace.Put(params.TextDocument.URI, params.ContentChanges[0].Text)
		}
		return nil

	case "textDocument/didClose":
		var params DidCloseTextDocumentParams
		err := json.Unmarshal(req.Params, &params)
		if err != nil {
			return err
		}
		s.workspace.Delete(params.TextDocument.URI)
		return nil

	case "textDocument/hover":
		var params HoverParams
		err := json.Unmarshal(req.Params, &params)
		if err != nil {
			return err
		}

		hoverInfo := s.getHoverInfo(params.TextDocument.URI, params.Position)
		resp := Response{
			JsonRPC: "2.0",
			ID:      req.ID,
			Result: HoverResult{
				Contents: MarkupContent{
					Kind:  "markdown",
					Value: hoverInfo,
				},
			},
		}
		return WriteMessage(resp)

	case "textDocument/completion":
		var params struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position Position `json:"position"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return err
		}
		text, ok := s.workspace.Get(params.TextDocument.URI)
		if !ok {
			return fmt.Errorf("document not found")
		}
		items := CompletionItems(text, params.Position.Line, params.Position.Character)
		resp := Response{JsonRPC: "2.0", ID: req.ID, Result: map[string]interface{}{
			"isIncomplete": false,
			"items":        items,
		}}
		return WriteMessage(resp)

	case "textDocument/definition":
		var params struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position Position `json:"position"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return err
		}
		text, ok := s.workspace.Get(params.TextDocument.URI)
		if !ok {
			return fmt.Errorf("document not found")
		}
		defLine, defChar, defEnd, found := FindDefinition(text, params.TextDocument.URI, params.Position.Line, params.Position.Character)
		if !found {
			return WriteMessage(Response{JsonRPC: "2.0", ID: req.ID, Result: nil})
		}
		resp := Response{JsonRPC: "2.0", ID: req.ID, Result: map[string]interface{}{
			"uri": params.TextDocument.URI,
			"range": map[string]interface{}{
				"start": map[string]int{"line": defLine, "character": defChar},
				"end":   map[string]int{"line": defLine, "character": defEnd},
			},
		}}
		return WriteMessage(resp)

	case "textDocument/formatting":
		var params struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		err := json.Unmarshal(req.Params, &params)
		if err != nil {
			return err
		}

		text, exists := s.workspace.Get(params.TextDocument.URI)
		if !exists {
			return fmt.Errorf("document not found: %s", params.TextDocument.URI)
		}

		formatted := compiler.FormatCode(text)

		lines := strings.Split(text, "\n")
		lastLineIndex := len(lines) - 1
		if lastLineIndex < 0 {
			lastLineIndex = 0
		}
		lastLineLength := 0
		if len(lines) > 0 {
			lastLineLength = len(lines[len(lines)-1])
		}

		type Position struct {
			Line      int `json:"line"`
			Character int `json:"character"`
		}
		type Range struct {
			Start Position `json:"start"`
			End   Position `json:"end"`
		}
		type TextEdit struct {
			Range   Range  `json:"range"`
			NewText string `json:"newText"`
		}

		resp := Response{
			JsonRPC: "2.0",
			ID:      req.ID,
			Result: []TextEdit{
				{
					Range: Range{
						Start: Position{Line: 0, Character: 0},
						End:   Position{Line: lastLineIndex, Character: lastLineLength},
					},
					NewText: formatted,
				},
			},
		}
		return WriteMessage(resp)
	}

	return nil
}

// getHoverInfo parses the source dynamically and matches coordinates to variables, keywords, and functions using TypeInferrer.
func (s *Server) getHoverInfo(uri string, pos Position) string {
	text, exists := s.workspace.Get(uri)
	if !exists {
		return ""
	}

	lines := strings.Split(text, "\n")
	if pos.Line >= len(lines) {
		return ""
	}
	lineText := lines[pos.Line]

	// Extract hovered word boundaries
	word := getWordAtColumn(lineText, pos.Character)
	if word == "" {
		return ""
	}

	// 1. Support hovering over built-in core standard keywords / operators
	switch word {
	case "say":
		return "**say** — Print a message to the screen.\n\nExample: `say \"Hello!\"`"
	case "ask":
		return "**ask** — Ask the user a question and store the answer.\n\nExample: `ask \"Name?\" as name`"
	case "set":
		return "**set** — Give a variable a value (reads like everyday English).\n\nExample: `set score to 10`"
	case "how":
		return "**how to … with …** — Define a function in plain language.\n\nExample: `how to greet with name`"
	case "give":
		return "**give back** — Return a value from a function."
	case "if":
		return "**if … then … otherwise … finish** — Run code only when a condition is true."
	case "fetch":
		return "**fetch from** — Download data from a web address into a variable."
	case "execute", "do":
		return "**execute … with** — Call a function you defined.\n\nExample: `execute factorial with 5`"
	case "pause":
		return "**pause for N seconds** — Wait before continuing."
	case "wait":
		return "**wait for** — Wait until a background task finishes."
	case "json":
		return "**json parsed from** / **json string of** — Convert between text and structured data."
	case "note":
		return "**note:** — A comment. Everything after `note:` on the line is ignored."
	}

	// 2. Perform dynamic Lexing/Parsing & Type Inference mapping in Go
	l := lexer.NewLexer(text)
	tokens, err := l.Tokenize()
	if err == nil {
		p := parser.NewParser(tokens)
		ast, err := p.Parse()
		if err == nil {
			ti := compiler.NewTypeInferrer()
			_ = ti.Infer(ast)

			// Look up variable dynamic type inside TypeInferrer Environment
			if inferredType, exists := ti.Environment[word]; exists {
				var category string
				var desc string

				switch inferredType {
				case "float64":
					category = "Number (IEEE 754 float64)"
					desc = "Supports arithmetic arithmetic operators (+, -, *, /) and modulo what remains from."
				case "string":
					category = "String (Text)"
					desc = "UTF-8 encoded string. Supports concatenation via the 'plus' operator."
				case "bool":
					category = "Boolean (true/false)"
					desc = "Conditional boolean value used in repeat while / if blocks."
				case "[]interface{}":
					category = "List (a list containing)"
					desc = "Sequential elements slice. Access items using `item INDEX from LIST`."
				case "map[string]interface{}":
					category = "Object (an object where)"
					desc = "Static map containing properties. Access values using `'s` or `’s`."
				case "chan interface{}":
					category = "Task Handle (chan interface{})"
					desc = "Background goroutine thread handle. Join using `wait for`."
				case "func":
					category = "Function Closure"
					desc = "Executable layman block containing local variable scopes."
				default:
					category = "Dynamic value"
					desc = "Resolved dynamically."
				}

				return fmt.Sprintf("### ⚡ Layman Variable\n**Name**: `%s`\n**Inferred Type**: `%s`\n\n%s", word, category, desc)
			}
		}
	}

	return ""
}

func getWordAtColumn(line string, col int) string {
	if col >= len(line) {
		return ""
	}

	// Find starting boundary
	start := col
	for start > 0 && isWordChar(line[start-1]) {
		start--
	}

	// Find ending boundary
	end := col
	for end < len(line) && isWordChar(line[end]) {
		end++
	}

	if start >= end {
		return ""
	}

	return line[start:end]
}

func isWordChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}
