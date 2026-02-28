// Package token contains token structure and all the token types.
package token

import (
	"fmt"
	"strings"
)

// TokenType enum
type TokenType string

const (
	KW_EXIT = "KW_EXIT" // `exit` keyword

	LIT_INT   = "LIT_INT"   // 10, 20, 3134, etc.
	LIT_IDENT = "LIT_IDENT" // a, xyz_, etc.

	EX_NEWLINE = "EX_NEWLINE" // newline token
	EX_UNKNOWN = "EX_UNKNOWN" // unknown token
)

// Token structure
type Token struct {
	Type TokenType // Type of the token
	Lit  string    // Token literal
	Line int       // Line number of the start of the token
	Col  int       // Column number of the start of the token
}

var keywords = map[string]TokenType{
	"exit": KW_EXIT,
}

// LookupIdent checks the keywords table to see whether the given identifier is a keyword or not.
func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return LIT_IDENT
}

// PrintTokens prints the provided list of tokens in a pretty way
func PrintTokens(tokens []*Token) {
	for i, tok := range tokens {
		lit := strings.ReplaceAll(tok.Lit, "\n", "\\n")
		fmt.Printf("[%s,'%s',%d:%d]", tok.Type, lit, tok.Line, tok.Col)
		if i < len(tokens)-1 {
			fmt.Print(", ")
		} else {
			fmt.Println()
		}
	}
}
