// Package irgen contains the AST Visitor that can generate IRProgram
package irgen

import (
	"github.com/adinovap20/tarkalang/pkg/backend/ir"
	"github.com/adinovap20/tarkalang/pkg/frontend/ast"
)

type IRGenerator struct {
	program *ir.IRProgram
	curFunc *ir.IRFunc
}

func New() *IRGenerator {
	return &IRGenerator{
		program: ir.NewIRProgram(),
		curFunc: nil,
	}
}

func (g *IRGenerator) PrintIR() {
	print(g.program.String())
}

func (g *IRGenerator) GetProgram() *ir.IRProgram {
	return g.program
}

func (g *IRGenerator) VisitProgram(program *ast.Program) {
	mainFunc := ir.NewIRFunc("main")
	g.curFunc = mainFunc
	for _, stmt := range program.Stmts {
		stmt.Accept(g)
	}
	g.program.Add(mainFunc)
}

func (g *IRGenerator) VisitStmtExit(stmt *ast.StmtExit) {
	stmt.Expr.Accept(g)
	g.curFunc.Add(ir.NewIRExit())
}

func (g *IRGenerator) VisitExprIntLit(expr *ast.ExprIntLit) {
	g.curFunc.Add(ir.NewIRPushInt(expr.Val))
}
