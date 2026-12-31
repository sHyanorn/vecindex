#include "textflag.h"
#include "../../vec/rows_amd64.h"

// Both kernels multiply |a| as unsigned bytes with b, its sign changed where a
// is negative, since the instructions take one unsigned and one signed
// operand. The registers of SUM: SI a, DI b, AX the next value, CX their
// number, R12 and R13 scratch. X0 holds the sum at the end.

// 32 values at a time: VPMADDUBSW adds two products of at most 127*127 in
// int16, which they fit, and VPMADDWD two of these in int32. Then 8 at a
// time, and one at a time. Y15 holds ones.
#define SUMAVX2 \
	VPXOR Y0, Y0, Y0; \
	VPXOR Y1, Y1, Y1; \
	XORQ AX, AX; \
	MOVQ CX, R12; \
	ANDQ $~63, R12; \
	JZ   blocks32; \
	PCALIGN $32; \
blocks64: \
	VMOVDQU (SI)(AX*1), Y2; \
	VPABSB Y2, Y3; \
	VMOVDQU (DI)(AX*1), Y4; \
	VPSIGNB Y2, Y4, Y4; \
	VPMADDUBSW Y4, Y3, Y4; \
	VPMADDWD Y15, Y4, Y4; \
	VPADDD Y4, Y0, Y0; \
	VMOVDQU 32(SI)(AX*1), Y5; \
	VPABSB Y5, Y6; \
	VMOVDQU 32(DI)(AX*1), Y7; \
	VPSIGNB Y5, Y7, Y7; \
	VPMADDUBSW Y7, Y6, Y7; \
	VPMADDWD Y15, Y7, Y7; \
	VPADDD Y7, Y1, Y1; \
	ADDQ $64, AX; \
	CMPQ AX, R12; \
	JLT  blocks64; \
blocks32: \
	TESTQ $32, CX; \
	JZ   lanes; \
	VMOVDQU (SI)(AX*1), Y2; \
	VPABSB Y2, Y3; \
	VMOVDQU (DI)(AX*1), Y4; \
	VPSIGNB Y2, Y4, Y4; \
	VPMADDUBSW Y4, Y3, Y4; \
	VPMADDWD Y15, Y4, Y4; \
	VPADDD Y4, Y0, Y0; \
	ADDQ $32, AX; \
lanes: \
	VPADDD Y1, Y0, Y0; \
	VEXTRACTI128 $1, Y0, X1; \
	VPADDD X1, X0, X0; \
blocks8: \
	LEAQ 8(AX), R12; \
	CMPQ R12, CX; \
	JGT  sums; \
	VPMOVSXBW (SI)(AX*1), X2; \
	VPMOVSXBW (DI)(AX*1), X3; \
	VPMADDWD X2, X3, X3; \
	VPADDD X3, X0, X0; \
	MOVQ R12, AX; \
	JMP  blocks8; \
sums: \
	VPSHUFD $0x4e, X0, X1; \
	VPADDD X1, X0, X0; \
	VPSHUFD $0xb1, X0, X1; \
	VPADDD X1, X0, X0; \
ones: \
	CMPQ AX, CX; \
	JGE  done; \
	MOVBLSX (SI)(AX*1), R12; \
	MOVBLSX (DI)(AX*1), R13; \
	IMULL R13, R12; \
	VMOVD R12, X1; \
	VPADDD X1, X0, X0; \
	INCQ AX; \
	JMP  ones; \
done:

// 64 values at a time: VPDPBUSD adds four products in int32. The last 1 to 63
// are loaded under K1. Z31 holds zeros.
#define TERMVNNI(sum) \
	VPABSB Z2, Z3; \
	VPMOVB2M Z2, K2; \
	VPSUBB Z4, Z31, K2, Z4; \
	VPDPBUSD Z4, Z3, sum

#define SUMVNNI \
	VPXORD Z0, Z0, Z0; \
	VPXORD Z1, Z1, Z1; \
	XORQ AX, AX; \
	MOVQ CX, R12; \
	ANDQ $~127, R12; \
	JZ   blocks64; \
	PCALIGN $32; \
blocks128: \
	VMOVDQU8 (SI)(AX*1), Z2; \
	VMOVDQU8 (DI)(AX*1), Z4; \
	TERMVNNI(Z0); \
	VMOVDQU8 64(SI)(AX*1), Z2; \
	VMOVDQU8 64(DI)(AX*1), Z4; \
	TERMVNNI(Z1); \
	SUBQ $-128, AX; \
	CMPQ AX, R12; \
	JLT  blocks128; \
blocks64: \
	TESTQ $64, CX; \
	JZ   rest; \
	VMOVDQU8 (SI)(AX*1), Z2; \
	VMOVDQU8 (DI)(AX*1), Z4; \
	TERMVNNI(Z0); \
	ADDQ $64, AX; \
rest: \
	CMPQ AX, CX; \
	JGE  lanes; \
	VMOVDQU8.Z (SI)(AX*1), K1, Z2; \
	VMOVDQU8.Z (DI)(AX*1), K1, Z4; \
	TERMVNNI(Z0); \
lanes: \
	VPADDD Z1, Z0, Z0; \
	VEXTRACTI64X4 $1, Z0, Y1; \
	VPADDD Y1, Y0, Y0; \
	VEXTRACTI128 $1, Y0, X1; \
	VPADDD X1, X0, X0; \
	VPSHUFD $0x4e, X0, X1; \
	VPADDD X1, X0, X0; \
	VPSHUFD $0xb1, X0, X1; \
	VPADDD X1, X0, X0

// MASK sets K1 to the CX%64 lowest bits.
#define MASK \
	MOVQ CX, R12; \
	MOVQ $-1, AX; \
	ANDQ $63, CX; \
	SHLQ CX, AX; \
	NOTQ AX; \
	KMOVQ AX, K1; \
	MOVQ R12, CX

// func dotAVX2(a, b []int8) int32
TEXT ·dotAVX2(SB), NOSPLIT, $0-52
	MOVQ a_base+0(FP), SI
	MOVQ a_len+8(FP), CX
	MOVQ b_base+24(FP), DI
	VPCMPEQW Y15, Y15, Y15
	VPSRLW $15, Y15, Y15
	SUMAVX2
	MOVQ X0, BX
	VZEROUPPER
	MOVL BX, ret+48(FP)
	RET

// func dotVNNI(a, b []int8) int32
TEXT ·dotVNNI(SB), NOSPLIT, $0-52
	MOVQ a_base+0(FP), SI
	MOVQ a_len+8(FP), CX
	MOVQ b_base+24(FP), DI
	VPXORD Z31, Z31, Z31
	MASK
	SUMVNNI
	MOVQ X0, BX
	VZEROUPPER
	MOVL BX, ret+48(FP)
	RET

// ROWS sets the values from R11 on to the sums over the row of each id from
// R10 to DX, at least one, of rows of CX bytes.
#define ROWS(SUM) \
	MOVQ R10, R9; \
	FETCHFIRST(CX, AX, R12, DX); \
row: \
	FETCHNEXT(CX, AX, DX); \
	MOVLQSX (R10), DI; \
	ADDQ $4, R10; \
	IMULQ CX, DI; \
	ADDQ R8, DI; \
	SUM; \
	VMOVD X0, (R11); \
	ADDQ $4, R11; \
	CMPQ R10, DX; \
	JLT  row

// func dotRowsAVX2(q, rows []int8, ids, out []int32, ahead int)
TEXT ·dotRowsAVX2(SB), NOSPLIT, $0-104
	MOVQ q_base+0(FP), SI
	MOVQ q_len+8(FP), CX
	MOVQ rows_base+24(FP), R8
	MOVQ ids_base+48(FP), R10
	MOVQ ids_len+56(FP), DX
	MOVQ out_base+72(FP), R11
	LEAQ (R10)(DX*4), DX
	VPCMPEQW Y15, Y15, Y15
	VPSRLW $15, Y15, Y15
	ROWS(SUMAVX2)
	VZEROUPPER
	RET

// func dotRowsVNNI(q, rows []int8, ids, out []int32, ahead int)
TEXT ·dotRowsVNNI(SB), NOSPLIT, $0-104
	MOVQ q_base+0(FP), SI
	MOVQ q_len+8(FP), CX
	MOVQ rows_base+24(FP), R8
	MOVQ ids_base+48(FP), R10
	MOVQ ids_len+56(FP), DX
	MOVQ out_base+72(FP), R11
	LEAQ (R10)(DX*4), DX
	VPXORD Z31, Z31, Z31
	MASK
	ROWS(SUMVNNI)
	VZEROUPPER
	RET
