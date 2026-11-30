package analyzer

import (
	"strings"
	"testing"

	"kvx/internal/parser"
)

func TestEvalConstExpr(t *testing.T) {
	env := map[string]int64{
		"DEPTH": 16,
		"W":     8,
		"SEL":   1,
	}
	lookup := func(name string) (int64, bool) {
		v, ok := env[name]
		return v, ok
	}
	bitsLookup := func(name string) (int, bool) {
		if name == "bus" {
			return 32, true
		}
		return 0, false
	}

	cases := []struct {
		expr string
		want int64
	}{
		{"8", 8},
		{"8'hFF", 255},
		{"4'b1010", 10},
		{"W - 1", 7},
		{"2 ** 4", 16},
		{"1 << 3", 8},
		{"$clog2(1)", 0},
		{"$clog2(8)", 3},
		{"$clog2(9)", 4},
		{"$clog2(DEPTH)", 4},
		{"$bits(bus) / 8", 4},
		{"SEL ? (W * 2) : W", 16},
		{"(W > 4) && (DEPTH == 16)", 1},
	}

	for _, tc := range cases {
		got, ok := EvalConstExpr(tc.expr, lookup, bitsLookup)
		if !ok || got != tc.want {
			t.Errorf("EvalConstExpr(%q) = (%d, %v), want (%d, true)", tc.expr, got, ok, tc.want)
		}
	}
}

func TestBitWidthChecking(t *testing.T) {
	src := `
module sub #(parameter int W = 8) (
    input  logic [W-1:0] a,
    output logic [W-1:0] y
);
    assign y = a;
endmodule

module top (
    input  logic        clk,
    input  logic [7:0]  d8,
    input  logic [15:0] d16,
    output logic [3:0]  out4,
    output logic [8:0]  sum9,
    output logic [15:0] out16
);
    localparam int N = $clog2(16); // 4
    logic [N-1:0] r4;
    logic [7:0]   w8;

    // Valid: 4 bits == 4 bits, carry-out 9 == 8+8, concat 8 == {4, 4}, unsized 0
    assign out4 = r4;
    assign sum9 = d8 + w8;
    assign w8   = {4'hA, r4};

    // Valid: #(.W(16)) matches 16-bit d16 / out16
    sub #(.W(16)) u_ok (.a(d16), .y(out16));

    // Warning 1: port width mismatch (W=16 vs 8-bit d8)
    logic [15:0] bad_y;
    sub #(.W(16)) u_bad (.a(d8), .y(bad_y));

    always_ff @(posedge clk) begin
        // Valid: unsized literal 0
        if (d8 == 8'h00) begin
            r4 <= 0;
        end else begin
            // Warning 2: truncation (4 bits <= 8 bits)
            r4 <= d8;
        end
    end
endmodule
`
	file, errs := parser.Parse(src)
	if len(errs) != 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	an := Analyze(file)
	if len(an.Diagnostics) != 2 {
		t.Fatalf("expected 2 width mismatch diagnostics, got %d: %+v", len(an.Diagnostics), an.Diagnostics)
	}
	if !strings.Contains(an.Diagnostics[0].Message, "width mismatch") || !strings.Contains(an.Diagnostics[1].Message, "width mismatch") {
		t.Errorf("expected width mismatch diagnostics, got %+v", an.Diagnostics)
	}
	// Verify evaluated ConstValue and BitWidth on symbols.
	topScope := an.Modules["top"]
	if topScope.Symbols["N"].ConstValue == nil || *topScope.Symbols["N"].ConstValue != 4 {
		t.Errorf("N.ConstValue = %v, want 4", topScope.Symbols["N"].ConstValue)
	}
	if topScope.Symbols["r4"].BitWidth != 4 {
		t.Errorf("r4.BitWidth = %d, want 4", topScope.Symbols["r4"].BitWidth)
	}
}
