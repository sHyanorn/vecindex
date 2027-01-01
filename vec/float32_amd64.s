#include "textflag.h"
#include "rows_amd64.h"

// The float32 kernels in AVX. The macros below are the parts that the inner
// product and L2 share. Their registers:
//
//	SI q or a    DI the row or b    CX the number of values    AX the next one
//	Y0 to Y3 the 32 partial sums: Y0 elements 32i+0..7 and the last blocks of
//	8, Y1 32i+8..15, Y2 32i+16..23, Y3 32i+24..31
//
// TERM(x, y) sets y to the products of x and y, or to the squares of their
// differences, and ONE does so for the lowest value alone. Products,
// differences and sums are rounded one by one, as in dot32Go: no FMA.

#define PRODUCT(x, y) \
	VMULPS x, y, y

#define PRODUCTONE(x, y) \
	VMULSS x, y, y

#define SQUARE(x, y) \
	VSUBPS x, y, y; \
	VMULPS y, y, y

#define SQUAREONE(x, y) \
	VSUBSS x, y, y; \
	VMULSS y, y, y

#define ZERO \
	VXORPS Y0, Y0, Y0; \
	VXORPS Y1, Y1, Y1; \
	VXORPS Y2, Y2, Y2; \
	VXORPS Y3, Y3, Y3; \
	XORQ AX, AX

// SUM leaves in X0 the sum of the terms.
#define SUM(TERM, ONE) \
blocks32: \
	LEAQ 32(AX), DX; \
	CMPQ DX, CX; \
	JGT  blocks8; \
	VMOVUPS (SI)(AX*4), Y4; \
	TERM((DI)(AX*4), Y4); \
	VADDPS Y4, Y0, Y0; \
	VMOVUPS 32(SI)(AX*4), Y5; \
	TERM(32(DI)(AX*4), Y5); \
	VADDPS Y5, Y1, Y1; \
	VMOVUPS 64(SI)(AX*4), Y6; \
	TERM(64(DI)(AX*4), Y6); \
	VADDPS Y6, Y2, Y2; \
	VMOVUPS 96(SI)(AX*4), Y7; \
	TERM(96(DI)(AX*4), Y7); \
	VADDPS Y7, Y3, Y3; \
	MOVQ DX, AX; \
	JMP  blocks32; \
blocks8: \
	LEAQ 8(AX), DX; \
	CMPQ DX, CX; \
	JGT  lanes; \
	VMOVUPS (SI)(AX*4), Y4; \
	TERM((DI)(AX*4), Y4); \
	VADDPS Y4, Y0, Y0; \
	MOVQ DX, AX; \
	JMP  blocks8; \
lanes: \
	VADDPS Y1, Y0, Y0; \ // acc0 + acc1
	VADDPS Y3, Y2, Y2; \ // acc2 + acc3
	VADDPS Y2, Y0, Y0; \ // v
	VEXTRACTF128 $1, Y0, X1; \ // v4..v7
	VADDPS X1, X0, X0; \ // t_l = v_l + v_l+4
	VMOVHLPS X0, X1, X1; \ // t2, t3
	VADDPS X1, X0, X0; \ // t0 + t2, t1 + t3
	VMOVSHDUP X0, X1; \ // t1 + t3
	VADDSS X1, X0, X0; \ // (t0 + t2) + (t1 + t3)
singles: \
	CMPQ AX, CX; \
	JGE  done; \
	VMOVSS (SI)(AX*4), X2; \
	ONE((DI)(AX*4), X2); \
	VADDSS X2, X0, X0; \
	INCQ AX; \
	JMP  singles; \
done:

// PAIR is a kernel over two rows.
#define PAIR(TERM, ONE) \
	MOVQ a_base+0(FP), SI; \
	MOVQ a_len+8(FP), CX; \
	MOVQ b_base+24(FP), DI; \
	ZERO; \
	SUM(TERM, ONE); \
	VZEROUPPER; \
	MOVSS X0, ret+48(FP); \
	RET

// ROWS is a kernel over the rows ids of data, each of CX values. It asks for
// each row before it needs it (rows_amd64.h). The Go function has checked the ids
// and len(out). R8 data, R9 the next id to ask for, R10 the next id to compute,
// R13 the end of the ids, R11 the next out, R12 the bytes of a row.
#define ROWS(TERM, ONE) \
	MOVQ q_base+0(FP), SI; \
	MOVQ q_len+8(FP), CX; \
	MOVQ data_base+24(FP), R8; \
	MOVQ ids_base+48(FP), R10; \
	MOVQ ids_len+56(FP), R13; \
	MOVQ out_base+72(FP), R11; \
	LEAQ (R10)(R13*4), R13; \
	CMPQ R10, R13; \
	JGE  ret; \
	MOVQ CX, R12; \
	SHLQ $2, R12; \
	MOVQ R10, R9; \
	FETCHFIRST(R12, BX, DX, R13); \
row: \
	FETCHNEXT(R12, BX, R13); \
	MOVLQSX (R10), DI; \
	ADDQ $4, R10; \
	IMULQ R12, DI; \
	ADDQ R8, DI; \
	ZERO; \
	PCALIGN $32; \
	SUM(TERM, ONE); \
	VMOVSS X0, (R11); \
	ADDQ $4, R11; \
	CMPQ R10, R13; \
	JLT  row; \
	VZEROUPPER; \
ret: \
	RET

// func dot32AVX2(a, b []float32) float32
TEXT ·dot32AVX2(SB), NOSPLIT, $0-52
	PAIR(PRODUCT, PRODUCTONE)

// func l2Sq32AVX2(a, b []float32) float32
TEXT ·l2Sq32AVX2(SB), NOSPLIT, $0-52
	PAIR(SQUARE, SQUAREONE)

// func dot32RowsAVX2(q, data []float32, ids []int32, out []float32, ahead int)
TEXT ·dot32RowsAVX2(SB), NOSPLIT, $0-104
	ROWS(PRODUCT, PRODUCTONE)

// func l2Sq32RowsAVX2(q, data []float32, ids []int32, out []float32, ahead int)
TEXT ·l2Sq32RowsAVX2(SB), NOSPLIT, $0-104
	ROWS(SQUARE, SQUAREONE)
