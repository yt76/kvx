package lsp

import (
	"sort"
	"strings"

	"kvx/internal/analyzer"
)

const maxWorkspaceSymbols = 500

type scoredWorkspaceSymbol struct {
	info  SymbolInformation
	score int
}

// computeWorkspaceSymbols searches all open and indexed workspace documents for symbols
// matching query (case-insensitive exact, prefix, substring, or fuzzy subsequence match).
func computeWorkspaceSymbols(store *DocumentStore, query string) []SymbolInformation {
	if store == nil {
		return []SymbolInformation{}
	}

	store.mu.RLock()
	docs := store.allEffectiveDocsLocked()
	store.mu.RUnlock()

	qLower := strings.ToLower(strings.TrimSpace(query))

	type dedupKey struct {
		uri       string
		line      int
		col       int
		name      string
		container string
	}
	seen := make(map[dedupKey]bool)
	var matches []scoredWorkspaceSymbol

	addSym := func(docURI string, sym *analyzer.Symbol, container string) {
		if sym == nil || sym.Name == "" || sym.SelectionRange.File != "" {
			return
		}
		score, ok := matchWorkspaceQuery(sym.Name, qLower)
		if !ok {
			return
		}
		rng := toLSPRange(sym.SelectionRange)
		key := dedupKey{
			uri:       docURI,
			line:      rng.Start.Line,
			col:       rng.Start.Character,
			name:      sym.Name,
			container: container,
		}
		if seen[key] {
			return
		}
		seen[key] = true
		matches = append(matches, scoredWorkspaceSymbol{
			info: SymbolInformation{
				Name:          sym.Name,
				Kind:          toLSPSymbolKind(sym.Kind),
				Location:      Location{URI: docURI, Range: rng},
				ContainerName: container,
			},
			score: score,
		})
	}

	isWorkspaceMemberKind := func(k analyzer.SymbolKind) bool {
		switch k {
		case analyzer.KindModule, analyzer.KindInterface, analyzer.KindPackage,
			analyzer.KindClass, analyzer.KindType, analyzer.KindFunction,
			analyzer.KindTask, analyzer.KindProperty, analyzer.KindCovergroup,
			analyzer.KindClocking, analyzer.KindModport, analyzer.KindParam:
			return true
		default:
			return false
		}
	}

	for _, doc := range docs {
		if doc.Analysis == nil {
			continue
		}
		an := doc.Analysis

		for _, sym := range an.GlobalOrder {
			addSym(doc.URI, sym, "")
		}
		for _, pkgScope := range an.PackageOrder {
			addSym(doc.URI, pkgScope.Symbol, "")
			for _, sym := range pkgScope.Order {
				if isWorkspaceMemberKind(sym.Kind) {
					addSym(doc.URI, sym, pkgScope.Package.Name)
				}
			}
		}
		for _, ifaceScope := range an.InterfaceOrder {
			addSym(doc.URI, ifaceScope.Symbol, "")
			for _, sym := range ifaceScope.Order {
				if isWorkspaceMemberKind(sym.Kind) {
					addSym(doc.URI, sym, ifaceScope.Interface.Name)
				}
			}
		}
		for _, clsScope := range an.ClassOrder {
			addSym(doc.URI, clsScope.Symbol, "")
			for _, sym := range clsScope.Order {
				if isWorkspaceMemberKind(sym.Kind) {
					addSym(doc.URI, sym, clsScope.Class.Name)
				}
			}
		}
		for _, modScope := range an.ModuleOrder {
			addSym(doc.URI, modScope.Symbol, "")
			for _, sym := range modScope.Order {
				if isWorkspaceMemberKind(sym.Kind) {
					addSym(doc.URI, sym, modScope.Module.Name)
				}
			}
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score < matches[j].score
		}
		if matches[i].info.Name != matches[j].info.Name {
			return matches[i].info.Name < matches[j].info.Name
		}
		if matches[i].info.ContainerName != matches[j].info.ContainerName {
			return matches[i].info.ContainerName < matches[j].info.ContainerName
		}
		return matches[i].info.Location.URI < matches[j].info.Location.URI
	})

	if len(matches) > maxWorkspaceSymbols {
		matches = matches[:maxWorkspaceSymbols]
	}

	out := make([]SymbolInformation, len(matches))
	for i, m := range matches {
		out[i] = m.info
	}
	return out
}

// matchWorkspaceQuery returns (rank, matched), where smaller rank means better match:
// 0 = exact, 1 = prefix, 2 = substring, 3 = fuzzy subsequence.
func matchWorkspaceQuery(name, qLower string) (int, bool) {
	if qLower == "" {
		return 0, true
	}
	nLower := strings.ToLower(name)
	if nLower == qLower {
		return 0, true
	}
	if strings.HasPrefix(nLower, qLower) {
		return 1, true
	}
	if strings.Contains(nLower, qLower) {
		return 2, true
	}
	// Fuzzy subsequence match: every byte of qLower appears in order in nLower.
	qi := 0
	for ni := 0; ni < len(nLower) && qi < len(qLower); ni++ {
		if nLower[ni] == qLower[qi] {
			qi++
		}
	}
	if qi == len(qLower) {
		return 3, true
	}
	return 0, false
}
