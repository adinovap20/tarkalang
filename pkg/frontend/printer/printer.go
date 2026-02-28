// Package printer is used to print the tarka abstract syntax tree in a pretty way
package printer

import "github.com/adinovap20/tarkalang/pkg/frontend/ast"

// Printer structure
type Printer struct {
	depth int
}

// New creates a new instance of printer and returns it
func New() *Printer {
	return &Printer{depth: 0}
}

// VisitProgram prints the program in a pretty way
func (p *Printer) VisitProgram(program *ast.Program) {
	printIndentation(p.depth)
	println("Program:")
	p.depth++
	for _, stmt := range program.Stmts {
		stmt.Accept(p)
	}
	p.depth--
}

// VisitStmtExit prints the exit statement in a pretty way
func (p *Printer) VisitStmtExit(stmt *ast.StmtExit) {
	printIndentation(p.depth)
	println("StmtExit:")
	p.depth++
	stmt.Expr.Accept(p)
	p.depth--
}

// VisitExprIntLit prints the integer literal expression in a pretty way
func (p *Printer) VisitExprIntLit(expr *ast.ExprIntLit) {
	printIndentation(p.depth)
	println("ExprIntLit:", expr.Val)
}
