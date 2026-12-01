package lsp

import (
	"strings"

	"kvx/internal/analyzer"
	"kvx/internal/ast"
	"kvx/internal/lexer"
)

type posKey struct {
	line int
	col  int
}

// computeDocumentHighlights returns all same-file occurrences of the symbol under pos,
// distinguishing writes (declarations and assignment LHS) from reads.
func computeDocumentHighlights(doc *Document, pos Position) []DocumentHighlight {
	if doc == nil || doc.Analysis == nil {
		return []DocumentHighlight{}
	}

	astPos := ast.Position{Line: pos.Line, Column: pos.Character}
	target := doc.Analysis.SymbolAt(astPos)
	if target == nil || target.Name == "" {
		return []DocumentHighlight{}
	}

	writeStarts := collectWriteStarts(doc.Analysis.File)
	targetBare := strings.TrimPrefix(target.Name, "`")

	tokens := lexer.TokenizeWithDirectives(doc.Text)
	seen := make(map[posKey]bool)
	var out []DocumentHighlight

	for _, tok := range tokens {
		if tok.Type == lexer.TokenEOF {
			break
		}
		if tok.Type != lexer.TokenIdent {
			continue
		}
		tokBare := strings.TrimPrefix(tok.Literal, "`")
		if tokBare != targetBare {
			continue
		}

		sym := doc.Analysis.SymbolAt(tok.Range.Start)
		if !sameHighlightSymbol(sym, target) {
			continue
		}

		pk := posKey{line: tok.Range.Start.Line, col: tok.Range.Start.Column}
		if seen[pk] {
			continue
		}
		seen[pk] = true

		kind := DocumentHighlightKindRead
		if writeStarts[pk] || isSameRange(tok.Range, target.SelectionRange) {
			kind = DocumentHighlightKindWrite
		}
		out = append(out, DocumentHighlight{
			Range: toLSPRange(tok.Range),
			Kind:  kind,
		})
	}

	if out == nil {
		return []DocumentHighlight{}
	}
	return out
}

func sameHighlightSymbol(a, b *analyzer.Symbol) bool {
	if a == nil || b == nil {
		return false
	}
	if a == b {
		return true
	}
	return a.Name == b.Name &&
		a.Kind == b.Kind &&
		a.ModuleName == b.ModuleName &&
		a.PackageName == b.PackageName &&
		a.InterfaceName == b.InterfaceName &&
		a.ClassName == b.ClassName &&
		isSameRange(a.SelectionRange, b.SelectionRange)
}

func isSameRange(a, b ast.Range) bool {
	return a.File == b.File &&
		a.Start.Line == b.Start.Line &&
		a.Start.Column == b.Start.Column &&
		a.End.Line == b.End.Line &&
		a.End.Column == b.End.Column
}

func collectWriteStarts(file *ast.SourceFile) map[posKey]bool {
	writes := make(map[posKey]bool)
	if file == nil {
		return writes
	}
	var walkItems func(items []ast.ModuleItem)
	walkItems = func(items []ast.ModuleItem) {
		for _, item := range items {
			switch d := item.(type) {
			case *ast.AssignStmt:
				for _, w := range d.Writes {
					if w.Range.File == "" {
						writes[posKey{line: w.Range.Start.Line, col: w.Range.Start.Column}] = true
					}
				}
			case *ast.ProceduralBlock:
				for _, w := range d.Writes {
					if w.Range.File == "" {
						writes[posKey{line: w.Range.Start.Line, col: w.Range.Start.Column}] = true
					}
				}
			case *ast.GenerateBlock:
				walkItems(d.Items)
			case *ast.ModuleDecl:
				walkItems(d.Items)
			case *ast.ClassDecl:
				walkItems(d.Items)
			}
		}
	}
	for _, m := range file.Modules {
		walkItems(m.Items)
	}
	for _, iface := range file.Interfaces {
		walkItems(iface.Items)
	}
	for _, pkg := range file.Packages {
		walkItems(pkg.Items)
	}
	for _, cls := range file.Classes {
		walkItems(cls.Items)
	}
	return writes
}
