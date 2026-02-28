package parser

import (
	"fmt"
	"log"

	"github.com/adinovap20/tarkalang/pkg/frontend/ast"
	"github.com/adinovap20/tarkalang/pkg/frontend/token"
)

// parseStmt parses the statement
func (p *Parser) parseStmt() ast.Stmt {
	switch p.CurToken.Type {
	case token.KW_EXIT:
		return p.parseStmtExit()
	}
	err := fmt.Sprintf(
		"Parser Error: TokenType %s does not match any statement at line %d:%d",
		p.CurToken.Type, p.CurToken.Line, p.CurToken.Col,
	)
	log.Fatalln(err)
	return nil
}

// parseStmtExit parses the exit statement
func (p *Parser) parseStmtExit() *ast.StmtExit {
	line, col := p.CurToken.Line, p.CurToken.Col
	p.expectAndConsume(token.KW_EXIT)
	expr := p.parseExpr()
	p.expectAndConsume(token.EX_NEWLINE)
	return ast.NewStmtExit(expr, line, col)
}
