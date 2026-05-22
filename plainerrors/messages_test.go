package plainerrors

import (
	"strings"
	"testing"
)

func TestExpectPlainEnglish(t *testing.T) {
	msg := Expect(PhraseForTokenType("THEN"), "after your if condition", 3, "foo")
	if strings.Contains(msg, "TokenType") {
		t.Fatalf("message should be plain English: %s", msg)
	}
	if !strings.Contains(msg, "Line 3") || !strings.Contains(msg, "then") {
		t.Fatalf("unexpected message: %s", msg)
	}
}
