package lsp

import (
	"layman/lexer"
	"layman/parser"
	"regexp"
	"strings"
)

// Symbol describes a name defined or used in a document.
type Symbol struct {
	Name      string
	Kind      string // "function", "variable", "keyword"
	Line      int    // 0-based
	Character int
	EndChar   int
	IsDef     bool
}

var laymanKeywords = []string{
	"say", "ask", "set", "let", "keep", "if", "then", "otherwise", "else", "finish", "end",
	"how", "to", "with", "using", "give", "back", "return", "execute", "do", "repeat", "while",
	"for", "every", "number", "from", "attempt", "on", "error", "verify", "that", "ensure",
	"plus", "minus", "times", "divided", "by", "and", "or", "not", "true", "false", "nothing",
	"increase", "decrease", "pause", "wait", "fetch", "note",
}

// AnalyzeDocument collects symbols and parse errors for LSP features.
func AnalyzeDocument(text string) (symbols []Symbol, parseErr error) {
	symbols = collectSymbolsFromSource(text)

	l := lexer.NewLexer(text)
	tokens, err := l.Tokenize()
	if err != nil {
		return symbols, err
	}
	p := parser.NewParser(tokens)
	_, err = p.Parse()
	return symbols, err
}

func collectSymbolsFromSource(text string) []Symbol {
	var out []Symbol
	lines := strings.Split(text, "\n")

	defPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)^\s*how\s+to\s+(\w+)`),
		regexp.MustCompile(`(?i)^\s*to\s+(\w+)`),
		regexp.MustCompile(`(?i)^\s*set\s+(\w+)\s+to\b`),
		regexp.MustCompile(`(?i)^\s*let\s+(\w+)\s+be\b`),
		regexp.MustCompile(`(?i)^\s*keep\s+(\w+)\s+as\b`),
	}

	for lineIdx, line := range lines {
		for _, re := range defPatterns {
			loc := re.FindStringSubmatchIndex(line)
			if loc == nil || len(loc) < 4 {
				continue
			}
			name := line[loc[2]:loc[3]]
			out = append(out, Symbol{
				Name:      name,
				Kind:      symbolKind(re, name),
				Line:      lineIdx,
				Character: loc[2],
				EndChar:   loc[3],
				IsDef:     true,
			})
		}
	}
	return out
}

func symbolKind(re *regexp.Regexp, _ string) string {
	pat := re.String()
	if strings.Contains(pat, "how") || strings.Contains(pat, `\sto\s`) {
		return "function"
	}
	return "variable"
}

// CompletionItems returns keywords and in-file definitions for completion at a position.
func CompletionItems(text string, line, character int) []map[string]interface{} {
	symbols, _ := AnalyzeDocument(text)
	prefix := wordPrefixAt(text, line, character)

	var items []map[string]interface{}
	seen := map[string]bool{}

	add := func(label, kind, detail string) {
		if seen[label] {
			return
		}
		if prefix != "" && !strings.HasPrefix(label, prefix) {
			return
		}
		seen[label] = true
		items = append(items, map[string]interface{}{
			"label":  label,
			"kind":   completionKindNumber(kind),
			"detail": detail,
		})
	}

	for _, kw := range laymanKeywords {
		add(kw, "Keyword", "Layman keyword")
	}

	for _, sym := range symbols {
		if !sym.IsDef {
			continue
		}
		kind := 6 // Variable
		if sym.Kind == "function" {
			kind = 3
		}
		add(sym.Name, completionKindName(kind), sym.Kind+" in this file")
	}

	return items
}

func completionKindName(k int) string {
	switch k {
	case 3:
		return "Function"
	case 6:
		return "Variable"
	default:
		return "Keyword"
	}
}

// completionKindNumber returns LSP CompletionItemKind.
func completionKindNumber(label string) int {
	switch label {
	case "Function":
		return 3
	case "Variable":
		return 6
	default:
		return 14
	}
}

// FindDefinition locates the definition of the word at the given position.
func FindDefinition(text, uri string, line, character int) (defLine, defChar, defEnd int, ok bool) {
	word := wordAt(text, line, character)
	if word == "" {
		return 0, 0, 0, false
	}

	symbols, _ := AnalyzeDocument(text)
	for _, sym := range symbols {
		if sym.IsDef && sym.Name == word {
			return sym.Line, sym.Character, sym.EndChar, true
		}
	}
	return 0, 0, 0, false
}

func wordAt(text string, line, character int) string {
	lines := strings.Split(text, "\n")
	if line < 0 || line >= len(lines) {
		return ""
	}
	return getWordAtColumn(lines[line], character)
}

func wordPrefixAt(text string, line, character int) string {
	lines := strings.Split(text, "\n")
	if line < 0 || line >= len(lines) {
		return ""
	}
	lineText := lines[line]
	if character > len(lineText) {
		character = len(lineText)
	}
	start := character
	for start > 0 && isWordChar(lineText[start-1]) {
		start--
	}
	return lineText[start:character]
}
