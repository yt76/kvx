package lsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"testing"
)

func TestComputeDocumentHighlights(t *testing.T) {
	src := "module m1 (input logic clk, input logic d, output logic q);\n" + // 0
		"  logic mid;\n" + // 1
		"  assign mid = d;\n" + // 2
		"  always_ff @(posedge clk) begin\n" + // 3
		"    q <= mid;\n" + // 4
		"  end\n" + // 5
		"endmodule\n" + // 6
		"module m2 (input logic clk, output logic mid);\n" + // 7
		"  assign mid = clk;\n" + // 8
		"endmodule\n" // 9

	store := NewDocumentStore()
	doc := store.Open(TextDocumentItem{
		URI:        "file:///hl.sv",
		LanguageID: "systemverilog",
		Version:    1,
		Text:       src,
	})

	// Cursor on `mid` in `q <= mid;` (line 4, col 10) -> should highlight ONLY m1's `mid` (lines 1, 2, 4), NOT m2's `mid` (lines 7, 8)!
	hls := computeDocumentHighlights(doc, Position{Line: 4, Character: 10})
	if len(hls) != 3 {
		t.Fatalf("expected 3 highlights for m1.mid, got %d: %+v", len(hls), hls)
	}
	// Line 1: declaration -> Write
	// Line 2: assign mid = d -> Write
	// Line 4: q <= mid -> Read
	want := []struct {
		line int
		kind DocumentHighlightKind
	}{
		{1, DocumentHighlightKindWrite},
		{2, DocumentHighlightKindWrite},
		{4, DocumentHighlightKindRead},
	}
	for i, w := range want {
		if hls[i].Range.Start.Line != w.line || hls[i].Kind != w.kind {
			t.Errorf("highlight[%d] = (line %d, kind %d), want (line %d, kind %d)",
				i, hls[i].Range.Start.Line, hls[i].Kind, w.line, w.kind)
		}
	}
}

func TestLSPDocumentHighlightRequest(t *testing.T) {
	var in bytes.Buffer
	writeMsg := func(v any) {
		if err := WriteMessage(&in, v); err != nil {
			t.Fatalf("WriteMessage: %v", err)
		}
	}

	src := "module top (input logic a, output logic y);\n  assign y = a;\nendmodule\n"

	writeMsg(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}})
	writeMsg(map[string]any{"jsonrpc": "2.0", "method": "initialized", "params": map[string]any{}})
	writeMsg(map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didOpen",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri":        "file:///hl_req.sv",
				"languageId": "systemverilog",
				"version":    1,
				"text":       src,
			},
		},
	})
	writeMsg(map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "textDocument/documentHighlight",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": "file:///hl_req.sv"},
			"position":     map[string]any{"line": 1, "character": 9}, // `y` in `assign y = a;`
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
	var hls []DocumentHighlight
	foundHL := false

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
			foundHL = true
			_ = json.Unmarshal(env.Result, &hls)
		}
	}

	if !initResp.Capabilities.DocumentHighlightProvider {
		t.Errorf("expected DocumentHighlightProvider=true")
	}
	if !foundHL || len(hls) != 2 {
		t.Fatalf("expected 2 highlights for y, got %+v", hls)
	}
}
