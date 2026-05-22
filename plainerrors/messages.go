package plainerrors

import (
	"fmt"
	"strings"
)

// Expect builds a layperson-friendly message when the parser expected a specific word or phrase.
func Expect(wantPhrase, context string, line int, gotValue string) string {
	gotPhrase := describeGot(gotValue)
	context = simplifyContext(context)
	if context != "" {
		return fmt.Sprintf("Line %d: %s — %s. Found %s.", line, wantPhrase, context, gotPhrase)
	}
	return fmt.Sprintf("Line %d: %s Found %s.", line, wantPhrase, gotPhrase)
}

// Unexpected builds a message for invalid input.
func Unexpected(line int, gotValue, hint string) string {
	if hint != "" {
		return fmt.Sprintf("Line %d: %s Found %s.", line, hint, describeGot(gotValue))
	}
	return fmt.Sprintf("Line %d: Unexpected input: %s.", line, describeGot(gotValue))
}

// NewlineAfterStatement explains that Layman expects one statement per line.
func NewlineAfterStatement(line, col int, gotValue string) string {
	return fmt.Sprintf(
		"Line %d: Start a new line after the previous statement. Found %s on the same line (column %d).",
		line, describeGot(gotValue), col,
	)
}

// LexerUnterminatedString reports an unclosed quote.
func LexerUnterminatedString(line, col int) string {
	return fmt.Sprintf("Line %d: A string in quotes was not closed before the line ended.", line)
}

// LexerUnexpectedCharacter reports an invalid character.
func LexerUnexpectedCharacter(char rune, line, col int) string {
	return fmt.Sprintf("Line %d: The character %q cannot be used here.", line, char)
}

// PhraseForTokenType maps parser token type names to friendly instructions.
func PhraseForTokenType(typeName string) string {
	switch typeName {
	case "THEN":
		return "Write **then** after your condition"
	case "END":
		return "Close the block with **end** or **finish**"
	case "ELSE":
		return "Use **else** or **otherwise** for the alternative branch"
	case "AS":
		return "Use **as** or **into** here"
	case "USING":
		return "Use **using** or **with** here"
	case "TO":
		return "Use **to** here"
	case "LET":
		return "Start a variable with **set**, **let**, or **keep**"
	case "BE":
		return "Use **be**, **to**, or **is** to give a value"
	case "RETURN":
		return "Use **give back** or **return** with a value"
	case "SAY":
		return "Use **say** to print text"
	case "ASK":
		return "Use **ask** to read input"
	case "IDENTIFIER":
		return "Write a name (letters, numbers, underscores)"
	case "STRING":
		return "Write text in double quotes"
	case "NEWLINE":
		return "Start a new line"
	case "BY":
		return "Use **by** (for example: increase count by 1)"
	case "SECONDS":
		return "Use **seconds** after a pause duration"
	case "ON_ERROR_AS":
		return "Use **on error as** followed by a variable name"
	case "AND":
		return "Use **and** to separate items"
	default:
		return fmt.Sprintf("Expected %s", strings.ToLower(typeName))
	}
}

func simplifyContext(ctx string) string {
	ctx = strings.TrimSpace(ctx)
	for _, prefix := range []string{"Expected '", "Expected ", "expected "} {
		if strings.HasPrefix(ctx, prefix) {
			ctx = ctx[len(prefix):]
		}
	}
	ctx = strings.TrimSuffix(ctx, "'")
	ctx = strings.TrimSuffix(ctx, ".")
	return ctx
}

func describeGot(value string) string {
	if value == "" {
		return "end of file"
	}
	return fmt.Sprintf("%q", value)
}
