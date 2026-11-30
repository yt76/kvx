package lsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"
)

func TestComputeWorkspaceSymbols(t *testing.T) {
	dir := t.TempDir()
	pkgPath := filepath.Join(dir, "defs_pkg.sv")
	modPath := filepath.Join(dir, "alu_core.sv")

	pkgSrc := "package defs_pkg;\n" +
		"  typedef logic [7:0] pkt_byte_t;\n" +
		"  function automatic int compute_crc(input int x); return x; endfunction\n" +
		"endpackage\n"
	modSrc := "class pkt_driver;\n" +
		"  function void drive(); endfunction\n" +
		"endclass\n" +
		"module alu_core (input logic clk, output logic y);\n" +
		"  localparam int ALU_WIDTH = 32;\n" +
		"  assign y = clk;\n" +
		"endmodule\n"

	for p, s := range map[string]string{pkgPath: pkgSrc, modPath: modSrc} {
		if err := os.WriteFile(p, []byte(s), 0644); err != nil {
			t.Fatalf("WriteFile %s: %v", p, err)
		}
	}

	store := NewDocumentStore()
	if _, err := store.SetRootURI(filePathToURI(dir)); err != nil {
		t.Fatalf("SetRootURI: %v", err)
	}

	// 1. Substring search: "crc" -> `compute_crc` in container `defs_pkg`
	crcSyms := computeWorkspaceSymbols(store, "crc")
	if len(crcSyms) != 1 || crcSyms[0].Name != "compute_crc" || crcSyms[0].ContainerName != "defs_pkg" {
		t.Fatalf("query 'crc' = %+v, want [compute_crc in defs_pkg]", crcSyms)
	}

	// 2. Fuzzy subsequence search: "pkbt" -> `pkt_byte_t`
	fuzzySyms := computeWorkspaceSymbols(store, "pkbt")
	if len(fuzzySyms) != 1 || fuzzySyms[0].Name != "pkt_byte_t" {
		t.Fatalf("query 'pkbt' = %+v, want [pkt_byte_t]", fuzzySyms)
	}

	// 3. Empty query returns all top-level and member declarations (modules, packages, classes, typedefs, functions, params)
	allSyms := computeWorkspaceSymbols(store, "")
	names := make(map[string]bool, len(allSyms))
	for _, s := range allSyms {
		names[s.Name] = true
	}
	for _, want := range []string{"defs_pkg", "pkt_byte_t", "compute_crc", "pkt_driver", "drive", "alu_core", "ALU_WIDTH"} {
		if !names[want] {
			t.Errorf("empty query missing %q (got %v)", want, names)
		}
	}
}

func TestLSPWorkspaceSymbolRequest(t *testing.T) {
	dir := t.TempDir()
	modPath := filepath.Join(dir, "fifo.sv")
	if err := os.WriteFile(modPath, []byte("module sync_fifo (input logic clk); endmodule\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	var in bytes.Buffer
	writeMsg := func(v any) {
		if err := WriteMessage(&in, v); err != nil {
			t.Fatalf("WriteMessage: %v", err)
		}
	}

	writeMsg(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]any{"rootUri": filePathToURI(dir)},
	})
	writeMsg(map[string]any{"jsonrpc": "2.0", "method": "initialized", "params": map[string]any{}})
	writeMsg(map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "workspace/symbol",
		"params":  map[string]any{"query": "fifo"},
	})
	writeMsg(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "shutdown", "params": nil})
	writeMsg(map[string]any{"jsonrpc": "2.0", "method": "exit", "params": nil})

	var out bytes.Buffer
	srv := NewServer(&in, &out, log.New(io.Discard, "", 0))
	if err := srv.Run(); err != nil {
		t.Fatalf("srv.Run: %v", err)
	}

	var initResp InitializeResult
	var syms []SymbolInformation
	foundWS := false

	reader := bufio.NewReader(&out)
	for {
		raw, err := ReadMessage(reader)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("ReadMessage: %v", err)
		}
		var env struct {
			ID     json.RawMessage `json:"id"`
			Result json.RawMessage `json:"result"`
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		switch string(env.ID) {
		case "1":
			_ = json.Unmarshal(env.Result, &initResp)
		case "2":
			foundWS = true
			_ = json.Unmarshal(env.Result, &syms)
		}
	}

	if !initResp.Capabilities.WorkspaceSymbolProvider {
		t.Errorf("expected WorkspaceSymbolProvider=true")
	}
	if !foundWS || len(syms) != 1 || syms[0].Name != "sync_fifo" || syms[0].Location.URI != filePathToURI(modPath) {
		t.Fatalf("workspace/symbol = %+v, want [sync_fifo in fifo.sv]", syms)
	}
}
