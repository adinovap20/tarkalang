package ast

// Visitor interface for visiting the tarka abstract syntax tree
type Visitor interface {
	VisitProgram(p *Program)
	VisitStmtExit(s *StmtExit)
	VisitExprIntLit(e *ExprIntLit)
}
