// Package ast contains the abstract syntax tree for the Tarka language
package ast

// Node interface from which all the nodes of our abstract syntax tree inherit
type Node interface {
	Accept(v Visitor)
}

// Stmt interface from which all the statement nodes of our abstract syntax tree inherit
type Stmt interface {
	Node
	stmtNode()
}

// Expr interface from which all the expression nodes of our abstract syntax tree inherit
type Expr interface {
	Node
	exprNode()
}

// Program structure which is the root of this abstract syntax tree
type Program struct {
	Stmts []Stmt
}

func (p *Program) Accept(v Visitor) { v.VisitProgram(p) }
func NewProgram(stmts []Stmt) *Program {
	return &Program{Stmts: stmts}
}
