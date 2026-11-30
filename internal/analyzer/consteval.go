package analyzer

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"kvx/internal/ast"
	"kvx/internal/lexer"
)

// EvalConstExpr evaluates a Verilog/SystemVerilog constant integer expression string.
// lookup resolves constant identifiers (parameters, localparams, enum members).
// bitsLookup resolves `$bits(name)` queries when available (may be nil).
func EvalConstExpr(expr string, lookup func(string) (int64, bool), bitsLookup func(string) (int, bool)) (int64, bool) {
	if strings.TrimSpace(expr) == "" {
		return 0, false
	}
	toks := lexer.Tokenize(expr)
	if len(toks) == 0 || toks[0].Type == lexer.TokenEOF {
		return 0, false
	}
	p := &constEvalParser{
		toks:       toks,
		lookup:     lookup,
		bitsLookup: bitsLookup,
	}
	val, ok := p.parseTernary()
	if !ok || p.cur().Type != lexer.TokenEOF {
		return 0, false
	}
	return val, true
}

type constEvalParser struct {
	toks       []lexer.Token
	pos        int
	lookup     func(string) (int64, bool)
	bitsLookup func(string) (int, bool)
}

func (p *constEvalParser) cur() lexer.Token {
	if p.pos >= len(p.toks) {
		return p.toks[len(p.toks)-1]
	}
	return p.toks[p.pos]
}

func (p *constEvalParser) advance() lexer.Token {
	t := p.cur()
	if p.pos < len(p.toks) {
		p.pos++
	}
	return t
}

func (p *constEvalParser) parseTernary() (int64, bool) {
	cond, ok := p.parseLogOr()
	if !ok {
		return 0, false
	}
	if p.cur().Type == lexer.TokenQuestion {
		p.advance()
		tVal, tOK := p.parseTernary()
		if p.cur().Type != lexer.TokenColon {
			return 0, false
		}
		p.advance()
		fVal, fOK := p.parseTernary()
		if cond != 0 {
			return tVal, tOK
		}
		return fVal, fOK
	}
	return cond, true
}

func (p *constEvalParser) parseLogOr() (int64, bool) {
	left, ok := p.parseLogAnd()
	if !ok {
		return 0, false
	}
	for p.cur().Type == lexer.TokenLor {
		p.advance()
		right, rok := p.parseLogAnd()
		if !rok {
			return 0, false
		}
		if left != 0 || right != 0 {
			left = 1
		} else {
			left = 0
		}
	}
	return left, true
}

func (p *constEvalParser) parseLogAnd() (int64, bool) {
	left, ok := p.parseBitOr()
	if !ok {
		return 0, false
	}
	for p.cur().Type == lexer.TokenLand {
		p.advance()
		right, rok := p.parseBitOr()
		if !rok {
			return 0, false
		}
		if left != 0 && right != 0 {
			left = 1
		} else {
			left = 0
		}
	}
	return left, true
}

func (p *constEvalParser) parseBitOr() (int64, bool) {
	left, ok := p.parseBitXor()
	if !ok {
		return 0, false
	}
	for p.cur().Type == lexer.TokenPipe {
		p.advance()
		right, rok := p.parseBitXor()
		if !rok {
			return 0, false
		}
		left |= right
	}
	return left, true
}

func (p *constEvalParser) parseBitXor() (int64, bool) {
	left, ok := p.parseBitAnd()
	if !ok {
		return 0, false
	}
	for p.cur().Type == lexer.TokenCaret || p.cur().Type == lexer.TokenXnor {
		op := p.advance().Type
		right, rok := p.parseBitAnd()
		if !rok {
			return 0, false
		}
		if op == lexer.TokenCaret {
			left ^= right
		} else {
			left = ^(left ^ right)
		}
	}
	return left, true
}

func (p *constEvalParser) parseBitAnd() (int64, bool) {
	left, ok := p.parseEquality()
	if !ok {
		return 0, false
	}
	for p.cur().Type == lexer.TokenAmp {
		p.advance()
		right, rok := p.parseEquality()
		if !rok {
			return 0, false
		}
		left &= right
	}
	return left, true
}

func (p *constEvalParser) parseEquality() (int64, bool) {
	left, ok := p.parseRelational()
	if !ok {
		return 0, false
	}
	for p.cur().Type == lexer.TokenEq || p.cur().Type == lexer.TokenNeq ||
		p.cur().Type == lexer.TokenCaseEq || p.cur().Type == lexer.TokenCaseNeq {
		op := p.advance().Type
		right, rok := p.parseRelational()
		if !rok {
			return 0, false
		}
		eq := left == right
		if op == lexer.TokenNeq || op == lexer.TokenCaseNeq {
			eq = !eq
		}
		if eq {
			left = 1
		} else {
			left = 0
		}
	}
	return left, true
}

func (p *constEvalParser) parseRelational() (int64, bool) {
	left, ok := p.parseShift()
	if !ok {
		return 0, false
	}
	for p.cur().Type == lexer.TokenLt || p.cur().Type == lexer.TokenLeq ||
		p.cur().Type == lexer.TokenGt || p.cur().Type == lexer.TokenGeq {
		op := p.advance().Type
		right, rok := p.parseShift()
		if !rok {
			return 0, false
		}
		var cond bool
		switch op {
		case lexer.TokenLt:
			cond = left < right
		case lexer.TokenLeq:
			cond = left <= right
		case lexer.TokenGt:
			cond = left > right
		case lexer.TokenGeq:
			cond = left >= right
		}
		if cond {
			left = 1
		} else {
			left = 0
		}
	}
	return left, true
}

func (p *constEvalParser) parseShift() (int64, bool) {
	left, ok := p.parseAddSub()
	if !ok {
		return 0, false
	}
	for p.cur().Type == lexer.TokenShl || p.cur().Type == lexer.TokenShr ||
		p.cur().Type == lexer.TokenAshl || p.cur().Type == lexer.TokenAshr {
		op := p.advance().Type
		right, rok := p.parseAddSub()
		if !rok || right < 0 || right > 63 {
			return 0, false
		}
		switch op {
		case lexer.TokenShl, lexer.TokenAshl:
			left <<= uint(right)
		case lexer.TokenShr:
			left = int64(uint64(left) >> uint(right))
		case lexer.TokenAshr:
			left >>= uint(right)
		}
	}
	return left, true
}

func (p *constEvalParser) parseAddSub() (int64, bool) {
	left, ok := p.parseMulDiv()
	if !ok {
		return 0, false
	}
	for p.cur().Type == lexer.TokenPlus || p.cur().Type == lexer.TokenMinus {
		op := p.advance().Type
		right, rok := p.parseMulDiv()
		if !rok {
			return 0, false
		}
		if op == lexer.TokenPlus {
			left += right
		} else {
			left -= right
		}
	}
	return left, true
}

func (p *constEvalParser) parseMulDiv() (int64, bool) {
	left, ok := p.parsePower()
	if !ok {
		return 0, false
	}
	for p.cur().Type == lexer.TokenStar || p.cur().Type == lexer.TokenSlash || p.cur().Type == lexer.TokenPercent {
		op := p.advance().Type
		right, rok := p.parsePower()
		if !rok {
			return 0, false
		}
		switch op {
		case lexer.TokenStar:
			left *= right
		case lexer.TokenSlash:
			if right == 0 {
				return 0, false
			}
			left /= right
		case lexer.TokenPercent:
			if right == 0 {
				return 0, false
			}
			left %= right
		}
	}
	return left, true
}

func (p *constEvalParser) parsePower() (int64, bool) {
	left, ok := p.parseUnary()
	if !ok {
		return 0, false
	}
	if p.cur().Type == lexer.TokenPower {
		p.advance()
		right, rok := p.parsePower()
		if !rok || right < 0 || right > 62 {
			return 0, false
		}
		res := int64(1)
		base := left
		exp := right
		for exp > 0 {
			if exp&1 == 1 {
				res *= base
			}
			exp >>= 1
			if exp > 0 {
				base *= base
			}
		}
		return res, true
	}
	return left, true
}

func (p *constEvalParser) parseUnary() (int64, bool) {
	switch p.cur().Type {
	case lexer.TokenPlus:
		p.advance()
		return p.parseUnary()
	case lexer.TokenMinus:
		p.advance()
		v, ok := p.parseUnary()
		return -v, ok
	case lexer.TokenBang:
		p.advance()
		v, ok := p.parseUnary()
		if !ok {
			return 0, false
		}
		if v == 0 {
			return 1, true
		}
		return 0, true
	case lexer.TokenTilde:
		p.advance()
		v, ok := p.parseUnary()
		return ^v, ok
	default:
		return p.parsePrimary()
	}
}

func (p *constEvalParser) parsePrimary() (int64, bool) {
	tok := p.cur()
	switch tok.Type {
	case lexer.TokenNumber:
		p.advance()
		val, _, _, ok := parseVerilogNumber(tok.Literal)
		return val, ok

	case lexer.TokenLParen:
		p.advance()
		v, ok := p.parseTernary()
		if !ok || p.cur().Type != lexer.TokenRParen {
			return 0, false
		}
		p.advance()
		return v, true

	case lexer.TokenSystemIdent:
		p.advance()
		if p.cur().Type != lexer.TokenLParen {
			return 0, false
		}
		p.advance() // '('
		switch tok.Literal {
		case "$clog2":
			arg, ok := p.parseTernary()
			if !ok || p.cur().Type != lexer.TokenRParen {
				return 0, false
			}
			p.advance()
			if arg <= 1 {
				return 0, true
			}
			return int64(bits.Len64(uint64(arg - 1))), true
		case "$bits":
			if p.cur().Type == lexer.TokenIdent && p.bitsLookup != nil {
				name := p.advance().Literal
				if p.cur().Type == lexer.TokenColonColon && p.pos+1 < len(p.toks) {
					p.advance()
					name = name + "::" + p.advance().Literal
				}
				if p.cur().Type != lexer.TokenRParen {
					return 0, false
				}
				p.advance()
				if w, ok := p.bitsLookup(name); ok && w > 0 {
					return int64(w), true
				}
			}
			return 0, false
		default:
			return 0, false
		}

	case lexer.TokenIdent:
		p.advance()
		name := tok.Literal
		if p.cur().Type == lexer.TokenColonColon {
			p.advance()
			if p.cur().Type != lexer.TokenIdent {
				return 0, false
			}
			name = name + "::" + p.advance().Literal
		}
		if p.lookup == nil {
			return 0, false
		}
		return p.lookup(name)

	default:
		return 0, false
	}
}

// parseVerilogNumber parses a Verilog integer or based literal (e.g. "42", "8'hFF", "4'b1010", "'d5", "'0").
// Returns (value, bitWidth, isSized, ok).
func parseVerilogNumber(lit string) (int64, int, bool, bool) {
	s := strings.ReplaceAll(lit, "_", "")
	if s == "" || strings.ContainsAny(s, ".eE") {
		// Allow hex literals containing 'e'/'E' (e.g. 8'hEE) by checking for '\'' first.
		if !strings.ContainsRune(s, '\'') {
			return 0, 0, false, false
		}
	}

	tickIdx := strings.IndexByte(s, '\'')
	if tickIdx < 0 {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0, 0, false, false
		}
		return v, 0, false, true
	}

	width := 0
	sized := false
	if tickIdx > 0 {
		w, err := strconv.Atoi(s[:tickIdx])
		if err != nil || w <= 0 {
			return 0, 0, false, false
		}
		width = w
		sized = true
	}

	rest := strings.TrimSpace(s[tickIdx+1:])
	if rest == "" {
		return 0, 0, false, false
	}

	// Unsized fill literals: '0, '1, 'x, 'z
	if !sized && len(rest) == 1 {
		switch rest[0] {
		case '0':
			return 0, 0, false, true
		case '1':
			return -1, 0, false, true
		default:
			return 0, 0, false, false
		}
	}

	if rest[0] == 's' || rest[0] == 'S' {
		rest = rest[1:]
		if rest == "" {
			return 0, 0, false, false
		}
	}

	base := 10
	switch rest[0] {
	case 'b', 'B':
		base = 2
	case 'o', 'O':
		base = 8
	case 'd', 'D':
		base = 10
	case 'h', 'H':
		base = 16
	default:
		return 0, 0, false, false
	}

	digits := strings.TrimSpace(rest[1:])
	if digits == "" || strings.ContainsAny(digits, "xXzZ?") {
		// Still return known width for sized X/Z literals like `8'hXX` or `4'bxxxx`!
		return 0, width, sized, false
	}
	uval, err := strconv.ParseUint(digits, base, 64)
	if err != nil {
		return 0, width, sized, false
	}
	return int64(uval), width, sized, true
}

func builtinIntegralWidth(typeName string) int {
	switch typeName {
	case "wire", "uwire", "reg", "logic", "bit",
		"tri", "tri0", "tri1", "triand", "trior", "trireg",
		"supply0", "supply1", "wand", "wor":
		return 1
	case "byte":
		return 8
	case "shortint":
		return 16
	case "int", "integer":
		return 32
	case "longint", "time":
		return 64
	default:
		return 0
	}
}

func evalBitRangeWidth(r *ast.BitRange, lookup func(string) (int64, bool), bitsLookup func(string) (int, bool)) int {
	if r == nil || r.MSB == "" {
		return 0
	}
	if r.LSB == "" {
		return 0
	}
	msb, okM := EvalConstExpr(r.MSB, lookup, bitsLookup)
	lsb, okL := EvalConstExpr(r.LSB, lookup, bitsLookup)
	if !okM || !okL {
		return 0
	}
	diff := msb - lsb
	if diff < 0 {
		diff = -diff
	}
	return int(diff) + 1
}

// buildConstLookup constructs a memoized constant lookup function for a module scope
// (including global/package parameters and optional instantiation parameter overrides).
func buildConstLookup(
	mod *ast.ModuleDecl,
	scope *ModuleScope,
	globals map[string]*Symbol,
	allPkgs map[string]*PackageScope,
	overrides map[string]int64,
) (func(string) (int64, bool), func(string) (int, bool)) {
	paramExprs := make(map[string]string)

	// Collect package & global parameter expressions
	for name, sym := range globals {
		if sym != nil && sym.Kind == KindParam && sym.ConstValue != nil {
			paramExprs[name] = strconv.FormatInt(*sym.ConstValue, 10)
		}
	}

	var collectParams func(items []ast.ModuleItem)
	collectParams = func(items []ast.ModuleItem) {
		for _, item := range items {
			switch d := item.(type) {
			case *ast.ParamDecl:
				if d.Name != "" && d.ValueText != "" {
					paramExprs[d.Name] = d.ValueText
				}
			case *ast.TypedefDecl:
				var nextVal int64
				for _, em := range d.EnumMembers {
					if em.ValueText != "" {
						paramExprs[em.Name] = em.ValueText
					} else if em.Name != "" {
						paramExprs[em.Name] = strconv.FormatInt(nextVal, 10)
					}
					nextVal++
				}
			case *ast.GenerateBlock:
				collectParams(d.Items)
			}
		}
	}
	if mod != nil {
		for _, p := range mod.Params {
			if p.Name != "" && p.ValueText != "" {
				paramExprs[p.Name] = p.ValueText
			}
		}
		collectParams(mod.Items)
	}

	cache := make(map[string]int64)
	failed := make(map[string]bool)
	visiting := make(map[string]bool)
	for k, v := range overrides {
		cache[k] = v
	}

	var lookup func(string) (int64, bool)
	var bitsLookup func(string) (int, bool)

	bitsLookup = func(name string) (int, bool) {
		if scope != nil {
			if sym, ok := scope.Symbols[name]; ok && sym != nil && sym.BitWidth > 0 {
				return sym.BitWidth, true
			}
		}
		if sym, ok := globals[name]; ok && sym != nil && sym.BitWidth > 0 {
			return sym.BitWidth, true
		}
		if w := builtinIntegralWidth(name); w > 0 {
			return w, true
		}
		return 0, false
	}

	lookup = func(name string) (int64, bool) {
		if v, ok := cache[name]; ok {
			return v, true
		}
		if failed[name] || visiting[name] {
			return 0, false
		}
		if strings.Contains(name, "::") {
			parts := strings.SplitN(name, "::", 2)
			if pkgScope, ok := allPkgs[parts[0]]; ok && pkgScope != nil {
				if sym, exists := pkgScope.Symbols[parts[1]]; exists && sym != nil && sym.ConstValue != nil {
					cache[name] = *sym.ConstValue
					return *sym.ConstValue, true
				}
			}
			failed[name] = true
			return 0, false
		}
		if expr, ok := paramExprs[name]; ok {
			visiting[name] = true
			v, evalOK := EvalConstExpr(expr, lookup, bitsLookup)
			delete(visiting, name)
			if evalOK {
				cache[name] = v
				return v, true
			}
		}
		if scope != nil {
			if sym, ok := scope.Symbols[name]; ok && sym != nil && sym.ConstValue != nil {
				cache[name] = *sym.ConstValue
				return *sym.ConstValue, true
			}
		}
		failed[name] = true
		return 0, false
	}

	return lookup, bitsLookup
}

// evaluateModuleWidths evaluates constant parameter values and signal/port bit-widths
// for a module scope, then runs conservative bit-width checks on assignments.
func evaluateModuleWidths(
	mod *ast.ModuleDecl,
	scope *ModuleScope,
	globals map[string]*Symbol,
	allPkgs map[string]*PackageScope,
	diags *[]SemanticDiagnostic,
) {
	if mod == nil || scope == nil {
		return
	}

	lookup, bitsLookup := buildConstLookup(mod, scope, globals, allPkgs, nil)

	// 1. Evaluate all parameter / localparam / specparam / enum constant values.
	for _, sym := range scope.Order {
		if sym.Kind == KindParam {
			if v, ok := lookup(sym.Name); ok {
				val := v
				sym.ConstValue = &val
			}
		}
	}

	// 2. Compute declared BitWidth for typedefs, ports, and nets.
	var evalItems func(items []ast.ModuleItem)
	evalItems = func(items []ast.ModuleItem) {
		for _, item := range items {
			switch d := item.(type) {
			case *ast.TypedefDecl:
				if sym, ok := scope.Symbols[d.Name]; ok && sym != nil && len(d.StructFields) == 0 && len(d.EnumMembers) == 0 && len(d.UnpackedDims) == 0 {
					sym.BitWidth = evalTypedefWidth(d.BaseType, lookup, bitsLookup, scope.Symbols, globals)
				}
			case *ast.PortDecl:
				if sym, ok := scope.Symbols[d.Name]; ok && sym != nil && len(d.UnpackedDims) == 0 && d.InterfaceName == "" {
					if w := evalDeclWidth(d.NetType, d.Width, lookup, bitsLookup, scope.Symbols, globals); w > 0 {
						sym.BitWidth = w
					}
				}
			case *ast.NetDecl:
				if sym, ok := scope.Symbols[d.Name]; ok && sym != nil && !d.MultiPacked && len(d.UnpackedDims) == 0 && len(d.StructFields) == 0 && len(d.EnumMembers) == 0 {
					if w := evalDeclWidth(d.Kind, d.Width, lookup, bitsLookup, scope.Symbols, globals); w > 0 {
						sym.BitWidth = w
					}
				}
			case *ast.GenerateBlock:
				evalItems(d.Items)
			}
		}
	}
	evalItems(mod.Items)

	// 3. Check continuous and procedural assignment bit-widths.
	checkAssignList := func(assigns []ast.AssignExpr) {
		for _, a := range assigns {
			if a.Range.File != "" {
				continue
			}
			lhsW, _ := evalExprWidth(a.LHS, scope.Symbols, globals, lookup, bitsLookup)
			rhsW, rhsIsArith := evalExprWidth(a.RHS, scope.Symbols, globals, lookup, bitsLookup)
			if lhsW <= 0 || rhsW <= 0 || lhsW == rhsW {
				continue
			}
			if rhsW > lhsW {
				*diags = append(*diags, SemanticDiagnostic{
					Range:   a.Range,
					Message: fmt.Sprintf("width mismatch in assignment: LHS is %d bits, RHS is %d bits (truncation)", lhsW, rhsW),
					IsError: false,
				})
			} else if !rhsIsArith {
				*diags = append(*diags, SemanticDiagnostic{
					Range:   a.Range,
					Message: fmt.Sprintf("width mismatch in assignment: LHS is %d bits, RHS is %d bits", lhsW, rhsW),
					IsError: false,
				})
			}
		}
	}

	var checkItems func(items []ast.ModuleItem)
	checkItems = func(items []ast.ModuleItem) {
		for _, item := range items {
			switch d := item.(type) {
			case *ast.AssignStmt:
				checkAssignList(d.Assigns)
			case *ast.ProceduralBlock:
				checkAssignList(d.Assigns)
			case *ast.GenerateBlock:
				checkItems(d.Items)
			}
		}
	}
	checkItems(mod.Items)
}

func evalDeclWidth(
	typeName string,
	width *ast.BitRange,
	lookup func(string) (int64, bool),
	bitsLookup func(string) (int, bool),
	modSyms map[string]*Symbol,
	globals map[string]*Symbol,
) int {
	if width != nil {
		return evalBitRangeWidth(width, lookup, bitsLookup)
	}
	if typeName == "" {
		return 1 // implicit 1-bit port/wire in Verilog
	}
	if w := builtinIntegralWidth(typeName); w > 0 {
		return w
	}
	if sym, ok := modSyms[typeName]; ok && sym != nil && sym.Kind == KindType && sym.BitWidth > 0 {
		return sym.BitWidth
	}
	if sym, ok := globals[typeName]; ok && sym != nil && sym.Kind == KindType && sym.BitWidth > 0 {
		return sym.BitWidth
	}
	return 0
}

func evalTypedefWidth(
	baseType string,
	lookup func(string) (int64, bool),
	bitsLookup func(string) (int, bool),
	modSyms map[string]*Symbol,
	globals map[string]*Symbol,
) int {
	if baseType == "" {
		return 0
	}
	if lb := strings.IndexByte(baseType, '['); lb >= 0 {
		if rb := strings.IndexByte(baseType[lb:], ']'); rb > 0 {
			inner := baseType[lb+1 : lb+rb]
			if colon := strings.IndexByte(inner, ':'); colon >= 0 {
				return evalBitRangeWidth(&ast.BitRange{
					MSB: strings.TrimSpace(inner[:colon]),
					LSB: strings.TrimSpace(inner[colon+1:]),
				}, lookup, bitsLookup)
			}
		}
	}
	fields := strings.Fields(baseType)
	if len(fields) == 0 {
		return 0
	}
	return evalDeclWidth(fields[0], nil, lookup, bitsLookup, modSyms, globals)
}

// evalExprWidth conservatively estimates the bit-width of an expression string.
// Returns (0, false) whenever the width cannot be determined with certainty (e.g. unsized
// literals, function calls, struct members, unpacked arrays) to avoid false-positive warnings.
func evalExprWidth(
	expr string,
	modSyms map[string]*Symbol,
	globals map[string]*Symbol,
	lookup func(string) (int64, bool),
	bitsLookup func(string) (int, bool),
) (int, bool) {
	toks := lexer.Tokenize(expr)
	if len(toks) > 0 && toks[len(toks)-1].Type == lexer.TokenEOF {
		toks = toks[:len(toks)-1]
	}
	if len(toks) == 0 {
		return 0, false
	}
	return evalTokenSliceWidth(toks, modSyms, globals, lookup, bitsLookup)
}

func evalTokenSliceWidth(
	toks []lexer.Token,
	modSyms map[string]*Symbol,
	globals map[string]*Symbol,
	lookup func(string) (int64, bool),
	bitsLookup func(string) (int, bool),
) (int, bool) {
	// Strip outer balanced parentheses: `(expr)`
	for len(toks) >= 2 && toks[0].Type == lexer.TokenLParen && toks[len(toks)-1].Type == lexer.TokenRParen &&
		isOuterParenPair(toks) {
		toks = toks[1 : len(toks)-1]
	}
	if len(toks) == 0 {
		return 0, false
	}

	// Single token: sized number literal or plain signal identifier
	if len(toks) == 1 {
		t := toks[0]
		switch t.Type {
		case lexer.TokenNumber:
			_, w, sized, _ := parseVerilogNumber(t.Literal)
			if sized && w > 0 {
				return w, false
			}
			return 0, false
		case lexer.TokenIdent:
			sym := modSyms[t.Literal]
			if sym == nil {
				sym = globals[t.Literal]
			}
			if sym != nil && (sym.Kind == KindPort || sym.Kind == KindNet) &&
				len(sym.UnpackedDims) == 0 && len(sym.Fields) == 0 && sym.BitWidth > 0 {
				return sym.BitWidth, false
			}
			return 0, false
		default:
			return 0, false
		}
	}

	// Ternary `cond ? a : b` at top level
	if qIdx, cIdx := findTopLevelTernary(toks); qIdx > 0 && cIdx > qIdx {
		wA, arithA := evalTokenSliceWidth(toks[qIdx+1:cIdx], modSyms, globals, lookup, bitsLookup)
		wB, arithB := evalTokenSliceWidth(toks[cIdx+1:], modSyms, globals, lookup, bitsLookup)
		if wA > 0 && wB > 0 {
			if wB > wA {
				return wB, arithA || arithB
			}
			return wA, arithA || arithB
		}
		return 0, false
	}

	// Logical / relational / equality binary operators at top level -> 1 bit
	if opIdx, opType := findLowestPrecedenceBinaryOp(toks); opIdx > 0 && opIdx < len(toks)-1 {
		switch opType {
		case lexer.TokenLor, lexer.TokenLand,
			lexer.TokenEq, lexer.TokenNeq, lexer.TokenCaseEq, lexer.TokenCaseNeq,
			lexer.TokenLt, lexer.TokenLeq, lexer.TokenGt, lexer.TokenGeq:
			return 1, false
		case lexer.TokenPipe, lexer.TokenCaret, lexer.TokenXnor, lexer.TokenAmp:
			wL, _ := evalTokenSliceWidth(toks[:opIdx], modSyms, globals, lookup, bitsLookup)
			wR, _ := evalTokenSliceWidth(toks[opIdx+1:], modSyms, globals, lookup, bitsLookup)
			if wL > 0 && wR > 0 {
				if wR > wL {
					return wR, false
				}
				return wL, false
			}
			return 0, false
		case lexer.TokenPlus, lexer.TokenMinus, lexer.TokenStar, lexer.TokenSlash, lexer.TokenPercent:
			wL, _ := evalTokenSliceWidth(toks[:opIdx], modSyms, globals, lookup, bitsLookup)
			wR, _ := evalTokenSliceWidth(toks[opIdx+1:], modSyms, globals, lookup, bitsLookup)
			if wL > 0 && wR > 0 {
				if wR > wL {
					return wR, true
				}
				return wL, true
			}
			return 0, false
		case lexer.TokenShl, lexer.TokenShr, lexer.TokenAshl, lexer.TokenAshr:
			wL, _ := evalTokenSliceWidth(toks[:opIdx], modSyms, globals, lookup, bitsLookup)
			return wL, true
		}
	}

	// Unary operators
	switch toks[0].Type {
	case lexer.TokenBang:
		return 1, false
	case lexer.TokenAmp, lexer.TokenPipe, lexer.TokenCaret, lexer.TokenXnor:
		// Reduction operator (&a, |a, ^a) -> 1 bit
		return 1, false
	case lexer.TokenTilde:
		// `~&a`, `~|a`, `~^a` reduction -> 1 bit; `~a` bitwise NOT -> width(a)
		if len(toks) >= 2 && (toks[1].Type == lexer.TokenAmp || toks[1].Type == lexer.TokenPipe || toks[1].Type == lexer.TokenCaret) {
			return 1, false
		}
		return evalTokenSliceWidth(toks[1:], modSyms, globals, lookup, bitsLookup)
	case lexer.TokenPlus, lexer.TokenMinus:
		w, _ := evalTokenSliceWidth(toks[1:], modSyms, globals, lookup, bitsLookup)
		return w, true
	}

	// Concatenation `{a, b}` or Replication `{N{expr}}`
	if toks[0].Type == lexer.TokenLBrace && toks[len(toks)-1].Type == lexer.TokenRBrace && isOuterBracePair(toks) {
		inner := toks[1 : len(toks)-1]
		parts := splitTopLevelCommaTokens(inner)
		if len(parts) == 1 {
			// Check replication `{N{expr}}`
			if lb := findTopLevelLBrace(parts[0]); lb > 0 && parts[0][len(parts[0])-1].Type == lexer.TokenRBrace {
				repExpr := tokensToRawString(parts[0][:lb])
				repCount, ok := EvalConstExpr(repExpr, lookup, bitsLookup)
				if ok && repCount > 0 {
					elemW, _ := evalTokenSliceWidth(parts[0][lb+1:len(parts[0])-1], modSyms, globals, lookup, bitsLookup)
					if elemW > 0 {
						return int(repCount) * elemW, false
					}
				}
				return 0, false
			}
		}
		total := 0
		for _, part := range parts {
			pw, _ := evalTokenSliceWidth(part, modSyms, globals, lookup, bitsLookup)
			if pw <= 0 {
				return 0, false
			}
			total += pw
		}
		return total, false
	}

	// Bit-select or part-select on a plain non-array signal: `sig[3]`, `sig[7:4]`, `sig[i +: 8]`, `sig[i -: 4]`
	if toks[0].Type == lexer.TokenIdent && len(toks) >= 4 &&
		toks[1].Type == lexer.TokenLBracket && toks[len(toks)-1].Type == lexer.TokenRBracket &&
		isOuterBracketPair(toks[1:]) {
		sym := modSyms[toks[0].Literal]
		if sym == nil {
			sym = globals[toks[0].Literal]
		}
		if sym != nil && (len(sym.UnpackedDims) > 0 || sym.MultiPacked) {
			// Indexing an unpacked or multi-dimensional packed array yields an element slice, not a 1-bit select.
			return 0, false
		}
		inner := toks[2 : len(toks)-1]
		// Check indexed part-select `+: W` or `-: W`
		for i := 0; i < len(inner); i++ {
			if (inner[i].Type == lexer.TokenPlus || inner[i].Type == lexer.TokenMinus) &&
				i+1 < len(inner) && inner[i+1].Type == lexer.TokenColon {
				wExpr := tokensToRawString(inner[i+2:])
				if wVal, ok := EvalConstExpr(wExpr, lookup, bitsLookup); ok && wVal > 0 {
					return int(wVal), false
				}
				return 0, false
			}
			if inner[i].Type == lexer.TokenColon {
				msb, okM := EvalConstExpr(tokensToRawString(inner[:i]), lookup, bitsLookup)
				lsb, okL := EvalConstExpr(tokensToRawString(inner[i+1:]), lookup, bitsLookup)
				if okM && okL {
					diff := msb - lsb
					if diff < 0 {
						diff = -diff
					}
					return int(diff) + 1, false
				}
				return 0, false
			}
		}
		// Single bit-select `sig[idx]` -> 1 bit
		return 1, false
	}

	return 0, false
}

func tokensToRawString(toks []lexer.Token) string {
	var b strings.Builder
	for i, t := range toks {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(t.Literal)
	}
	return b.String()
}

func isOuterParenPair(toks []lexer.Token) bool {
	depth := 0
	for i, t := range toks {
		if t.Type == lexer.TokenLParen {
			depth++
		} else if t.Type == lexer.TokenRParen {
			depth--
			if depth == 0 && i < len(toks)-1 {
				return false
			}
		}
	}
	return depth == 0
}

func isOuterBracePair(toks []lexer.Token) bool {
	depth := 0
	for i, t := range toks {
		if t.Type == lexer.TokenLBrace {
			depth++
		} else if t.Type == lexer.TokenRBrace {
			depth--
			if depth == 0 && i < len(toks)-1 {
				return false
			}
		}
	}
	return depth == 0
}

func isOuterBracketPair(toks []lexer.Token) bool {
	depth := 0
	for i, t := range toks {
		if t.Type == lexer.TokenLBracket {
			depth++
		} else if t.Type == lexer.TokenRBracket {
			depth--
			if depth == 0 && i < len(toks)-1 {
				return false
			}
		}
	}
	return depth == 0
}

func findTopLevelTernary(toks []lexer.Token) (int, int) {
	paren, bracket, brace := 0, 0, 0
	qIdx := -1
	qDepth := 0
	for i, t := range toks {
		switch t.Type {
		case lexer.TokenLParen:
			paren++
		case lexer.TokenRParen:
			paren--
		case lexer.TokenLBracket:
			bracket++
		case lexer.TokenRBracket:
			bracket--
		case lexer.TokenLBrace:
			brace++
		case lexer.TokenRBrace:
			brace--
		case lexer.TokenQuestion:
			if paren == 0 && bracket == 0 && brace == 0 {
				if qIdx < 0 {
					qIdx = i
				}
				qDepth++
			}
		case lexer.TokenColon:
			if paren == 0 && bracket == 0 && brace == 0 && qDepth > 0 {
				qDepth--
				if qDepth == 0 {
					return qIdx, i
				}
			}
		}
	}
	return -1, -1
}

func binaryOpPrecedence(t lexer.TokenType) int {
	switch t {
	case lexer.TokenLor:
		return 1
	case lexer.TokenLand:
		return 2
	case lexer.TokenPipe:
		return 3
	case lexer.TokenCaret, lexer.TokenXnor:
		return 4
	case lexer.TokenAmp:
		return 5
	case lexer.TokenEq, lexer.TokenNeq, lexer.TokenCaseEq, lexer.TokenCaseNeq:
		return 6
	case lexer.TokenLt, lexer.TokenLeq, lexer.TokenGt, lexer.TokenGeq:
		return 7
	case lexer.TokenShl, lexer.TokenShr, lexer.TokenAshl, lexer.TokenAshr:
		return 8
	case lexer.TokenPlus, lexer.TokenMinus:
		return 9
	case lexer.TokenStar, lexer.TokenSlash, lexer.TokenPercent:
		return 10
	default:
		return 0
	}
}

func findLowestPrecedenceBinaryOp(toks []lexer.Token) (int, lexer.TokenType) {
	paren, bracket, brace := 0, 0, 0
	bestIdx := -1
	bestPrec := 100
	var bestType lexer.TokenType
	for i, t := range toks {
		switch t.Type {
		case lexer.TokenLParen:
			paren++
		case lexer.TokenRParen:
			paren--
		case lexer.TokenLBracket:
			bracket++
		case lexer.TokenRBracket:
			bracket--
		case lexer.TokenLBrace:
			brace++
		case lexer.TokenRBrace:
			brace--
		default:
			if paren == 0 && bracket == 0 && brace == 0 && i > 0 {
				prec := binaryOpPrecedence(t.Type)
				// Ensure previous token isn't another operator (which would make this unary)
				if prec > 0 && prec <= bestPrec && !isPrefixOrBinaryOp(toks[i-1].Type) {
					bestPrec = prec
					bestIdx = i
					bestType = t.Type
				}
			}
		}
	}
	return bestIdx, bestType
}

func isPrefixOrBinaryOp(t lexer.TokenType) bool {
	if binaryOpPrecedence(t) > 0 {
		return true
	}
	return t == lexer.TokenBang || t == lexer.TokenTilde || t == lexer.TokenQuestion || t == lexer.TokenColon
}

func splitTopLevelCommaTokens(toks []lexer.Token) [][]lexer.Token {
	var out [][]lexer.Token
	paren, bracket, brace := 0, 0, 0
	start := 0
	for i, t := range toks {
		switch t.Type {
		case lexer.TokenLParen:
			paren++
		case lexer.TokenRParen:
			paren--
		case lexer.TokenLBracket:
			bracket++
		case lexer.TokenRBracket:
			bracket--
		case lexer.TokenLBrace:
			brace++
		case lexer.TokenRBrace:
			brace--
		case lexer.TokenComma:
			if paren == 0 && bracket == 0 && brace == 0 {
				out = append(out, toks[start:i])
				start = i + 1
			}
		}
	}
	if start < len(toks) {
		out = append(out, toks[start:])
	}
	return out
}

func findTopLevelLBrace(toks []lexer.Token) int {
	paren, bracket := 0, 0
	for i, t := range toks {
		switch t.Type {
		case lexer.TokenLParen:
			paren++
		case lexer.TokenRParen:
			paren--
		case lexer.TokenLBracket:
			bracket++
		case lexer.TokenRBracket:
			bracket--
		case lexer.TokenLBrace:
			if paren == 0 && bracket == 0 {
				return i
			}
		}
	}
	return -1
}

// validateInstPortWidths checks connected expression bit-widths against target module port widths,
// taking into account any parameter overrides `#(...)` on the instantiation.
func (a *Analysis) validateInstPortWidths(
	inst *ast.ModuleInst,
	targetScope *ModuleScope,
	callerMod *ast.ModuleDecl,
	callerScope *ModuleScope,
) {
	if inst == nil || targetScope == nil || targetScope.Module == nil || len(inst.PortConns) == 0 {
		return
	}
	// If the caller module uses `defparam`, parameter overrides may happen out-of-band after instantiation.
	if callerMod != nil {
		for _, item := range callerMod.Items {
			if _, isDefparam := item.(*ast.DefparamStmt); isDefparam {
				return
			}
		}
	}

	callerLookup, callerBitsLookup := buildConstLookup(callerMod, callerScope, a.GlobalSymbols, a.AllPackages, nil)

	// Evaluate parameter overrides from `#(...)` in the caller's constant environment.
	overrides := make(map[string]int64)
	posIdx := 0
	for _, pc := range inst.ParamConns {
		if pc.Expr == "" {
			if pc.Name == "" {
				posIdx++
			}
			continue
		}
		val, ok := EvalConstExpr(pc.Expr, callerLookup, callerBitsLookup)
		if !ok {
			if pc.Name == "" {
				posIdx++
			}
			continue
		}
		if pc.Name != "" {
			overrides[pc.Name] = val
		} else {
			if posIdx < len(targetScope.Module.Params) {
				overrides[targetScope.Module.Params[posIdx].Name] = val
			}
			posIdx++
		}
	}

	targetLookup, targetBitsLookup := buildConstLookup(targetScope.Module, targetScope, a.GlobalSymbols, a.AllPackages, overrides)

	// Map port name -> *ast.PortDecl
	portByName := make(map[string]*ast.PortDecl, len(targetScope.Module.Ports))
	for _, p := range targetScope.Module.Ports {
		if p.Name != "" {
			portByName[p.Name] = p
		}
	}

	for idx, conn := range inst.PortConns {
		if conn.Expr == "" || conn.Range.File != "" {
			continue
		}
		var port *ast.PortDecl
		if conn.Name != "" {
			port = portByName[conn.Name]
		} else if idx < len(targetScope.Module.Ports) {
			port = targetScope.Module.Ports[idx]
		}
		if port == nil || len(port.UnpackedDims) > 0 || port.InterfaceName != "" {
			continue
		}
		portW := evalDeclWidth(port.NetType, port.Width, targetLookup, targetBitsLookup, targetScope.Symbols, a.GlobalSymbols)
		if portW <= 0 {
			continue
		}
		connW, _ := evalExprWidth(conn.Expr, callerScope.Symbols, a.GlobalSymbols, callerLookup, callerBitsLookup)
		if connW <= 0 || connW == portW {
			continue
		}
		a.Diagnostics = append(a.Diagnostics, SemanticDiagnostic{
			Range:   conn.Range,
			Message: fmt.Sprintf("width mismatch on port %q of %q: port is %d bits, connected expression is %d bits", port.Name, inst.ModuleName, portW, connW),
			IsError: false,
		})
	}
}
