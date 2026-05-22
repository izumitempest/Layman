package compiler

import (
	"layman/lexer"
	"layman/parser"
	"regexp"
	"strings"
)

// FormatCode formats DVN source. Uses the AST pretty-printer when the file parses cleanly.
func FormatCode(code string) string {
	l := lexer.NewLexer(code)
	tokens, err := l.Tokenize()
	if err == nil {
		p := parser.NewParser(tokens)
		ast, err := p.Parse()
		if err == nil && ast != nil {
			return PrettyPrint(ast)
		}
	}
	return formatCodeLegacy(code)
}

// formatCodeLegacy applies line-based indentation when parsing fails.
func formatCodeLegacy(code string) string {
	lines := strings.Split(code, "\n")
	var formattedLines []string
	indentVal := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			formattedLines = append(formattedLines, "")
			continue
		}

		// Handle comments separately to not affect block logic, but indent them
		isComment := strings.HasPrefix(trimmed, "note:") || strings.HasPrefix(trimmed, "#")
		isCloser := !isComment && (strings.HasPrefix(trimmed, "end") || strings.HasPrefix(trimmed, "finish"))
		isMidBranch := !isComment && (strings.HasPrefix(trimmed, "else") ||
			strings.HasPrefix(trimmed, "otherwise") ||
			strings.HasPrefix(trimmed, "on error") ||
			strings.HasPrefix(trimmed, "if it is"))

		if isCloser {
			indentVal--
			if indentVal < 0 {
				indentVal = 0
			}
		}

		// Calculate indentation for the current line
		currentIndent := indentVal
		if isMidBranch && currentIndent > 0 {
			currentIndent--
		}

		formattedLine := strings.Repeat("    ", currentIndent) + trimmed
		formattedLines = append(formattedLines, formattedLine)

		// Check for openers to indent subsequent lines
		if !isComment {
			isOpener := strings.HasPrefix(trimmed, "how to ") ||
				strings.HasPrefix(trimmed, "to ") ||
				strings.HasPrefix(trimmed, "keep going while ") ||
				strings.HasPrefix(trimmed, "repeat while ") ||
				strings.HasPrefix(trimmed, "for every number ") ||
				strings.HasPrefix(trimmed, "attempt") ||
				strings.HasPrefix(trimmed, "verify that") ||
				strings.HasPrefix(trimmed, "check ") ||
				(strings.HasPrefix(trimmed, "if ") && strings.Contains(trimmed, " then"))

			if isOpener {
				indentVal++
			}
		}
	}

	return strings.Join(formattedLines, "\n")
}

// ColorizeCode returns an ANSI highlighted string for the terminal representation of DVN.
func ColorizeCode(code string) string {
	const (
		ColorReset   = "\033[0m"
		ColorKeyword = "\033[1;35m" // Bold Magenta
		ColorString  = "\033[32m"   // Green
		ColorNumber  = "\033[33m"   // Yellow
		ColorBool    = "\033[36m"   // Cyan
		ColorComment = "\033[90m"   // Gray
	)

	// Regexp helpers
	commentRegex := regexp.MustCompile(`^(note:.*|#.*)`)
	stringRegex := regexp.MustCompile(`^"([^"\\]|\\.)*"`)
	numberRegex := regexp.MustCompile(`^[0-9]+(\.[0-9]+)?`)
	
	// DVN keywords
	keywords := map[string]bool{
		"let": true, "be": true, "is": true, "keep": true, "as": true, "say": true,
		"ask": true, "how": true, "to": true, "using": true, "return": true,
		"give": true, "back": true, "if": true, "then": true, "else": true,
		"otherwise": true, "end": true, "finish": true, "attempt": true,
		"on": true, "error": true, "verify": true, "that": true, "ensure": true,
		"increase": true, "decrease": true, "by": true, "add": true, "make": true,
		"check": true, "repeat": true, "while": true, "going": true, "for": true,
		"every": true, "number": true, "from": true, "borrow": true, "into": true,
		"with": true, "set": true, "lock": true, "getting": true, "output": true,
		"plus": true, "minus": true, "times": true, "divided": true, "what": true,
		"remains": true, "power": true, "and": true, "or": true,
	}

	var sb strings.Builder
	runes := []rune(code)
	i := 0
	n := len(runes)

	for i < n {
		// 1. Match Comments
		rem := string(runes[i:])
		if loc := commentRegex.FindStringIndex(rem); loc != nil && loc[0] == 0 {
			match := rem[loc[0]:loc[1]]
			sb.WriteString(ColorComment + match + ColorReset)
			i += len([]rune(match))
			continue
		}

		// 2. Match Strings
		if loc := stringRegex.FindStringIndex(rem); loc != nil && loc[0] == 0 {
			match := rem[loc[0]:loc[1]]
			sb.WriteString(ColorString + match + ColorReset)
			i += len([]rune(match))
			continue
		}

		// 3. Match Numbers
		if loc := numberRegex.FindStringIndex(rem); loc != nil && loc[0] == 0 {
			match := rem[loc[0]:loc[1]]
			sb.WriteString(ColorNumber + match + ColorReset)
			i += len([]rune(match))
			continue
		}

		// 4. Match Words (Identifiers & Keywords)
		char := runes[i]
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || char == '_' {
			start := i
			for i < n && ((runes[i] >= 'a' && runes[i] <= 'z') || (runes[i] >= 'A' && runes[i] <= 'Z') || (runes[i] >= '0' && runes[i] <= '9') || runes[i] == '_') {
				i++
			}
			word := string(runes[start:i])
			if keywords[strings.ToLower(word)] {
				sb.WriteString(ColorKeyword + word + ColorReset)
			} else if word == "true" || word == "false" || word == "nothing" || word == "empty" {
				sb.WriteString(ColorBool + word + ColorReset)
			} else {
				sb.WriteString(word)
			}
			continue
		}

		// Default: print character
		sb.WriteRune(char)
		i++
	}

	return sb.String()
}
