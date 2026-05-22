package compiler

import (
	"fmt"
	"layman/parser"
	"strconv"
	"strings"
	"unicode"
)

// emitStringLiteral converts a DVN string value to a Go string expression.
// Only `{expression}` segments with valid Layman expressions become interpolation;
// literal braces (e.g. JSON) stay in the string.
func emitStringLiteral(v string, transpiler *Transpiler) string {
	if !strings.Contains(v, "{") {
		return strconv.Quote(v)
	}

	var parts []string
	var args []string
	var argNodes []parser.Node
	runes := []rune(v)
	inBrace := false
	var currentPart []rune
	var currentExpr []rune

	flushPart := func() {
		if len(currentPart) > 0 {
			parts = append(parts, string(currentPart))
			currentPart = nil
		}
	}

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		// Escaped "{{" → literal "{"
		if r == '{' && i+1 < len(runes) && runes[i+1] == '{' {
			currentPart = append(currentPart, '{')
			i++
			continue
		}
		// Escaped "}}" → literal "}"
		if r == '}' && i+1 < len(runes) && runes[i+1] == '}' {
			currentPart = append(currentPart, '}')
			i++
			continue
		}

		if r == '{' && !inBrace {
			inBrace = true
			flushPart()
			continue
		}
		if r == '}' && inBrace {
			inBrace = false
			exprStr := strings.TrimSpace(string(currentExpr))
			currentExpr = nil
			if shouldInterpolate(exprStr) {
				exprNode, err := parseStringExpr(exprStr)
				if err == nil && exprNode != nil {
					transpiledExpr := exprNode.Accept(transpiler).(string)
					args = append(args, transpiledExpr)
					argNodes = append(argNodes, exprNode)
					parts = append(parts, "%v")
				} else {
					currentPart = append(currentPart, '{')
					currentPart = append(currentPart, []rune(exprStr)...)
					currentPart = append(currentPart, '}')
				}
			} else {
				currentPart = append(currentPart, '{')
				currentPart = append(currentPart, []rune(exprStr)...)
				currentPart = append(currentPart, '}')
			}
			continue
		}

		if inBrace {
			currentExpr = append(currentExpr, r)
		} else {
			currentPart = append(currentPart, r)
		}
	}
	if inBrace {
		currentPart = append(currentPart, '{')
		currentPart = append(currentPart, currentExpr...)
	}
	flushPart()

	if len(parts) == 0 {
		return `""`
	}

	var concatParts []string
	argIdx := 0
	for _, part := range parts {
		if part == "%v" {
			if argIdx < len(args) {
				argNode := argNodes[argIdx]
				inferredType := "interface{}"
				if argNode != nil && transpiler.inferrer != nil {
					if tName, ok := argNode.Accept(transpiler.inferrer).(string); ok {
						inferredType = tName
					}
				}
				if inferredType == "string" {
					concatParts = append(concatParts, args[argIdx])
				} else {
					concatParts = append(concatParts, fmt.Sprintf("to_str(%s)", args[argIdx]))
				}
				argIdx++
			}
		} else if part != "" {
			concatParts = append(concatParts, strconv.Quote(part))
		}
	}
	if len(concatParts) == 0 {
		return `""`
	}
	if len(concatParts) == 1 {
		return concatParts[0]
	}
	return strings.Join(concatParts, " + ")
}

// shouldInterpolate reports whether `{...}` is a Layman expression, not JSON or other literal text.
func shouldInterpolate(exprStr string) bool {
	if exprStr == "" {
		return false
	}
	// JSON and similar literals almost always contain ":" between keys and values.
	if strings.Contains(exprStr, ":") {
		return false
	}
	// Require at least one letter so we do not treat "{123}" as code.
	hasLetter := false
	for _, r := range exprStr {
		if unicode.IsLetter(r) {
			hasLetter = true
			break
		}
	}
	if !hasLetter {
		return false
	}
	_, err := parseStringExpr(exprStr)
	return err == nil
}
