// Package parser contains all the structures and functions for parsing the tarka tokens tokenized by lexer.
package parser

import (
	"fmt"
	"log"

	"github.com/adinovap20/tarkalang/pkg/frontend/ast"
	"github.com/adinovap20/tarkalang/pkg/frontend/token"
)

// Parser structure
type Parser struct {
	Tokens    []*token.Token // List of tokens to parse
	TokensLen int            // Length of tokens
	CurPos    int            // Position of the current pointer
	CurToken  *token.Token   // Current token
}

// New creates a new parser
func New(tokens []*token.Token) *Parser {
	p := &Parser{
		Tokens:    tokens,
		TokensLen: len(tokens),
		CurPos:    -1,
		CurToken:  nil,
	}
	p.nextToken()
	return p
}

// Parse parses the tokens and creates an abstract syntax tree
func (p *Parser) Parse() *ast.Program {
	stmts := []ast.Stmt{}
	for p.CurPos < p.TokensLen {
		if p.CurToken.Type == token.EX_NEWLINE {
			p.nextToken()
			continue
		}
		stmt := p.parseStmt()
		stmts = append(stmts, stmt)
	}
	return ast.NewProgram(stmts)
}

// nextToken consumes the current token and moves the pointer forward
func (p *Parser) nextToken() {
	p.CurPos++
	if p.CurPos >= p.TokensLen {
		return
	}
	p.CurToken = p.Tokens[p.CurPos]
}

// expectAndConsume consumes the expects and consumes the current token
func (p *Parser) expectAndConsume(expected token.TokenType) {
	if p.CurToken.Type != expected {
		err := fmt.Sprintf(
			"Parser Error: Expected token of type %s but got %s at line %d:%d",
			expected, p.CurToken.Type, p.CurToken.Line, p.CurToken.Col,
		)
		log.Fatalln(err)
	}
	p.nextToken()
}
