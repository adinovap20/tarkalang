package ir

// NewIRProgram creates a new instance of IRProgram and returns it
func NewIRProgram() *IRProgram {
	return &IRProgram{}
}

// Add appends the given instruction into program body
func (p *IRProgram) Add(inst IRInst) {
	p.Body = append(p.Body, inst)
}

// NewIRFunc creates a new instance of IRFunction and returns it
func NewIRFunc(name string) *IRFunc {
	return &IRFunc{Name: name}
}

// Add appends the given instruction into function body
func (f *IRFunc) Add(inst IRInst) {
	f.Body = append(f.Body, inst)
}

// NewIRPushInt creates a new instance of IRPushInt and returns it
func NewIRPushInt(val int) *IRPushInt {
	return &IRPushInt{Val: val}
}

// NewIRExit creates a new instance of IRExit and returns it
func NewIRExit() *IRExit {
	return &IRExit{}
}
