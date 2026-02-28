package parser

import (
	"fmt"
	"log"
	"strconv"

	"github.com/adinovap20/tarkalang/pkg/frontend/ast"
	"github.com/adinovap20/tarkalang/pkg/frontend/token"
)

// parseExpr parses the expression
func (p *Parser) parseExpr() ast.Expr {
	switch p.CurToken.Type {
	case token.LIT_INT:
		return p.parseExprIntLit()
	}
	err := fmt.Sprintf(
		"Parser Error: TokenType %s does not match any expression at line %d:%d",
		p.CurToken.Type, p.CurToken.Line, p.CurToken.Col,
	)
	log.Fatalln(err)
	return nil
}

// parseExprIntLit parses the integer literal expression
func (p *Parser) parseExprIntLit() *ast.ExprIntLit {
	value, e := strconv.Atoi(p.CurToken.Lit)
	line, col := p.CurToken.Line, p.CurToken.Col
	if e != nil {
		err := fmt.Sprintf(
			"Parser Error: Invalid integer literal %s at line %d:%d",
			p.CurToken.Lit, p.CurToken.Line, p.CurToken.Col,
		)
		log.Fatalln(err)
		return nil
	}
	p.nextToken()
	return ast.NewExprIntLit(value, line, col)
}
