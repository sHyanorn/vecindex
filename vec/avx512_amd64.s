#include "textflag.h"

// The kernels in AVX-512 (F, BW and VL; D045). Each adds in the order of its
// AVX2 form, so its result is the same to the bit. The macros below are the
// parts that the inner product and L2 share. Their registers:
//
//	SI q or a    DI the row or b    AX the next value
//	R12 the end of the full blocks of 32, R13 that of the blocks of 8
//	BX the number of values after those, 0 to 7, K1 a bit for each
//
// TERM(x, y) sets y to the products of x and y, or to the squares of their
// differences, each step rounded: no FMA (D004).

#define PRODUCT(x, y) \
	VMULPS x, y, y

#define SQUARE(x, y) \
	VSUBPS x, y, y; \
	VMULPS y, y, y

// BOUNDS sets R12, R13, BX and K1 for rows of CX values, and changes CX.
#define BOUNDS \
	MOVQ CX, R12; \
	ANDQ $~31, R12; \
	MOVQ CX, R13; \
	ANDQ $~7, R13; \
	ANDQ $7, CX; \
	MOVQ CX, BX; \
	MOVL $-1, AX; \
	SHLL CX, AX; \
	NOTL AX; \
	KMOVW AX, K1

// SUM leaves in X0 the sum of the terms. Z0 holds partial sums 0 to 15 and
// Z1 16 to 31. The last 1 to 7 values are loaded under K1, which reads no
// byte after them, and their terms are added one after the other.
#define SUM(TERM) \
	VXORPS X0, X0, X0; \
	VXORPS X1, X1, X1; \
	XORQ AX, AX; \
	CMPQ AX, R12; \
	JGE  halves; \
blocks32: \
	VMOVUPS (SI)(AX*4), Z4; \
	TERM((DI)(AX*4), Z4); \
	VADDPS Z4, Z0, Z0; \
	VMOVUPS 64(SI)(AX*4), Z5; \
	TERM(64(DI)(AX*4), Z5); \
	VADDPS Z5, Z1, Z1; \
	ADDQ $32, AX; \
	CMPQ AX, R12; \
	JLT  blocks32; \
halves: \
	VEXTRACTF64X4 $1, Z0, Y2; \ // sums 8 to 15
	VEXTRACTF64X4 $1, Z1, Y3; \ // sums 24 to 31
	CMPQ AX, R13; \
	JGE  lanes; \
blocks8: \
	VMOVUPS (SI)(AX*4), Y4; \
	TERM((DI)(AX*4), Y4); \
	VADDPS Y4, Y0, Y0; \
	ADDQ $8, AX; \
	CMPQ AX, R13; \
	JLT  blocks8; \
lanes: \
	VADDPS Y2, Y0, Y0; \
	VADDPS Y3, Y1, Y1; \
	VADDPS Y1, Y0, Y0; \ // v
	VEXTRACTF128 $1, Y0, X1; \
	VADDPS X1, X0, X0; \ // t_l = v_l + v_l+4
	VMOVHLPS X0, X1, X1; \
	VADDPS X1, X0, X0; \ // t0 + t2, t1 + t3
	VMOVSHDUP X0, X1; \
	VADDSS X1, X0, X0; \
	TESTQ BX, BX; \
	JZ   done; \
	VMOVUPS.Z (SI)(AX*4), K1, Y4; \
	VMOVUPS.Z (DI)(AX*4), K1, Y5; \
	TERM(Y5, Y4); \
	MOVQ BX, AX; \
ones: \
	VADDSS X4, X0, X0; \
	VALIGND $1, Y4, Y4, Y4; \ // the next term into lane 0
	DECQ AX; \
	JNZ  ones; \
done:

// PREFETCH fetches the row of the id at R9, every cache line of it: the
// start of each 64 bytes and the row's last byte. CX holds the bytes of a
// row, R8 the first row. It changes R9, to the next id, AX and DI.
#define PREFETCH(lines) \
	MOVLQSX (R9), DI; \
	ADDQ $4, R9; \
	IMULQ CX, DI; \
	ADDQ R8, DI; \
	XORQ AX, AX; \
lines: \
	PREFETCHT0 (DI)(AX*1); \
	ADDQ $64, AX; \
	CMPQ AX, CX; \
	JLT  lines; \
	PREFETCHT0 -1(DI)(CX*1)

// ROWS sets the values from R11 on to the sums over the row of each id from
// R10 to DX, at least one, and fetches each row while the one before it is
// computed (D016). R9 is the next id to fetch.
#define ROWS(TERM) \
	MOVQ CX, DI; \
	BOUNDS; \
	MOVQ DI, CX; \
	SHLQ $2, CX; \
	MOVQ R10, R9; \
	PREFETCH(first); \
row: \
	CMPQ R9, DX; \
	JGE  sum; \
	PREFETCH(next); \
sum: \
	MOVLQSX (R10), DI; \
	ADDQ $4, R10; \
	IMULQ CX, DI; \
	ADDQ R8, DI; \
	SUM(TERM); \
	VMOVSS X0, (R11); \
	ADDQ $4, R11; \
	CMPQ R10, DX; \
	JLT  row

// func dot32AVX512(a, b []float32) float32
TEXT ·dot32AVX512(SB), NOSPLIT, $0-52
	MOVQ a_base+0(FP), SI
	MOVQ a_len+8(FP), CX
	MOVQ b_base+24(FP), DI
	BOUNDS
	SUM(PRODUCT)
	VZEROUPPER
	MOVSS X0, ret+48(FP)
	RET

// func l2Sq32AVX512(a, b []float32) float32
TEXT ·l2Sq32AVX512(SB), NOSPLIT, $0-52
	MOVQ a_base+0(FP), SI
	MOVQ a_len+8(FP), CX
	MOVQ b_base+24(FP), DI
	BOUNDS
	SUM(SQUARE)
	VZEROUPPER
	MOVSS X0, ret+48(FP)
	RET

// func dot32RowsAVX512(q, data []float32, ids []int32, out []float32)
TEXT ·dot32RowsAVX512(SB), NOSPLIT, $0-96
	MOVQ q_base+0(FP), SI
	MOVQ q_len+8(FP), CX
	MOVQ data_base+24(FP), R8
	MOVQ ids_base+48(FP), R10
	MOVQ ids_len+56(FP), DX
	MOVQ out_base+72(FP), R11
	LEAQ (R10)(DX*4), DX
	CMPQ R10, DX
	JGE  ret
	ROWS(PRODUCT)
	VZEROUPPER

ret:
	RET

// func l2Sq32RowsAVX512(q, data []float32, ids []int32, out []float32)
TEXT ·l2Sq32RowsAVX512(SB), NOSPLIT, $0-96
	MOVQ q_base+0(FP), SI
	MOVQ q_len+8(FP), CX
	MOVQ data_base+24(FP), R8
	MOVQ ids_base+48(FP), R10
	MOVQ ids_len+56(FP), DX
	MOVQ out_base+72(FP), R11
	LEAQ (R10)(DX*4), DX
	CMPQ R10, DX
	JGE  ret
	ROWS(SQUARE)
	VZEROUPPER

ret:
	RET

// func dotInt8AVX512(c []int8, v []int16) int32
// dotInt8AVX2 with 32 codes at a time and two sums, Z0 and Z1. The last 1 to
// 31 codes and query values are loaded under K1, with zeros after them.
TEXT ·dotInt8AVX512(SB), NOSPLIT, $0-52
	MOVQ c_base+0(FP), SI
	MOVQ c_len+8(FP), CX
	MOVQ v_base+24(FP), DI
	VPXOR X0, X0, X0
	VPXOR X1, X1, X1
	XORQ AX, AX
	MOVQ CX, R12
	ANDQ $~63, R12
	JZ   block32

blocks64:
	VPMOVSXBW (SI)(AX*1), Z2
	VPMADDWD (DI)(AX*2), Z2, Z2
	VPADDD Z2, Z0, Z0
	VPMOVSXBW 32(SI)(AX*1), Z3
	VPMADDWD 64(DI)(AX*2), Z3, Z3
	VPADDD Z3, Z1, Z1
	ADDQ $64, AX
	CMPQ AX, R12
	JLT  blocks64

block32:
	TESTQ $32, CX
	JZ   rest
	VPMOVSXBW (SI)(AX*1), Z2
	VPMADDWD (DI)(AX*2), Z2, Z2
	VPADDD Z2, Z0, Z0
	ADDQ $32, AX

rest:
	ANDQ $31, CX
	JZ   lanes
	MOVL $-1, BX
	SHLL CX, BX
	NOTL BX
	KMOVD BX, K1
	VPMOVSXBW.Z (SI)(AX*1), K1, Z2
	VMOVDQU16.Z (DI)(AX*2), K1, Z3
	VPMADDWD Z3, Z2, Z2
	VPADDD Z2, Z1, Z1

lanes:
	VPADDD Z1, Z0, Z0
	VEXTRACTI64X4 $1, Z0, Y1
	VPADDD Y1, Y0, Y0
	VEXTRACTI128 $1, Y0, X1
	VPADDD X1, X0, X0
	VPSHUFD $0x4e, X0, X1
	VPADDD X1, X0, X0
	VPSHUFD $0xb1, X0, X1
	VPADDD X1, X0, X0
	VMOVD X0, BX
	VZEROUPPER
	MOVL BX, ret+48(FP)
	RET
