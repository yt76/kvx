package ast

// Position represents a 0-based line, column, and byte offset in a source file.
type Position struct {
	Line   int
	Column int
	Offset int
}

// Range represents a contiguous span of source text between Start and End.
// File is empty for the root file being parsed, or holds the file path when
// the node originated from an `include file.
type Range struct {
	File  string
	Start Position
	End   Position
}

// Contains returns true if pos (in the root file) falls within r (inclusive of Start and End).
func (r Range) Contains(pos Position) bool {
	if r.File != "" {
		return false
	}
	if pos.Line < r.Start.Line || pos.Line > r.End.Line {
		return false
	}
	if pos.Line == r.Start.Line && pos.Column < r.Start.Column {
		return false
	}
	if pos.Line == r.End.Line && pos.Column > r.End.Column {
		return false
	}
	return true
}

// SourceFile represents a parsed Verilog source file.
type SourceFile struct {
	Modules    []*ModuleDecl
	Interfaces []*InterfaceDecl
	Packages   []*PackageDecl
	Classes    []*ClassDecl
	Configs    []*ConfigDecl
	Binds      []*BindStmt
	Functions  []*FunctionDecl
	Tasks      []*TaskDecl
	Imports    []*ImportDecl
	Includes   []*IncludeDecl
	Macros     []*MacroDecl
	Params     []*ParamDecl
	Typedefs   []*TypedefDecl
	Refs       []IdentifierRef
}

// ConfigDecl represents a Verilog/SystemVerilog configuration declaration (config ... endconfig).
type ConfigDecl struct {
	Name      string
	NameRange Range
	Design    []string
	Range     Range
	Refs      []IdentifierRef
}

// BindStmt represents a SystemVerilog bind directive
// (e.g. `bind dut_mod [: u_dut0, u_dut1] checker_mod #(...) u_chk (...);`).
type BindStmt struct {
	TargetName      string
	TargetNameRange Range
	IsHierarchical  bool
	TargetInstances []IdentifierRef
	Inst            *ModuleInst
	Range           Range
}

func (b *BindStmt) ItemRange() Range { return b.Range }
func (b *BindStmt) moduleItemNode()  {}

// TypeParamArg represents a single parameter override in a parameterized type instantiation,
// such as `packet` in `box #(packet)` or `.T(packet)` in `box #(.T(packet), .DEPTH(16))`.
type TypeParamArg struct {
	ParamName string // empty for positional arguments; e.g. "T" for `.T(packet)`
	TypeName  string // resolved type or value literal; e.g. "packet", "pkg::pkt_t", "16"
	Range     Range
}

// ClassDecl represents a SystemVerilog class declaration ([virtual] class ... endclass).
type ClassDecl struct {
	Virtual        bool
	Name           string
	NameRange      Range
	BaseClass      string
	BaseClassRange Range
	BaseTypeArgs   []TypeParamArg
	Params         []*ParamDecl
	Items          []ModuleItem
	Range          Range
	Refs           []IdentifierRef
	MemberRefs     []MemberRef
}

func (c *ClassDecl) ItemRange() Range { return c.Range }
func (c *ClassDecl) moduleItemNode()  {}

// ConstraintDecl represents a SystemVerilog random constraint block inside a class.
type ConstraintDecl struct {
	Name      string
	NameRange Range
	Range     Range
	Refs      []IdentifierRef
}

func (c *ConstraintDecl) ItemRange() Range { return c.Range }
func (c *ConstraintDecl) moduleItemNode()  {}

// InterfaceDecl represents a SystemVerilog interface declaration (interface ... endinterface).
type InterfaceDecl struct {
	Name       string
	NameRange  Range
	Range      Range
	Imports    []*ImportDecl
	Params     []*ParamDecl
	Ports      []*PortDecl
	Modports   []*ModportDecl
	Items      []ModuleItem
	Refs       []IdentifierRef
	MemberRefs []MemberRef
}

// ModportDecl represents a modport declaration inside a SystemVerilog interface.
type ModportDecl struct {
	Name      string
	NameRange Range
	Ports     []ModportPort
	Range     Range
}

func (m *ModportDecl) ItemRange() Range { return m.Range }
func (m *ModportDecl) moduleItemNode()  {}

// ModportPort represents a single signal or task/function entry inside a modport declaration.
type ModportPort struct {
	Direction string // "input", "output", "inout", "ref", "import", "export"
	Name      string
	NameRange Range
}

// PackageDecl represents a SystemVerilog package declaration (package ... endpackage).
type PackageDecl struct {
	Name       string
	NameRange  Range
	Range      Range
	Imports    []*ImportDecl
	Params     []*ParamDecl
	Items      []ModuleItem
	Refs       []IdentifierRef
	MemberRefs []MemberRef
}

// ImportDecl represents a SystemVerilog package import or re-export
// (e.g. `import pkg::*;`, `import pkg::SYM;`, `export pkg::*;`, `export *::*;`).
type ImportDecl struct {
	IsExport         bool
	PackageName      string // package name or "*" for `export *::*;`
	PackageNameRange Range
	SymbolName       string // "*" for wildcard import/export, or specific symbol name
	SymbolNameRange  Range
	Range            Range
}

func (i *ImportDecl) ItemRange() Range { return i.Range }
func (i *ImportDecl) moduleItemNode()  {}

// IncludeDecl represents an `include "..." directive.
type IncludeDecl struct {
	Path         string
	ResolvedPath string
	Range        Range
}

// MacroDecl represents a `define macro declaration.
type MacroDecl struct {
	Name      string
	NameRange Range
	ValueText string
	Range     Range
}

// ModuleItem represents any declaration, statement, or block inside a module.
type ModuleItem interface {
	ItemRange() Range
	moduleItemNode()
}

// BitRange represents a packed or unpacked bit width specification such as [7:0] or [WIDTH-1:0].
type BitRange struct {
	MSB   string
	LSB   string
	Raw   string
	Range Range
}

// IdentifierRef records an identifier usage in an expression, assignment, sensitivity list, or port connection.
type IdentifierRef struct {
	Name  string
	Range Range
}

// MemberRef records a dot-qualified member access such as `bus.valid`, `pkt.addr`, or `u_sub.y`.
type MemberRef struct {
	BaseName   string
	MemberName string
	Range      Range // source range of MemberName
}

// WriteRef records a signal write on the LHS of a continuous or procedural assignment.
type WriteRef struct {
	Name          string
	Op            string // "=", "<=", "+=", "++", etc.
	IsMemberWrite bool   // true when writing to a member (`bus.valid = ...` or `pkt.addr = ...`)
	Range         Range
}

// ModuleDecl represents a Verilog module, SystemVerilog program, or SystemVerilog checker declaration
// (module ... endmodule, program ... endprogram, or checker ... endchecker).
type ModuleDecl struct {
	IsProgram  bool
	IsChecker  bool
	Name       string
	NameRange  Range
	Range      Range
	Imports    []*ImportDecl
	Params     []*ParamDecl
	Ports      []*PortDecl
	Items      []ModuleItem
	Refs       []IdentifierRef
	MemberRefs []MemberRef
}

func (m *ModuleDecl) ItemRange() Range { return m.Range }
func (m *ModuleDecl) moduleItemNode()  {}

// ClockingDecl represents a SystemVerilog clocking block ([default|global] clocking ... endclocking).
type ClockingDecl struct {
	Default   bool
	Global    bool
	Name      string
	NameRange Range
	Signals   []ClockingSignal
	Range     Range
	Refs      []IdentifierRef
}

func (c *ClockingDecl) ItemRange() Range { return c.Range }
func (c *ClockingDecl) moduleItemNode()  {}

// ClockingSignal represents a signal entry inside a clocking block.
type ClockingSignal struct {
	Direction string // "input", "output", "inout"
	Name      string
	NameRange Range
	Range     Range
}

// PortDecl represents a module or interface port declaration (input, output, inout, ref, or interface port).
type PortDecl struct {
	Direction          string // "input", "output", "inout", "ref", or "interface"
	NetType            string // "wire", "reg", "logic", "axi_if.master", or ""
	TypeArgs           []TypeParamArg
	InterfaceName      string // non-empty for typed interface ports (e.g. "axi_if")
	InterfaceNameRange Range
	ModportName        string // non-empty when a modport is specified (e.g. "master")
	ModportNameRange   Range
	Signed             bool
	Width              *BitRange
	MultiPacked        bool // true when declared with >1 packed dimensions (e.g. `logic [1:0][7:0] pipe;`)
	UnpackedDims       []*BitRange
	Name               string
	NameRange          Range
	Range              Range
}

func (d *PortDecl) ItemRange() Range { return d.Range }
func (d *PortDecl) moduleItemNode()  {}

// EnumMember represents a named enumerator inside an enum declaration.
type EnumMember struct {
	Name      string
	NameRange Range
	ValueText string
	Range     Range
}

// StructField represents a named member field inside a struct or union declaration.
type StructField struct {
	TypeDetail string
	Name       string
	NameRange  Range
	Range      Range
}

// TypedefDecl represents a SystemVerilog typedef declaration (including enum/struct/union).
type TypedefDecl struct {
	IsNettype    bool
	Name         string
	NameRange    Range
	BaseType     string
	TypeArgs     []TypeParamArg
	UnpackedDims []*BitRange
	EnumMembers  []EnumMember
	StructFields []StructField
	Range        Range
	Refs         []IdentifierRef
}

func (t *TypedefDecl) ItemRange() Range { return t.Range }
func (t *TypedefDecl) moduleItemNode()  {}

// NetDecl represents a net or variable declaration (wire, reg, integer, logic, user-defined type, etc.).
type NetDecl struct {
	Kind         string // "wire", "reg", "integer", "logic", or user-defined type name
	TypeArgs     []TypeParamArg
	Signed       bool
	Width        *BitRange
	MultiPacked  bool // true when declared with >1 packed dimensions (e.g. `logic [1:0][7:0] pipe;`)
	UnpackedDims []*BitRange
	Name         string
	NameRange    Range
	EnumMembers  []EnumMember
	StructFields []StructField
	Range        Range
}

func (d *NetDecl) ItemRange() Range { return d.Range }
func (d *NetDecl) moduleItemNode()  {}

// ParamDecl represents a parameter or localparam declaration.
type ParamDecl struct {
	Kind      string // "parameter", "localparam"
	Signed    bool
	Width     *BitRange
	Name      string
	NameRange Range
	ValueText string
	Range     Range
}

func (d *ParamDecl) ItemRange() Range { return d.Range }
func (d *ParamDecl) moduleItemNode()  {}

// AssignExpr captures the LHS and RHS expressions of an assignment for bit-width checking.
type AssignExpr struct {
	LHS   string
	RHS   string
	Op    string // "=", "<="
	Range Range
}

// PortConn captures a single named or positional port connection or parameter override in a ModuleInst.
type PortConn struct {
	Name  string // empty for positional connections
	Expr  string // connected expression text (empty for unconnected `.p()`)
	Range Range
}

// AssignStmt represents a continuous assignment (assign lhs = rhs;).
type AssignStmt struct {
	Range   Range
	Refs    []IdentifierRef
	Writes  []WriteRef
	Assigns []AssignExpr
}

func (s *AssignStmt) ItemRange() Range { return s.Range }
func (s *AssignStmt) moduleItemNode()  {}

// DefparamStmt represents a defparam statement (defparam u_sub.P = 16;).
type DefparamStmt struct {
	Range Range
	Refs  []IdentifierRef
}

func (s *DefparamStmt) ItemRange() Range { return s.Range }
func (s *DefparamStmt) moduleItemNode()  {}

// ProceduralBlock represents an always or initial block.
type ProceduralBlock struct {
	Kind    string // "always", "initial"
	Label   string
	Labels  []string
	Locals  []ModuleItem
	Range   Range
	Refs    []IdentifierRef
	Writes  []WriteRef
	Assigns []AssignExpr
}

func (b *ProceduralBlock) ItemRange() Range { return b.Range }
func (b *ProceduralBlock) moduleItemNode()  {}

// ModuleInst represents a module instantiation (e.g., alu u_alu (.clk(clk));).
type ModuleInst struct {
	ModuleName        string
	ModuleNameRange   Range
	InstanceName      string
	InstanceNameRange Range
	Range             Range
	Refs              []IdentifierRef
	PortRefs          []IdentifierRef // named port connections (e.g. `clk` in `.clk(clk)` or `.clk`)
	ImplicitPortRefs  []IdentifierRef // implicit `.sig` connections (subset of PortRefs without `(expr)`)
	ParamRefs         []IdentifierRef // named parameter overrides (e.g. `WIDTH` in `#(.WIDTH(8))`)
	PortConns         []PortConn      // port connection expressions for width checking
	ParamConns        []PortConn      // parameter override expressions for constant evaluation
	HasWildcard       bool            // true when `.*` wildcard port connection is present
	WildcardRange     Range           // source range of `.*`
}

func (m *ModuleInst) ItemRange() Range { return m.Range }
func (m *ModuleInst) moduleItemNode()  {}

// FunctionDecl represents a Verilog function declaration (function ... endfunction).
type FunctionDecl struct {
	IsLet      bool
	Automatic  bool
	Signed     bool
	ReturnType string // "integer" or ""
	Width      *BitRange
	Name       string
	NameRange  Range
	Params     []*PortDecl
	Locals     []ModuleItem
	Range      Range
	Refs       []IdentifierRef
}

func (f *FunctionDecl) ItemRange() Range { return f.Range }
func (f *FunctionDecl) moduleItemNode()  {}

// TaskDecl represents a Verilog task declaration (task ... endtask).
type TaskDecl struct {
	Automatic bool
	Name      string
	NameRange Range
	Params    []*PortDecl
	Locals    []ModuleItem
	Range     Range
	Refs      []IdentifierRef
}

func (t *TaskDecl) ItemRange() Range { return t.Range }
func (t *TaskDecl) moduleItemNode()  {}

// GenerateBlock represents a generate construct (generate...endgenerate, for-generate, if-generate, case-generate, or generate begin...end).
type GenerateBlock struct {
	Kind  string // "generate", "for", "if", "case", "begin"
	Label string
	Items []ModuleItem
	Range Range
	Refs  []IdentifierRef
}

func (g *GenerateBlock) ItemRange() Range { return g.Range }
func (g *GenerateBlock) moduleItemNode()  {}

// PropertyDecl represents a SystemVerilog property or sequence declaration
// (property ... endproperty or sequence ... endsequence).
type PropertyDecl struct {
	Kind      string // "property" or "sequence"
	Name      string
	NameRange Range
	Params    []*PortDecl
	Locals    []ModuleItem
	Range     Range
	Refs      []IdentifierRef
}

func (p *PropertyDecl) ItemRange() Range { return p.Range }
func (p *PropertyDecl) moduleItemNode()  {}

// AssertStmt represents an immediate or concurrent SystemVerilog assertion
// (assert, assume, cover, restrict).
type AssertStmt struct {
	Kind       string // "assert", "assume", "cover", "restrict"
	Concurrent bool   // true for `assert property (...)` or `cover sequence (...)`
	Label      string
	LabelRange Range
	Range      Range
	Refs       []IdentifierRef
}

func (a *AssertStmt) ItemRange() Range { return a.Range }
func (a *AssertStmt) moduleItemNode()  {}

// CovergroupDecl represents a SystemVerilog functional coverage group (covergroup ... endgroup).
type CovergroupDecl struct {
	Name      string
	NameRange Range
	Params    []*PortDecl
	Points    []CoverpointDecl
	Range     Range
	Refs      []IdentifierRef
}

func (c *CovergroupDecl) ItemRange() Range { return c.Range }
func (c *CovergroupDecl) moduleItemNode()  {}

// CoverpointDecl represents a coverpoint or cross item inside a covergroup.
type CoverpointDecl struct {
	Kind      string // "coverpoint" or "cross"
	Name      string
	NameRange Range
	Range     Range
}
