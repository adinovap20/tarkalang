// Package runner contains functions for running the compiler pipeline for compiling tarka source code
package runner

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/adinovap20/tarkalang/pkg/backend/codegen/lnx64"
	"github.com/adinovap20/tarkalang/pkg/backend/ir"
	"github.com/adinovap20/tarkalang/pkg/frontend/ast"
	"github.com/adinovap20/tarkalang/pkg/frontend/irgen"
	"github.com/adinovap20/tarkalang/pkg/frontend/lexer"
	"github.com/adinovap20/tarkalang/pkg/frontend/parser"
	"github.com/adinovap20/tarkalang/pkg/frontend/printer"
	"github.com/adinovap20/tarkalang/pkg/frontend/semantic"
	"github.com/adinovap20/tarkalang/pkg/frontend/token"
)

// Flags structure contains all the parsed data from the command line arguments or flags
type Flags struct {
	inputFile  *string // Pointer to the path of the string input file path
	outputFile *string // Pointer to the path of the string output file path
	debugFlag  *bool   // Pointer to the debug flag
	fasmFile   *string // Pointer to the path of the string output file path
}

// Run runs the compiler pipeline according to the command line options
func Run() {
	// Parse the command line arguments
	outputFile := flag.String("o", "out", "Output file path")
	debug := flag.Bool("d", false, "Enable debug mode prints")
	fasmFile := flag.String("f", "out.asm", "Fasm file path")
	flag.Parse()
	fmt.Println(*fasmFile)
	args := flag.Args()
	if len(args) < 1 {
		fmt.Printf("Usage: tarka <input_file> [options]\n")
		flag.PrintDefaults()
		os.Exit(1)
	}
	inputFile := args[0]
	cmdLineFlags := &Flags{inputFile: &inputFile, outputFile: outputFile, debugFlag: debug, fasmFile: fasmFile}
	if *cmdLineFlags.debugFlag {
		fmt.Printf("Compiling %s to %s with debug flag %v\n",
			*cmdLineFlags.inputFile, *cmdLineFlags.outputFile, *cmdLineFlags.debugFlag,
		)
	}

	// Run lexical analysis phas
	toks := runLexicalAnalysis(cmdLineFlags)
	program := runSyntaxAnalysis(cmdLineFlags, toks)
	runSemanticAnalysis(cmdLineFlags, program)
	irProgram := runIRGeneration(cmdLineFlags, program)
	runFasmGeneration(cmdLineFlags, irProgram)
	compile(cmdLineFlags)
}

// runLexicalAnalysis runs the lexical analysis phase of the compiler pipeline
func runLexicalAnalysis(flags *Flags) []*token.Token {
	if *flags.debugFlag {
		fmt.Println("=== Lexical Analysis ===")
	}
	content, err := os.ReadFile(*flags.inputFile)
	if err != nil {
		log.Fatal(err)
	}
	code := string(content)
	lexer := lexer.New(code)
	tokens := lexer.GetTokens()
	if *flags.debugFlag {
		token.PrintTokens(tokens)
		fmt.Println("Lexical analysis successful...")
	}
	return tokens
}

// runSyntaxAnalysis runs the syntax analysis phase of the compiler pipeline
func runSyntaxAnalysis(flags *Flags, toks []*token.Token) *ast.Program {
	if *flags.debugFlag {
		fmt.Println("=== Syntax Analysis ===")
	}
	parser := parser.New(toks)
	program := parser.Parse()
	if *flags.debugFlag {
		printer := printer.New()
		program.Accept(printer)
		fmt.Println("Syntax analysis successful...")
	}
	return program
}

// runSemanticAnalysis runs the semantic analysis phase of the compiler pipeline
func runSemanticAnalysis(flags *Flags, program *ast.Program) {
	if *flags.debugFlag {
		fmt.Println("=== Semantic Analysis ===")
	}
	analyzer := semantic.New()
	program.Accept(analyzer)
	if *flags.debugFlag {
		fmt.Println("Semantic analysis successful...")
	}
}

// runIRGeneration runs the IR Generation phase of the compiler pipeline
func runIRGeneration(flags *Flags, program *ast.Program) *ir.IRProgram {
	if *flags.debugFlag {
		fmt.Println("=== IR Generation ===")
	}
	generator := irgen.New()
	program.Accept(generator)
	if *flags.debugFlag {
		generator.PrintIR()
		fmt.Println("IR generation successful...")
	}
	return generator.GetProgram()
}

// runFasmGeneration runs the FASM generation phase of the compiler pipeline
func runFasmGeneration(flags *Flags, program *ir.IRProgram) {
	if *flags.debugFlag {
		fmt.Println("=== FASM Generation ===")
	}
	generator := lnx64.New()
	program.Accept(generator)
	code := generator.Code()
	if *flags.debugFlag {
		print(code)
		fmt.Println("FASM generation successful...")
	}
	err := os.WriteFile(*flags.fasmFile, []byte(code), 0644)
	if err != nil {
		log.Fatal(err)
	}
}

// compile compiles the generated asm file and generates executable
func compile(flags *Flags) {
	if *flags.debugFlag {
		fmt.Println("=== Compilation ===")
	}
	cmd := exec.Command("fasm", *flags.fasmFile, *flags.outputFile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Fatal(err)
	}
	if *flags.debugFlag {
		print(string(output))
		fmt.Println("Compilation successful...")
	}
}
