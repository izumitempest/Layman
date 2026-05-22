package lexer

import (
	"fmt"
	"layman/plainerrors"
	"regexp"
	"strings"
)

type TokenType string

const (
	TokenType_EOF                TokenType = "EOF"
	TokenType_IDENTIFIER         TokenType = "IDENTIFIER"
	TokenType_NUMBER             TokenType = "NUMBER"
	TokenType_STRING             TokenType = "STRING"
	TokenType_BOOLEAN            TokenType = "BOOLEAN"
	TokenType_EMPTY              TokenType = "EMPTY"
	
	// Multi-word keywords / operators
	TokenType_IN_THE_BACKGROUND_AS TokenType = "IN_THE_BACKGROUND_AS"
	TokenType_A_LIST_CONTAINING  TokenType = "A_LIST_CONTAINING"
	TokenType_AN_OBJECT_WHERE     TokenType = "AN_OBJECT_WHERE"
	TokenType_AN_ENTITY_WITH      TokenType = "AN_ENTITY_WITH"
	TokenType_JSON_PARSED_FROM   TokenType = "JSON_PARSED_FROM"
	TokenType_JSON_STRING_OF     TokenType = "JSON_STRING_OF"
	TokenType_DIVIDED_BY         TokenType = "DIVIDED_BY"
	TokenType_WHAT_REMAINS_FROM   TokenType = "WHAT_REMAINS_FROM"
	TokenType_TO_THE_POWER_OF    TokenType = "TO_THE_POWER_OF"
	TokenType_IS_EQUAL_TO        TokenType = "IS_EQUAL_TO"
	TokenType_IS_NOT_EQUAL_TO    TokenType = "IS_NOT_EQUAL_TO"
	TokenType_IS_GREATER_THAN    TokenType = "IS_GREATER_THAN"
	TokenType_IS_LESS_THAN       TokenType = "IS_LESS_THAN"
	TokenType_REPEAT_WHILE       TokenType = "REPEAT_WHILE"
	TokenType_KEEP_GOING_WHILE   TokenType = "KEEP_GOING_WHILE"
	TokenType_FOR_EVERY_NUMBER_FROM TokenType = "FOR_EVERY_NUMBER_FROM"
	TokenType_DEFAULTING_TO      TokenType = "DEFAULTING_TO"
	TokenType_WAIT_FOR           TokenType = "WAIT_FOR"
	TokenType_PAUSE_FOR          TokenType = "PAUSE_FOR"
	TokenType_ON_ERROR_AS        TokenType = "ON_ERROR_AS"
	TokenType_ON_ERROR           TokenType = "ON_ERROR"
	TokenType_VERIFY_THAT        TokenType = "VERIFY_THAT"
	TokenType_STOP_REPEATING     TokenType = "STOP_REPEATING"
	TokenType_SKIP_TO_NEXT       TokenType = "SKIP_TO_NEXT"
	TokenType_USE_EVERYTHING_FROM TokenType = "USE_EVERYTHING_FROM"
	TokenType_USE                 TokenType = "USE"

	// Keywords
	TokenType_SAY                TokenType = "SAY"
	TokenType_ASK                TokenType = "ASK"
	TokenType_LET                TokenType = "LET"
	TokenType_BE                 TokenType = "BE"
	TokenType_KEEP               TokenType = "KEEP"
	TokenType_AS                 TokenType = "AS"
	TokenType_PLUS               TokenType = "PLUS"
	TokenType_MINUS              TokenType = "MINUS"
	TokenType_TIMES              TokenType = "TIMES"
	TokenType_AND                TokenType = "AND"
	TokenType_OR                 TokenType = "OR"
	TokenType_IF                 TokenType = "IF"
	TokenType_THEN               TokenType = "THEN"
	TokenType_ELSE               TokenType = "ELSE"
	TokenType_END                TokenType = "END"
	TokenType_TO                 TokenType = "TO"
	TokenType_USING              TokenType = "USING"
	TokenType_RETURN             TokenType = "RETURN"
	TokenType_TRY                TokenType = "TRY"
	TokenType_CATCH              TokenType = "CATCH"
	TokenType_ATTEMPT            TokenType = "ATTEMPT"
	TokenType_ENSURE             TokenType = "ENSURE"
	TokenType_SECONDS            TokenType = "SECONDS"
	TokenType_APOSTROPHE_S       TokenType = "APOSTROPHE_S"
	TokenType_INCREASE           TokenType = "INCREASE"
	TokenType_DECREASE           TokenType = "DECREASE"
	TokenType_BY                 TokenType = "BY"
	TokenType_ADD                TokenType = "ADD"
	TokenType_MAKE               TokenType = "MAKE"
	TokenType_IS_A_NUMBER        TokenType = "IS_A_NUMBER"
	TokenType_IS_A_TEXT          TokenType = "IS_A_TEXT"
	TokenType_IS_A_BOOLEAN       TokenType = "IS_A_BOOLEAN"
	TokenType_IS_A_LIST          TokenType = "IS_A_LIST"
	TokenType_IS_AN_OBJECT       TokenType = "IS_AN_OBJECT"
	TokenType_THE_LENGTH_OF      TokenType = "THE_LENGTH_OF"
	TokenType_THE_UPPERCASE_OF    TokenType = "THE_UPPERCASE_OF"
	TokenType_REPLACE            TokenType = "REPLACE"
	TokenType_INSIDE             TokenType = "INSIDE"
	TokenType_ROUND              TokenType = "ROUND"
	TokenType_THE_POSITIVE_VERSION_OF TokenType = "THE_POSITIVE_VERSION_OF"
	TokenType_THE_CURRENT_SYSTEM_TIME TokenType = "THE_CURRENT_SYSTEM_TIME"
	TokenType_SYSTEM_SECRETS     TokenType = "SYSTEM_SECRETS"
	TokenType_READ_FROM          TokenType = "READ_FROM"
	TokenType_WRITE              TokenType = "WRITE"
	TokenType_CHECK              TokenType = "CHECK"
	TokenType_IF_IT_IS           TokenType = "IF_IT_IS"

	// Symbols
	TokenType_LPAREN             TokenType = "LPAREN"
	TokenType_RPAREN             TokenType = "RPAREN"
	TokenType_COMMA              TokenType = "COMMA"
	TokenType_NEWLINE            TokenType = "NEWLINE"
)

type Token struct {
	Type   TokenType
	Value  string
	Line   int
	Column int
}

// Warning is an optional non-fatal notice from the lexer (reserved for future style hints).
type Warning struct {
	Line    int
	Column  int
	Alias   string
	Message string
}

type Lexer struct {
	text     string
	pos      int
	line     int
	column   int
	warnings []Warning
}

func NewLexer(text string) *Lexer {
	return &Lexer{
		text:   text,
		pos:    0,
		line:   1,
		column: 1,
	}
}

// Warnings returns notices collected during Tokenize (usually empty).
func (l *Lexer) Warnings() []Warning {
	return l.warnings
}

// Regex compile for strings (handling escapes)
var stringRegex = regexp.MustCompile(`^"([^"\\]|\\.)*"`)

func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token

	// Skip shebang if present at start of file
	if strings.HasPrefix(l.text, "#!") {
		for l.pos < len(l.text) && l.text[l.pos] != '\n' {
			l.pos++
		}
	}

	multiWordKeywords := []struct {
		word string
		tType TokenType
	}{
		{"the positive version of", TokenType_THE_POSITIVE_VERSION_OF},
		{"the current system time", TokenType_THE_CURRENT_SYSTEM_TIME},
		{"in the background as", TokenType_IN_THE_BACKGROUND_AS},
		{"for every number from", TokenType_FOR_EVERY_NUMBER_FROM},
		{"use everything from", TokenType_USE_EVERYTHING_FROM},
		{"a list containing", TokenType_A_LIST_CONTAINING},
		{"what remains from", TokenType_WHAT_REMAINS_FROM},
		{"keep going while", TokenType_KEEP_GOING_WHILE},
		{"the uppercase of", TokenType_THE_UPPERCASE_OF},
		{"json parsed from", TokenType_JSON_PARSED_FROM},
		{"an object where", TokenType_AN_OBJECT_WHERE},
		{"to the power of", TokenType_TO_THE_POWER_OF},
		{"is not equal to", TokenType_IS_NOT_EQUAL_TO},
		{"is greater than", TokenType_IS_GREATER_THAN},
		{"an entity with", TokenType_AN_ENTITY_WITH},
		{"json string of", TokenType_JSON_STRING_OF},
		{"system secrets", TokenType_SYSTEM_SECRETS},
		{"stop repeating", TokenType_STOP_REPEATING},
		{"the length of", TokenType_THE_LENGTH_OF},
		{"defaulting to", TokenType_DEFAULTING_TO},
		{"is a boolean", TokenType_IS_A_BOOLEAN},
		{"is an object", TokenType_IS_AN_OBJECT},
		{"is less than", TokenType_IS_LESS_THAN},
		{"repeat while", TokenType_REPEAT_WHILE},
		{"skip to next", TokenType_SKIP_TO_NEXT},
		{"is equal to", TokenType_IS_EQUAL_TO},
		{"is a number", TokenType_IS_A_NUMBER},
		{"on error as", TokenType_ON_ERROR_AS},
		{"verify that", TokenType_VERIFY_THAT},
		{"divided by", TokenType_DIVIDED_BY},
		{"a list of", TokenType_A_LIST_CONTAINING},
		{"is a text", TokenType_IS_A_TEXT},
		{"is a list", TokenType_IS_A_LIST},
		{"read from", TokenType_READ_FROM},
		{"pause for", TokenType_PAUSE_FOR},
		{"give back", TokenType_RETURN},
		{"wait for", TokenType_WAIT_FOR},
		{"on error", TokenType_ON_ERROR},
		{"if it is", TokenType_IF_IT_IS},
		{"bring in", TokenType_USE_EVERYTHING_FROM},
		{"how to", TokenType_TO},
	}

	keywords := map[string]TokenType{
		"say":         TokenType_SAY,
		"ask":         TokenType_ASK,
		"let":         TokenType_LET,
		"be":          TokenType_BE,
		"is":          TokenType_BE,
		"keep":        TokenType_KEEP,
		"as":          TokenType_AS,
		"plus":        TokenType_PLUS,
		"minus":       TokenType_MINUS,
		"times":       TokenType_TIMES,
		"and":         TokenType_AND,
		"or":          TokenType_OR,
		"if":          TokenType_IF,
		"then":        TokenType_THEN,
		"else":        TokenType_ELSE,
		"end":         TokenType_END,
		"to":          TokenType_TO,
		"using":       TokenType_USING,
		"return":      TokenType_RETURN,
		"try":         TokenType_TRY,
		"catch":       TokenType_CATCH,
		"attempt":     TokenType_ATTEMPT,
		"ensure":      TokenType_ENSURE,
		"seconds":     TokenType_SECONDS,
		"second":      TokenType_SECONDS,
		"true":        TokenType_BOOLEAN,
		"false":       TokenType_BOOLEAN,
		"empty":       TokenType_EMPTY,
		"increase":    TokenType_INCREASE,
		"decrease":    TokenType_DECREASE,
		"by":          TokenType_BY,
		"add":         TokenType_ADD,
		"make":        TokenType_MAKE,
		"replace":     TokenType_REPLACE,
		"inside":      TokenType_INSIDE,
		"round":       TokenType_ROUND,
		"write":       TokenType_WRITE,
		"check":       TokenType_CHECK,
		// Aliases for natural English phrasing
		"getting":     TokenType_LET,
		"output":      TokenType_BE,
		"into":        TokenType_AS,
		"with":        TokenType_USING,
		"set":         TokenType_LET,
		"lock":        TokenType_KEEP,
		"from":        TokenType_AS,
		"finish":      TokenType_END,
		"borrow":      TokenType_USE,
		"otherwise":   TokenType_ELSE,
		"nothing":     TokenType_EMPTY,
		"of":          TokenType_AS,
	}

	for l.pos < len(l.text) {
		char := l.text[l.pos]

		// 1. Skip Whitespace (spaces and tabs)
		if char == ' ' || char == '\t' || char == '\r' {
			l.pos++
			l.column++
			continue
		}

		// 2. Newlines
		if char == '\n' {
			tokens = append(tokens, Token{Type: TokenType_NEWLINE, Value: "\n", Line: l.line, Column: l.column})
			l.pos++
			l.line++
			l.column = 1
			continue
		}

		// 3. Comments (note: )
		if strings.HasPrefix(l.text[l.pos:], "note:") {
			// Find end of line
			for l.pos < len(l.text) && l.text[l.pos] != '\n' {
				l.pos++
			}
			continue
		}

		// 4. Strings
		if char == '"' {
			loc := stringRegex.FindStringIndex(l.text[l.pos:])
			if loc == nil {
				return nil, fmt.Errorf("%s", plainerrors.LexerUnterminatedString(l.line, l.column))
			}
			strVal := l.text[l.pos+loc[0] : l.pos+loc[1]]
			// Clean escapes
			cleanVal := strVal[1 : len(strVal)-1]
			cleanVal = strings.ReplaceAll(cleanVal, `\"`, `"`)
			cleanVal = strings.ReplaceAll(cleanVal, `\n`, "\n")
			cleanVal = strings.ReplaceAll(cleanVal, `\t`, "\t")
			cleanVal = strings.ReplaceAll(cleanVal, `\\`, `\`)
			
			tokens = append(tokens, Token{Type: TokenType_STRING, Value: cleanVal, Line: l.line, Column: l.column})
			l.pos += loc[1]
			l.column += loc[1]
			continue
		}

		// 5. Symbols & Apostrophe-S
		if char == '(' {
			tokens = append(tokens, Token{Type: TokenType_LPAREN, Value: "(", Line: l.line, Column: l.column})
			l.pos++
			l.column++
			continue
		}
		if char == ')' {
			tokens = append(tokens, Token{Type: TokenType_RPAREN, Value: ")", Line: l.line, Column: l.column})
			l.pos++
			l.column++
			continue
		}
		if char == ',' {
			tokens = append(tokens, Token{Type: TokenType_COMMA, Value: ",", Line: l.line, Column: l.column})
			l.pos++
			l.column++
			continue
		}
		if strings.HasPrefix(l.text[l.pos:], "'s") || strings.HasPrefix(l.text[l.pos:], "’s") {
			tokens = append(tokens, Token{Type: TokenType_APOSTROPHE_S, Value: "'s", Line: l.line, Column: l.column})
			l.pos += 3 // "'s" is 2 bytes, but unicode "’s" is 3 bytes (’ is 3 bytes). Let's handle character boundary advance cleanly:
			if char == '\'' {
				l.pos = l.pos - 3 + 2
				l.column += 2
			} else {
				l.column += 2 // visually 2 chars
			}
			continue
		}

		// 6. Multi-word keywords
		matchedMulti := false
		for _, kw := range multiWordKeywords {
			prefix := kw.word
			if strings.HasPrefix(l.text[l.pos:], prefix) {
				// Verify word boundary after keyword
				endPos := l.pos + len(prefix)
				if endPos == len(l.text) || isBoundary(rune(l.text[endPos])) {
					tokens = append(tokens, Token{Type: kw.tType, Value: prefix, Line: l.line, Column: l.column})
					l.pos += len(prefix)
					l.column += len(prefix)
					matchedMulti = true
					break
				}
			}
		}
		if matchedMulti {
			continue
		}

		// 7. Numbers (including decimals)
		if isDigit(char) {
			start := l.pos
			for l.pos < len(l.text) && isDigit(l.text[l.pos]) {
				l.pos++
			}
			if l.pos < len(l.text) && l.text[l.pos] == '.' && l.pos+1 < len(l.text) && isDigit(l.text[l.pos+1]) {
				l.pos++ // Skip '.'
				for l.pos < len(l.text) && isDigit(l.text[l.pos]) {
					l.pos++
				}
			}
			numVal := l.text[start:l.pos]
			tokens = append(tokens, Token{Type: TokenType_NUMBER, Value: numVal, Line: l.line, Column: l.column})
			l.column += (l.pos - start)
			continue
		}

		// 8. Identifiers and Keywords
		if isAlpha(char) {
			start := l.pos
			for l.pos < len(l.text) && (isAlphaNum(l.text[l.pos])) {
				l.pos++
			}
			word := l.text[start:l.pos]
			if tType, isKeyword := keywords[word]; isKeyword {
				tokens = append(tokens, Token{Type: tType, Value: word, Line: l.line, Column: l.column})
			} else {
				tokens = append(tokens, Token{Type: TokenType_IDENTIFIER, Value: word, Line: l.line, Column: l.column})
			}
			l.column += (l.pos - start)
			continue
		}

		return nil, fmt.Errorf("%s", plainerrors.LexerUnexpectedCharacter(rune(char), l.line, l.column))
	}

	tokens = append(tokens, Token{Type: TokenType_EOF, Value: "", Line: l.line, Column: l.column})
	return tokens, nil
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isAlphaNum(c byte) bool {
	return isAlpha(c) || isDigit(c)
}

func isBoundary(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '(' || r == ')' || r == ',' || r == '\'' || r == '"' || r == ';'
}
