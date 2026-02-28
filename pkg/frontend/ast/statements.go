package ast

// StmtExit node
type StmtExit struct {
	Expr Expr
	Line int
	Col  int
}

func (s *StmtExit) stmtNode()        {}
func (s *StmtExit) Accept(v Visitor) { v.VisitStmtExit(s) }
func NewStmtExit(expr Expr, line int, col int) *StmtExit {
	return &StmtExit{Expr: expr, Line: line, Col: col}
}
