package lsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"testing"
)

func TestComputeInlayHints(t *testing.T) {
	src := "module sub #(parameter int WIDTH = 8, parameter int DEPTH = 16) (\n" + // 0
		"  input logic clk,\n" + // 1
		"  input logic [WIDTH-1:0] din,\n" + // 2
		"  output logic [WIDTH-1:0] dout\n" + // 3
		");\n" + // 4
		"  assign dout = din;\n" + // 5
		"endmodule\n" + // 6
		"module top (input logic clk, input logic [15:0] a, output logic [15:0] y);\n" + // 7
		"  localparam int DEPTH = 16;\n" + // 8
		"  localparam int ADDR_W = $clog2(DEPTH);\n" + // 9
		"  logic [ADDR_W-1:0] addr;\n" + // 10
		"  logic [7:0] plain;\n" + // 11
		"  sub #(16, 32) u_sub (clk, a, y);\n" + // 12
		"endmodule\n" // 13

	store := NewDocumentStore()
	doc := store.Open(TextDocumentItem{
		URI:        "file:///hints.sv",
		LanguageID: "systemverilog",
		Version:    1,
		Text:       src,
	})

	fullRange := Range{
		Start: Position{Line: 0, Character: 0},
		End:   Position{Line: 13, Character: 100},
	}
	hints := computeInlayHints(doc, store, fullRange)

	has := func(line int, label string, kind InlayHintKind) bool {
		for _, h := range hints {
			if h.Position.Line == line && h.Label == label && h.Kind == kind {
				return true
			}
		}
		return false
	}

	// Parameterized port widths in sub (line 2 & 3 -> [8b])
	if !has(2, "[8b]", InlayHintKindType) {
		t.Errorf("missing [8b] hint on sub.din (line 2); got %+v", hints)
	}
	// Evaluated constant on ADDR_W = $clog2(DEPTH) (line 9 -> = 4)
	if !has(9, "= 4", InlayHintKindType) {
		t.Errorf("missing '= 4' hint on ADDR_W (line 9); got %+v", hints)
	}
	// Parameterized width on addr (line 10 -> [4b]), and NO hint on plain [7:0] (line 11)
	if !has(10, "[4b]", InlayHintKindType) {
		t.Errorf("missing '[4b]' hint on addr (line 10); got %+v", hints)
	}
	for _, h := range hints {
		if h.Position.Line == 11 {
			t.Errorf("unexpected hint on plain literal width line 11: %+v", h)
		}
	}
	// Positional parameter overrides & positional port connections on line 12
	for _, want := range []string{"WIDTH:", "DEPTH:", "clk:", "din:", "dout:"} {
		if !has(12, want, InlayHintKindParameter) {
			t.Errorf("missing positional hint %q on line 12; got %+v", want, hints)
		}
	}

	// Viewport range filtering: requesting only line 9 should return only line 9's hint.
	narrow := computeInlayHints(doc, store, Range{
		Start: Position{Line: 9, Character: 0},
		End:   Position{Line: 9, Character: 100},
	})
	if len(narrow) != 1 || narrow[0].Label != "= 4" {
		t.Errorf("narrow range hints = %+v, want single '= 4' hint", narrow)
	}
}

func TestLSPInlayHintRequest(t *testing.T) {
	var in bytes.Buffer
	writeMsg := func(v any) {
		if err := WriteMessage(&in, v); err != nil {
			t.Fatalf("WriteMessage: %v", err)
		}
	}

	src := "module leaf (input logic a, output logic y); assign y = a; endmodule\n" +
		"module top (input logic x, output logic z);\n" +
		"  leaf u0 (x, z);\n" +
		"endmodule\n"

	writeMsg(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}})
	writeMsg(map[string]any{"jsonrpc": "2.0", "method": "initialized", "params": map[string]any{}})
	writeMsg(map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didOpen",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri":        "file:///ih.sv",
				"languageId": "systemverilog",
				"version":    1,
				"text":       src,
			},
		},
	})
	writeMsg(map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "textDocument/inlayHint",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": "file:///ih.sv"},
			"range": map[string]any{
				"start": map[string]any{"line": 0, "character": 0},
				"end":   map[string]any{"line": 4, "character": 0},
			},
		},
	})
	writeMsg(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "shutdown", "params": nil})
	writeMsg(map[string]any{"jsonrpc": "2.0", "method": "exit", "params": nil})

	var out bytes.Buffer
	srv := NewServer(&in, &out, log.New(io.Discard, "", 0))
	if err := srv.Run(); err != nil {
		t.Fatalf("srv.Run: %v", err)
	}

	var initResp InitializeResult
	var hints []InlayHint
	foundIH := false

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
			foundIH = true
			_ = json.Unmarshal(env.Result, &hints)
		}
	}

	if !initResp.Capabilities.InlayHintProvider {
		t.Errorf("expected InlayHintProvider=true")
	}
	if !foundIH || len(hints) != 2 || hints[0].Label != "a:" || hints[1].Label != "y:" {
		t.Fatalf("inlayHint = %+v, want [a:, y:]", hints)
	}
}
