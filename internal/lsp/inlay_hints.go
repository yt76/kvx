package lsp

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"kvx/internal/analyzer"
	"kvx/internal/ast"
)

// computeInlayHints returns LSP InlayHints within viewRange for:
//   - positional module/interface/checker parameter overrides `#(16, 32)` -> `WIDTH: 16, DEPTH: 32`
//   - positional module/interface/checker port connections `u_sub(clk, a, y)` -> `clk: clk, din: a, dout: y`
//   - evaluated constant expressions on parameters/localparams (e.g. `localparam ADDR_W = $clog2(DEPTH)` -> `= 4`)
//   - evaluated bit-widths on signals/ports with parameterized ranges (e.g. `logic [ADDR_W-1:0] addr` -> `[4b]`)
func computeInlayHints(doc *Document, store *DocumentStore, viewRange Range) []InlayHint {
	if doc == nil || doc.Analysis == nil || doc.Analysis.File == nil {
		return []InlayHint{}
	}

	var hints []InlayHint
	addHint := func(pos ast.Position, label string, kind InlayHintKind, padLeft, padRight bool) {
		lspPos := Position{Line: pos.Line, Character: pos.Column}
		if !posInRange(lspPos, viewRange) {
			return
		}
		hints = append(hints, InlayHint{
			Position:     lspPos,
			Label:        label,
			Kind:         kind,
			PaddingLeft:  padLeft,
			PaddingRight: padRight,
		})
	}

	resolveTarget := func(modName string) ([]*ast.ParamDecl, []*ast.PortDecl) {
		if scope, ok := doc.Analysis.AllModules[modName]; ok && scope != nil && scope.Module != nil {
			return scope.Module.Params, scope.Module.Ports
		}
		if iface, ok := doc.Analysis.AllInterfaces[modName]; ok && iface != nil && iface.Interface != nil {
			return iface.Interface.Params, iface.Interface.Ports
		}
		if store != nil {
			if scope, ok := store.FindModuleScope(modName); ok && scope != nil && scope.Module != nil {
				return scope.Module.Params, scope.Module.Ports
			}
			if iface, ok := store.FindInterfaceScope(modName); ok && iface != nil && iface.Interface != nil {
				return iface.Interface.Params, iface.Interface.Ports
			}
		}
		return nil, nil
	}

	emitInstHints := func(inst *ast.ModuleInst) {
		if inst == nil || inst.Range.File != "" {
			return
		}
		params, ports := resolveTarget(inst.ModuleName)
		if len(params) > 0 {
			for idx, pc := range inst.ParamConns {
				if pc.Name != "" || pc.Expr == "" || pc.Range.File != "" || idx >= len(params) {
					continue
				}
				pName := params[idx].Name
				if pName != "" {
					addHint(pc.Range.Start, pName+":", InlayHintKindParameter, false, true)
				}
			}
		}
		if len(ports) > 0 {
			for idx, pc := range inst.PortConns {
				if pc.Name != "" || pc.Expr == "" || pc.Range.File != "" || idx >= len(ports) {
					continue
				}
				pName := ports[idx].Name
				if pName != "" {
					addHint(pc.Range.Start, pName+":", InlayHintKindParameter, false, true)
				}
			}
		}
	}

	emitParamAndWidthHints := func(items []ast.ModuleItem, syms map[string]*analyzer.Symbol) {
		var walk func(list []ast.ModuleItem)
		walk = func(list []ast.ModuleItem) {
			for _, item := range list {
				switch d := item.(type) {
				case *ast.ModuleInst:
					emitInstHints(d)
				case *ast.BindStmt:
					if d.Inst != nil {
						emitInstHints(d.Inst)
					}
				case *ast.ParamDecl:
					if d.Range.File != "" || d.Name == "" || d.ValueText == "" {
						continue
					}
					if sym := syms[d.Name]; sym != nil && sym.ConstValue != nil && isNonTrivialConstExpr(d.ValueText, *sym.ConstValue) {
						addHint(d.NameRange.End, fmt.Sprintf("= %d", *sym.ConstValue), InlayHintKindType, true, false)
					}
				case *ast.PortDecl:
					if d.Range.File != "" || d.Name == "" || d.Width == nil || !isParameterizedBitRange(d.Width) {
						continue
					}
					if sym := syms[d.Name]; sym != nil && sym.BitWidth > 0 {
						addHint(d.NameRange.End, fmt.Sprintf("[%db]", sym.BitWidth), InlayHintKindType, true, false)
					}
				case *ast.NetDecl:
					if d.Range.File != "" || d.Name == "" || d.Width == nil || !isParameterizedBitRange(d.Width) {
						continue
					}
					if sym := syms[d.Name]; sym != nil && sym.BitWidth > 0 {
						addHint(d.NameRange.End, fmt.Sprintf("[%db]", sym.BitWidth), InlayHintKindType, true, false)
					}
				case *ast.GenerateBlock:
					walk(d.Items)
				}
			}
		}
		walk(items)
	}

	for _, modScope := range doc.Analysis.ModuleOrder {
		if modScope.Module != nil {
			emitParamAndWidthHints(modScope.Module.Items, modScope.Symbols)
		}
	}
	for _, ifaceScope := range doc.Analysis.InterfaceOrder {
		if ifaceScope.Interface != nil {
			emitParamAndWidthHints(ifaceScope.Interface.Items, ifaceScope.Symbols)
		}
	}
	for _, pkgScope := range doc.Analysis.PackageOrder {
		if pkgScope.Package != nil {
			emitParamAndWidthHints(pkgScope.Package.Items, pkgScope.Symbols)
		}
	}
	for _, b := range doc.Analysis.File.Binds {
		if b.Inst != nil {
			emitInstHints(b.Inst)
		}
	}

	sort.Slice(hints, func(i, j int) bool {
		if hints[i].Position.Line != hints[j].Position.Line {
			return hints[i].Position.Line < hints[j].Position.Line
		}
		return hints[i].Position.Character < hints[j].Position.Character
	})

	if hints == nil {
		return []InlayHint{}
	}
	return hints
}

func posInRange(p Position, r Range) bool {
	if p.Line < r.Start.Line || p.Line > r.End.Line {
		return false
	}
	if p.Line == r.Start.Line && p.Character < r.Start.Character {
		return false
	}
	if p.Line == r.End.Line && p.Character > r.End.Character {
		return false
	}
	return true
}

func isNonTrivialConstExpr(valueText string, val int64) bool {
	trimmed := strings.TrimSpace(valueText)
	if trimmed == "" {
		return false
	}
	// Skip plain decimal integer literals like `8` or `-1` where the value is already obvious.
	if parsed, err := strconv.ParseInt(strings.ReplaceAll(trimmed, "_", ""), 10, 64); err == nil && parsed == val {
		return false
	}
	return true
}

func isParameterizedBitRange(r *ast.BitRange) bool {
	if r == nil {
		return false
	}
	// Show bit-width hint only when MSB or LSB is not a plain integer literal (e.g. `ADDR_W-1`, `$clog2(DEPTH)-1`).
	isPlainInt := func(s string) bool {
		s = strings.TrimSpace(strings.ReplaceAll(s, "_", ""))
		if s == "" {
			return true
		}
		_, err := strconv.ParseInt(s, 10, 64)
		return err == nil
	}
	return !isPlainInt(r.MSB) || !isPlainInt(r.LSB)
}
