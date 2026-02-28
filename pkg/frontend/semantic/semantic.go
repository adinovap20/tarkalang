// Package semantic contains the functions and structures for performing Semantic Analysis
package semantic

import (
	"log"

	"github.com/adinovap20/tarkalang/pkg/frontend/ast"
)

// SemanticAnalyzer structure
type SemanticAnalyzer struct {
	lastType VarType // last type of the expression last visited
}

// New creates a new instance of semantic analyzer and returns it
func New() *SemanticAnalyzer {
	return &SemanticAnalyzer{}
}

func (s *SemanticAnalyzer) VisitProgram(program *ast.Program) {
	if program == nil {
		log.Fatalf("Semantic Error: Program is nil")
	}
	for _, stmt := range program.Stmts {
		stmt.Accept(s)
	}
}

func (s *SemanticAnalyzer) VisitStmtExit(stmt *ast.StmtExit) {
	if stmt == nil {
		log.Fatalf("Semantic Error: StmtExit is nil")
	}
	if stmt.Expr == nil {
		log.Fatalf("Semantic Error: Expected Expr in StmtExit at line %d:%d", stmt.Line, stmt.Col)
	}
	stmt.Expr.Accept(s)
	if s.lastType != INT_TYPE {
		log.Fatalf("Semantic Error: Expected expression of type int in StmtExit at line %d:%d", stmt.Line, stmt.Col)
	}
	if intExpr, ok := stmt.Expr.(*ast.ExprIntLit); ok {
		if intExpr.Val < 0 || intExpr.Val > 255 {
			log.Fatalf("Semantic Error: Exit value must be between 0 and 255 at line %d:%d", stmt.Line, stmt.Col)
		}
	}
}

func (s *SemanticAnalyzer) VisitExprIntLit(expr *ast.ExprIntLit) {
	if expr == nil {
		log.Fatalf("Semantic Error: ExprIntLit is nil")
	}
	s.lastType = INT_TYPE
}
