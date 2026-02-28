package ast

// ExprIntLit node
type ExprIntLit struct {
	Val  int
	Line int
	Col  int
}

func (e *ExprIntLit) exprNode()        {}
func (e *ExprIntLit) Accept(v Visitor) { v.VisitExprIntLit(e) }
func NewExprIntLit(val int, line int, col int) *ExprIntLit {
	return &ExprIntLit{Val: val, Line: line, Col: col}
}
