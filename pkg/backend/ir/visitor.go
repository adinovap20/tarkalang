package ir

// IRVisitor interface for visiting the IR program
type IRVisitor interface {
	VisitIRProgram(p *IRProgram)
	VisitIRFunc(f *IRFunc)
	VisitIRPushInt(p *IRPushInt)
	VisitIRExit(e *IRExit)
}
