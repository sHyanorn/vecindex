#include "go_asm.h"
#include "textflag.h"

// The kernels in NEON (D062). Go 1.26 does not know the vector instructions
// for floats, so they are WORDs, each with its instruction behind it.
// TestWords compares the two.
//
//	R0, R1 the values of the two rows not read yet, R2 their number
//	V0 to V7 the 32 partial sums of D004, eight to a pair of registers
//	V16 to V19 scratch

// L2TERMS makes V16 and V17 the squares of their differences to V18 and V19,
// and L2LAST does so for the one value in F16 and F18. Each step is rounded.
#define L2TERMS \
	WORD $0x4eb2d610 /* VFSUB V18.S4, V16.S4, V16.S4 */; \
	WORD $0x4eb3d631 /* VFSUB V19.S4, V17.S4, V17.S4 */; \
	WORD $0x6e30de10 /* VFMUL V16.S4, V16.S4, V16.S4 */; \
	WORD $0x6e31de31 /* VFMUL V17.S4, V17.S4, V17.S4 */

#define L2LAST \
	FSUBS F18, F16, F16; \
	FMULS F16, F16, F16

// ADD0 to ADD3 add V16 and V17 to eight of the partial sums.
#define ADD0 \
	WORD $0x4e30d400 /* VFADD V16.S4, V0.S4, V0.S4 */; \
	WORD $0x4e31d421 /* VFADD V17.S4, V1.S4, V1.S4 */

#define ADD1 \
	WORD $0x4e30d442 /* VFADD V16.S4, V2.S4, V2.S4 */; \
	WORD $0x4e31d463 /* VFADD V17.S4, V3.S4, V3.S4 */

#define ADD2 \
	WORD $0x4e30d484 /* VFADD V16.S4, V4.S4, V4.S4 */; \
	WORD $0x4e31d4a5 /* VFADD V17.S4, V5.S4, V5.S4 */

#define ADD3 \
	WORD $0x4e30d4c6 /* VFADD V16.S4, V6.S4, V6.S4 */; \
	WORD $0x4e31d4e7 /* VFADD V17.S4, V7.S4, V7.S4 */

// EIGHT adds the terms of the next eight pairs of values.
#define EIGHT(TERMS, ADD) \
	VLD1.P 32(R0), [V16.S4, V17.S4]; \
	VLD1.P 32(R1), [V18.S4, V19.S4]; \
	TERMS; \
	ADD

// SUM leaves in F0 the sum of the terms in the order of D004: the blocks of
// 32, those of 8, the lanes, the last values.
#define SUM(TERMS, LAST) \
	VEOR V0.B16, V0.B16, V0.B16; \
	VEOR V1.B16, V1.B16, V1.B16; \
	VEOR V2.B16, V2.B16, V2.B16; \
	VEOR V3.B16, V3.B16, V3.B16; \
	VEOR V4.B16, V4.B16, V4.B16; \
	VEOR V5.B16, V5.B16, V5.B16; \
	VEOR V6.B16, V6.B16, V6.B16; \
	VEOR V7.B16, V7.B16, V7.B16; \
	SUBS $32, R2; \
	BLT  no32; \
blocks32: \
	EIGHT(TERMS, ADD0); \
	EIGHT(TERMS, ADD1); \
	EIGHT(TERMS, ADD2); \
	EIGHT(TERMS, ADD3); \
	SUBS $32, R2; \
	BGE  blocks32; \
no32: \
	ADDS $24, R2; \
	BLT  lanes; \
blocks8: \
	EIGHT(TERMS, ADD0); \
	SUBS $8, R2; \
	BGE  blocks8; \
lanes: \
	WORD $0x4e22d400 /* VFADD V2.S4, V0.S4, V0.S4 */; \
	WORD $0x4e23d421 /* VFADD V3.S4, V1.S4, V1.S4 */; \
	WORD $0x4e26d484 /* VFADD V6.S4, V4.S4, V4.S4 */; \
	WORD $0x4e27d4a5 /* VFADD V7.S4, V5.S4, V5.S4 */; \
	WORD $0x4e24d400 /* VFADD V4.S4, V0.S4, V0.S4 */; \
	WORD $0x4e25d421 /* VFADD V5.S4, V1.S4, V1.S4 */; \
	WORD $0x4e21d400 /* VFADD V1.S4, V0.S4, V0.S4 */; \
	VEXT $8, V0.B16, V0.B16, V1.B16; \
	WORD $0x4e21d400 /* VFADD V1.S4, V0.S4, V0.S4 */; \
	VEXT $4, V0.B16, V0.B16, V1.B16; \
	FADDS F1, F0, F0; \
	ADDS $8, R2; \
	BEQ  summed; \
singles: \
	FMOVS.P 4(R0), F16; \
	FMOVS.P 4(R1), F18; \
	LAST; \
	FADDS F16, F0, F0; \
	SUBS $1, R2; \
	BNE  singles; \
summed:

// ONE is a kernel over two rows.
#define ONE(TERMS, LAST) \
	MOVD a_base+0(FP), R0; \
	MOVD a_len+8(FP), R2; \
	MOVD b_base+24(FP), R1; \
	SUM(TERMS, LAST); \
	FMOVS F0, ret+48(FP); \
	RET

// FETCH asks for the row of the id at R8, every 64 bytes of it and its last
// byte, as FETCH of rows_amd64.h does: into the first cache, or the second
// where R9, the bytes ahead, is above nearAhead (D046).
#define FETCH(near, far, done) \
	MOVW.P 4(R8), R10; \
	MADD R7, R3, R10, R10; \
	ADD  R7, R10, R11; \
	SUB  $1, R11; \
	CMP  $const_nearAhead, R9; \
	BLE  near; \
far: \
	PRFM (R10), PLDL2KEEP; \
	ADD  $64, R10; \
	CMP  R11, R10; \
	BLO  far; \
	PRFM (R11), PLDL2KEEP; \
	JMP  done; \
near: \
	PRFM (R10), PLDL1KEEP; \
	ADD  $64, R10; \
	CMP  R11, R10; \
	BLO  near; \
	PRFM (R11), PLDL1KEEP; \
done:

// ROWS is a kernel over the rows ids of data. It asks for the first rows, one
// at least, and then for one more before it computes each.
//
//	R3 the data, R4 the next id, R5 the ids' end, R6 the next sum
//	R7 the bytes of a row, R8 the next id to ask for, R9 how far ahead
//	R10 to R12 scratch
#define ROWS(TERMS, LAST) \
	MOVD q_len+8(FP), R7; \
	MOVD data_base+24(FP), R3; \
	MOVD ids_base+48(FP), R4; \
	MOVD ids_len+56(FP), R5; \
	MOVD out_base+72(FP), R6; \
	MOVD ahead+96(FP), R9; \
	CBZ  R5, end; \
	LSL  $2, R7; \
	ADD  R5<<2, R4, R5; \
	MOVD R4, R8; \
	MOVD R9, R12; \
first: \
	FETCH(near1, far1, done1); \
	SUB  R7, R12; \
	CMP  R7, R12; \
	BLT  row; \
	CMP  R5, R8; \
	BLO  first; \
row: \
	CMP  R5, R8; \
	BHS  fetched; \
	FETCH(near2, far2, done2); \
fetched: \
	MOVD q_base+0(FP), R0; \
	MOVD q_len+8(FP), R2; \
	MOVW.P 4(R4), R1; \
	MADD R7, R3, R1, R1; \
	SUM(TERMS, LAST); \
	FMOVS.P F0, 4(R6); \
	CMP  R5, R4; \
	BLO  row; \
end: \
	RET

// func l2Sq32NEON(a, b []float32) float32
TEXT ·l2Sq32NEON(SB), NOSPLIT, $0-52
	ONE(L2TERMS, L2LAST)

// func l2Sq32RowsNEON(q, data []float32, ids []int32, out []float32, ahead int)
TEXT ·l2Sq32RowsNEON(SB), NOSPLIT, $0-104
	ROWS(L2TERMS, L2LAST)
