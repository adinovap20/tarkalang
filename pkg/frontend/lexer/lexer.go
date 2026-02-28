// Package lexer contains the lexer class that tokenizes the input string into tokens
package lexer

import "github.com/adinovap20/tarkalang/pkg/frontend/token"

// Lexer structure
type Lexer struct {
	Code    string // Holds the input string
	CodeLen int    // Length of Code
	CurPos  int    // Position of the current pointer
	CurChar byte   // Current character
	Line    int    // Current line number
	Col     int    // Current column number
}

// New creates a new lexer
func New(code string) *Lexer {
	l := &Lexer{
		Code:    code,
		CodeLen: len(code),
		CurPos:  -1,
		CurChar: 0,
		Line:    1,
		Col:     0,
	}
	l.readChar()
	return l
}

// GetTokens tokenize the provided code and returns the list of tokens
func (l *Lexer) GetTokens() []*token.Token {
	var tokens []*token.Token
	for l.CurPos < l.CodeLen {
		if l.CurChar == ' ' || l.CurChar == '\t' || l.CurChar == '\r' {
			l.readChar()
			continue
		}
		if l.CurChar == '\n' {
			tok := l.readNewline()
			tokens = append(tokens, tok)
			continue
		}
		if isAlpha(l.CurChar) {
			tok := l.readIdentifier()
			tokens = append(tokens, tok)
			continue
		}
		if isDigit(l.CurChar) {
			tok := l.readNumber()
			tokens = append(tokens, tok)
			continue
		}
		tok := l.readUnknown()
		tokens = append(tokens, tok)
	}
	return tokens
}

// readChar reads the current character and moves the pointer forward
func (l *Lexer) readChar() {
	l.CurPos++
	if l.CurPos >= l.CodeLen {
		return
	}
	if l.CurChar == '\n' {
		l.Line++
		l.Col = 0
	}
	l.CurChar = l.Code[l.CurPos]
	l.Col++
}

// readNewline reads the newline character
func (l *Lexer) readNewline() *token.Token {
	tok := &token.Token{Type: token.EX_NEWLINE, Lit: "\n", Line: l.Line, Col: l.Col}
	l.readChar()
	return tok
}

// readUnknown reads the current character as unknown token
func (l *Lexer) readUnknown() *token.Token {
	tok := &token.Token{Type: token.EX_UNKNOWN, Lit: string(l.CurChar), Line: l.Line, Col: l.Col}
	l.readChar()
	return tok
}

// readIdentifier reads the identifier
func (l *Lexer) readIdentifier() *token.Token {
	beg, line, col := l.CurPos, l.Line, l.Col
	for l.CurPos < l.CodeLen && isAlpha(l.CurChar) {
		l.readChar()
	}
	lit := l.Code[beg:l.CurPos]
	tokType := token.LookupIdent(lit)
	return &token.Token{Type: tokType, Lit: lit, Line: line, Col: col}
}

// readNumber reads the number
func (l *Lexer) readNumber() *token.Token {
	beg, line, col := l.CurPos, l.Line, l.Col
	for l.CurPos < l.CodeLen && isDigit(l.CurChar) {
		l.readChar()
	}
	lit := l.Code[beg:l.CurPos]
	return &token.Token{Type: token.LIT_INT, Lit: lit, Line: line, Col: col}
}
