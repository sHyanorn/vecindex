#include "textflag.h"
#include "rows_amd64.h"

// SUM leaves in X0 the sum of the products of the CX values at SI and DI. It
// takes 32 at a time, then 16, then 8, then one. VPMADDUBSW wants one operand without a
// sign, so it gets |a| and b with its sign changed where a is negative. Two
// such products are at most 2*127*127 and fit in int16. VPMADDWD adds two of
// these in int32, and further additions wrap. Y15 holds ones, AX is the next
// value, R12 and R13 are scratch.
#define SUM \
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
	TESTQ $16, CX; \
	JZ   blocks8; \
	VMOVDQU (SI)(AX*1), X2; \
	VPABSB X2, X3; \
	VMOVDQU (DI)(AX*1), X4; \
	VPSIGNB X2, X4, X4; \
	VPMADDUBSW X4, X3, X4; \
	VPMADDWD X15, X4, X4; \
	VPADDD X4, X0, X0; \
	ADDQ $16, AX; \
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
singles: \
	CMPQ AX, CX; \
	JGE  summed; \
	MOVBLSX (SI)(AX*1), R12; \
	MOVBLSX (DI)(AX*1), R13; \
	IMULL R13, R12; \
	VMOVD R12, X1; \
	VPADDD X1, X0, X0; \
	INCQ AX; \
	JMP  singles; \
summed:

#define ONES \
	VPCMPEQW Y15, Y15, Y15; \
	VPSRLW $15, Y15, Y15

// func dotBytesAVX2(a, b []int8) int32
TEXT ·dotBytesAVX2(SB), NOSPLIT, $0-52
	MOVQ a_base+0(FP), SI
	MOVQ a_len+8(FP), CX
	MOVQ b_base+24(FP), DI
	ONES
	SUM
	MOVQ X0, BX
	VZEROUPPER
	MOVL BX, ret+48(FP)
	RET

// func dotBytesRowsAVX2(q, data []int8, ids, out []int32, ahead int)
// Each row is asked for before it is needed (rows_amd64.h). DotBytesRows has
// checked the ids and len(out). R8 data, R9 the next id to ask for, R10 the
// next id to compute, DX the end of the ids, R11 the next out.
TEXT ·dotBytesRowsAVX2(SB), NOSPLIT, $0-104
	MOVQ q_base+0(FP), SI
	MOVQ q_len+8(FP), CX
	MOVQ data_base+24(FP), R8
	MOVQ ids_base+48(FP), R10
	MOVQ ids_len+56(FP), DX
	MOVQ out_base+72(FP), R11
	LEAQ (R10)(DX*4), DX
	CMPQ R10, DX
	JGE  rowsret
	ONES
	MOVQ R10, R9
	FETCHFIRST(CX, AX, R12, DX)

row:
	FETCHNEXT(CX, AX, DX)
	MOVLQSX (R10), DI
	ADDQ $4, R10
	IMULQ CX, DI
	ADDQ R8, DI
	SUM
	VMOVD X0, (R11)
	ADDQ $4, R11
	CMPQ R10, DX
	JLT  row
	VZEROUPPER

rowsret:
	RET
