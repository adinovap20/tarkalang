// Package lnx64 contains functions for converting IR into FASM
package lnx64

import (
	"fmt"
	"strings"

	"github.com/adinovap20/tarkalang/pkg/backend/ir"
)

// CodeGeneratorLnx64 structure
type CodeGeneratorLnx64 struct {
	code *strings.Builder
}

// New creates a new instance of lnx64 code generator
func New() *CodeGeneratorLnx64 {
	return &CodeGeneratorLnx64{
		code: &strings.Builder{},
	}
}

// add adds the instruction in the FASM code
func (g *CodeGeneratorLnx64) add(inst string) {
	fmt.Fprintf(g.code, "%s\n", inst)
}

// addIndented adds the indented instruction in the FASM code
func (g *CodeGeneratorLnx64) addIndented(inst string) {
	fmt.Fprintf(g.code, "    %s\n", inst)
}

// addBlank adds the blank line in the FASM code
func (g *CodeGeneratorLnx64) addBlank() {
	fmt.Fprint(g.code, "\n")
}

// Code returns the final FASM code that will be generated
func (g *CodeGeneratorLnx64) Code() string {
	return g.code.String()
}

func (g *CodeGeneratorLnx64) VisitIRProgram(p *ir.IRProgram) {
	g.add("format ELF64 executable 3")
	g.add("entry main")
	g.addBlank()
	g.add("segment readable executable")
	g.addBlank()
	for _, inst := range p.Body {
		inst.Accept(g)
	}
}

func (g *CodeGeneratorLnx64) VisitIRFunc(f *ir.IRFunc) {
	g.add(f.Name + ":")
	for _, inst := range f.Body {
		inst.Accept(g)
	}
	g.addBlank()
}

func (g *CodeGeneratorLnx64) VisitIRPushInt(p *ir.IRPushInt) {
	g.addIndented(fmt.Sprintf("; --- push int %d ---", p.Val))
	g.addIndented(fmt.Sprintf("push %d", p.Val))
	g.addBlank()
}

func (g *CodeGeneratorLnx64) VisitIRExit(e *ir.IRExit) {
	g.addIndented("; --- exit ---")
	g.addIndented("mov rax, 60")
	g.addIndented("pop rdi")
	g.addIndented("syscall")
	g.addBlank()
}
