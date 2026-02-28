// Package ir contains all the structures required for tarkair
package ir

import (
	"fmt"
	"strings"
)

// IRInst is the root interface for all the IR instructions
type IRInst interface {
	String() string // Converts IRInst into string
	Accept(v IRVisitor)
}

// IRProgram is the root of the IR tree.
type IRProgram struct {
	Body []IRInst // Contains all the child nodes of root
}

// String converts IRProgram into string
func (p *IRProgram) String() string {
	var code strings.Builder
	for _, inst := range p.Body {
		fmt.Fprintf(&code, "%s\n", inst.String())
	}
	return code.String()
}

// Accepts visits the program node for the given visitor
func (p *IRProgram) Accept(v IRVisitor) {
	v.VisitIRProgram(p)
}

// IRFunc is the node for IR Function
type IRFunc struct {
	Name string   // name of the function
	Body []IRInst // body of the function
}

// String converts the IRFunc into string
func (f *IRFunc) String() string {
	var code strings.Builder
	fmt.Fprintf(&code, "func %s\n", f.Name)
	for _, inst := range f.Body {
		fmt.Fprintf(&code, "    %s\n", inst.String())
	}
	fmt.Fprintf(&code, "end\n")
	return code.String()
}

// Accept visits the function node for the given visitor
func (f *IRFunc) Accept(v IRVisitor) {
	v.VisitIRFunc(f)
}

// IRPushInt is the node for `push int <int>` instruction
type IRPushInt struct {
	Val int // Integer value to be pushed
}

// String converts IRPushInt into string
func (i *IRPushInt) String() string {
	return fmt.Sprintf("push %d", i.Val)
}

// Accept visits the push int node for the given visitor
func (i *IRPushInt) Accept(v IRVisitor) {
	v.VisitIRPushInt(i)
}

// IRExit is the node for `exit` IR instruction
type IRExit struct{}

// String converts IRExit into string
func (i *IRExit) String() string {
	return "exit"
}

// Accept visits the exit node for the given visitor
func (i *IRExit) Accept(v IRVisitor) {
	v.VisitIRExit(i)
}
