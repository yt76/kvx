// Constant expression evaluation and bit-width check regression test (3 expected width mismatch warnings)

module param_sub #(
    parameter int WIDTH = 8
) (
    input  logic [WIDTH-1:0] din,
    output logic [WIDTH-1:0] dout
);
    assign dout = din;
endmodule

module const_width_tb #(
    parameter int DEPTH = 16
) (
    input  logic                    clk,
    input  logic [$clog2(DEPTH)-1:0] addr_in,
    input  logic [7:0]              data8,
    input  logic [15:0]             data16,
    output logic [3:0]              addr_out,
    output logic [7:0]              res8,
    output logic [8:0]              sum9,
    output logic [15:0]             sub_out
);
    localparam int ADDR_W = $clog2(DEPTH); // 4
    logic [ADDR_W-1:0] addr_reg;
    logic [3:0]        narrow4;

    // Valid: 4 bits == 4 bits ($clog2(16) == 4)
    assign addr_out = addr_reg;

    // Valid: intentional carry-out extension (9 bits = 8 bits + 8 bits)
    assign sum9 = data8 + res8;

    // Valid: concatenation {4'b0, addr_in} is 8 bits
    assign res8 = {4'b0, addr_in};

    // Valid: parameterized instantiation with #(.WIDTH(16)) matches 16-bit data16 / sub_out
    param_sub #(.WIDTH(16)) u_sub_ok (
        .din(data16),
        .dout(sub_out)
    );

    // Warning 1: port width mismatch (sub expects 16 bits, connected data8 is 8 bits)
    logic [15:0] sub_out_bad;
    param_sub #(.WIDTH(16)) u_sub_bad (
        .din(data8),
        .dout(sub_out_bad)
    );

    always_ff @(posedge clk) begin
        // Valid: 4 bits <= 4 bits
        addr_reg <= addr_in;
        // Warning 2: truncation (4 bits <= 8 bits)
        narrow4  <= data8;
    end

    // Warning 3: width mismatch (8 bits = 4 bits)
    logic [7:0] wide8;
    assign wide8 = narrow4;
endmodule
