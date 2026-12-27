#include "go_asm.h"
#include "textflag.h"

// The kernels in NEON (D062). Go 1.26 does not know the vector instructions
// for floats and for products of integers, so they are WORDs, each with its
// instruction behind it. TestWords compares the two. VSADALP, SADALP in Arm's
// manual, is not known to Go 1.27 either.
//
//	R0, R1 the values of the two rows not read yet, R2 their number
//	V0 to V7 the partial sums, for float32 the 32 of D004, eight to a pair
//	V16 to V23 scratch

// DOTTERMS makes V16 and V17 their products with V18 and V19, and DOTLAST does
// so for the one value in F16 and F18.
#define DOTTERMS \
	WORD $0x6e32de10 /* VFMUL V18.S4, V16.S4, V16.S4 */; \
	WORD $0x6e33de31 /* VFMUL V19.S4, V17.S4, V17.S4 */

#define DOTLAST \
	FMULS F18, F16, F16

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

#define ZERO \
	VEOR V0.B16, V0.B16, V0.B16; \
	VEOR V1.B16, V1.B16, V1.B16; \
	VEOR V2.B16, V2.B16, V2.B16; \
	VEOR V3.B16, V3.B16, V3.B16; \
	VEOR V4.B16, V4.B16, V4.B16; \
	VEOR V5.B16, V5.B16, V5.B16; \
	VEOR V6.B16, V6.B16, V6.B16; \
	VEOR V7.B16, V7.B16, V7.B16

// FLOATS leaves in F0 the sum of the terms in the order of D004: the blocks of
// 32, those of 8, the lanes, the last values.
#define FLOATS(TERMS, LAST) \
	ZERO; \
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

// ONE is a kernel over two rows. SUM leaves the result in F0.
#define ONE(SUM) \
	MOVD a_base+0(FP), R0; \
	MOVD a_len+8(FP), R2; \
	MOVD b_base+24(FP), R1; \
	SUM; \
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

// ROWS is a kernel over the rows ids of data, whose values have 1<<SHIFT bytes.
// It asks for the first rows, one at least, and then for one more before it
// computes each.
//
//	R3 the data, R4 the next id, R5 the ids' end, R6 the next sum
//	R7 the bytes of a row, R8 the next id to ask for, R9 how far ahead
//	R10 to R12 scratch
#define ROWS(SHIFT, SUM) \
	MOVD q_len+8(FP), R7; \
	MOVD data_base+24(FP), R3; \
	MOVD ids_base+48(FP), R4; \
	MOVD ids_len+56(FP), R5; \
	MOVD out_base+72(FP), R6; \
	MOVD ahead+96(FP), R9; \
	CBZ  R5, end; \
	LSL  $SHIFT, R7; \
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
	SUM; \
	FMOVS.P F0, 4(R6); \
	CMP  R5, R4; \
	BLO  row; \
end: \
	RET

// func dot32NEON(a, b []float32) float32
TEXT ·dot32NEON(SB), NOSPLIT, $0-52
	ONE(FLOATS(DOTTERMS, DOTLAST))

// func dot32RowsNEON(q, data []float32, ids []int32, out []float32, ahead int)
TEXT ·dot32RowsNEON(SB), NOSPLIT, $0-104
	ROWS(2, FLOATS(DOTTERMS, DOTLAST))

// func l2Sq32NEON(a, b []float32) float32
TEXT ·l2Sq32NEON(SB), NOSPLIT, $0-52
	ONE(FLOATS(L2TERMS, L2LAST))

// func l2Sq32RowsNEON(q, data []float32, ids []int32, out []float32, ahead int)
TEXT ·l2Sq32RowsNEON(SB), NOSPLIT, $0-104
	ROWS(2, FLOATS(L2TERMS, L2LAST))

// FOUR adds the products of the next four pairs of values, widened to float64,
// to the partial sums in LOW and HIGH. They are exact there, so fusing them
// with the addition changes nothing (D003).
#define FOUR(LOW, HIGH) \
	VLD1.P 16(R0), [V16.S4]; \
	VLD1.P 16(R1), [V18.S4]; \
	WORD $0x0e617a14 /* VFCVTL V16.S2, V20.D2 */; \
	WORD $0x4e617a15 /* VFCVTL2 V16.S4, V21.D2 */; \
	WORD $0x0e617a56 /* VFCVTL V18.S2, V22.D2 */; \
	WORD $0x4e617a57 /* VFCVTL2 V18.S4, V23.D2 */; \
	VFMLA V22.D2, V20.D2, LOW.D2; \
	VFMLA V23.D2, V21.D2, HIGH.D2

// func dotNEON(a, b []float32) float64
// The order is D003's: V0 to V7 hold its 16 partial sums.
TEXT ·dotNEON(SB), NOSPLIT, $0-56
	MOVD a_base+0(FP), R0
	MOVD a_len+8(FP), R2
	MOVD b_base+24(FP), R1
	ZERO
	SUBS $16, R2
	BLT  no16

blocks16:
	FOUR(V0, V1)
	FOUR(V2, V3)
	FOUR(V4, V5)
	FOUR(V6, V7)
	SUBS $16, R2
	BGE  blocks16

no16:
	ADDS $12, R2
	BLT  lanes

blocks4:
	FOUR(V0, V1)
	SUBS $4, R2
	BGE  blocks4

lanes:
	WORD $0x4e62d400 /* VFADD V2.D2, V0.D2, V0.D2 */
	WORD $0x4e63d421 /* VFADD V3.D2, V1.D2, V1.D2 */
	WORD $0x4e66d484 /* VFADD V6.D2, V4.D2, V4.D2 */
	WORD $0x4e67d4a5 /* VFADD V7.D2, V5.D2, V5.D2 */
	WORD $0x4e64d400 /* VFADD V4.D2, V0.D2, V0.D2 */
	WORD $0x4e65d421 /* VFADD V5.D2, V1.D2, V1.D2 */
	WORD $0x4e61d400 /* VFADD V1.D2, V0.D2, V0.D2 */
	VEXT  $8, V0.B16, V0.B16, V1.B16
	FADDD F1, F0, F0
	ADDS  $4, R2
	BEQ   summed

singles:
	FMOVS.P 4(R0), F16
	FMOVS.P 4(R1), F18
	FCVTSD  F16, F16
	FCVTSD  F18, F18
	FMADDD  F18, F0, F16, F0
	SUBS    $1, R2
	BNE     singles

summed:
	FMOVD F0, ret+48(FP)
	RET

// func dotInt8NEON(c []int8, v []int16) int32
// Each step widens 16 codes to int16 and adds their products with 16 query
// values to V0 to V3, four int32 each. The additions wrap, so their order does
// not change the result.
TEXT ·dotInt8NEON(SB), NOSPLIT, $0-52
	MOVD c_base+0(FP), R0
	MOVD c_len+8(FP), R2
	MOVD v_base+24(FP), R1
	ZERO
	SUBS $16, R2
	BLT  lanes

blocks16:
	VLD1.P 16(R0), [V16.B16]
	VLD1.P 32(R1), [V18.H8, V19.H8]
	WORD $0x0f08a614 /* VSXTL V16.B8, V20.H8 */
	WORD $0x4f08a615 /* VSXTL2 V16.B16, V21.H8 */
	WORD $0x0e728280 /* VSMLAL V18.H4, V20.H4, V0.S4 */
	WORD $0x4e728281 /* VSMLAL2 V18.H8, V20.H8, V1.S4 */
	WORD $0x0e7382a2 /* VSMLAL V19.H4, V21.H4, V2.S4 */
	WORD $0x4e7382a3 /* VSMLAL2 V19.H8, V21.H8, V3.S4 */
	SUBS $16, R2
	BGE  blocks16

lanes:
	VADD  V1.S4, V0.S4, V0.S4
	VADD  V3.S4, V2.S4, V2.S4
	VADD  V2.S4, V0.S4, V0.S4
	VADDV V0.S4, V0
	FMOVS F0, R3
	ADDS  $16, R2
	BEQ   summed

singles:
	MOVB.P 1(R0), R4
	MOVH.P 2(R1), R5
	MADDW  R5, R3, R4, R3
	SUBS   $1, R2
	BNE    singles

summed:
	MOVW R3, ret+48(FP)
	RET

// BYTES32 leaves in V20 and V21 the products of the next 32 pairs of int8, two
// to an int16, where two of at most 127*128 fit.
#define BYTES32 \
	VLD1.P 32(R0), [V16.B16, V17.B16]; \
	VLD1.P 32(R1), [V18.B16, V19.B16]; \
	WORD $0x0e32c214 /* VSMULL V18.B8, V16.B8, V20.H8 */; \
	WORD $0x4e32c215 /* VSMULL2 V18.B16, V16.B16, V21.H8 */; \
	WORD $0x0e338234 /* VSMLAL V19.B8, V17.B8, V20.H8 */; \
	WORD $0x4e338235 /* VSMLAL2 V19.B16, V17.B16, V21.H8 */

// PAIRS0 and PAIRS1 add them, two neighbors to an int32, to four of the
// partial sums. These additions wrap, so their order does not change the
// result.
#define PAIRS0 \
	WORD $0x4e606a80 /* VSADALP V20.H8, V0.S4 */; \
	WORD $0x4e606aa1 /* VSADALP V21.H8, V1.S4 */

#define PAIRS1 \
	WORD $0x4e606a82 /* VSADALP V20.H8, V2.S4 */; \
	WORD $0x4e606aa3 /* VSADALP V21.H8, V3.S4 */

// BYTES leaves in F0 the sum of the products of int8. R10 to R12 are scratch.
#define BYTES \
	VEOR V0.B16, V0.B16, V0.B16; \
	VEOR V1.B16, V1.B16, V1.B16; \
	VEOR V2.B16, V2.B16, V2.B16; \
	VEOR V3.B16, V3.B16, V3.B16; \
	SUBS $64, R2; \
	BLT  no64; \
blocks64: \
	BYTES32; \
	PAIRS0; \
	BYTES32; \
	PAIRS1; \
	SUBS $64, R2; \
	BGE  blocks64; \
no64: \
	ADDS $32, R2; \
	BLT  no32; \
	BYTES32; \
	PAIRS0; \
	SUB  $32, R2; \
no32: \
	ADDS $24, R2; \
	BLT  lanes; \
blocks8: \
	VLD1.P 8(R0), [V16.B8]; \
	VLD1.P 8(R1), [V18.B8]; \
	WORD $0x0e32c214 /* VSMULL V18.B8, V16.B8, V20.H8 */; \
	WORD $0x4e606a80 /* VSADALP V20.H8, V0.S4 */; \
	SUBS $8, R2; \
	BGE  blocks8; \
lanes: \
	VADD  V1.S4, V0.S4, V0.S4; \
	VADD  V3.S4, V2.S4, V2.S4; \
	VADD  V2.S4, V0.S4, V0.S4; \
	VADDV V0.S4, V0; \
	ADDS  $8, R2; \
	BEQ   summed; \
	FMOVS F0, R12; \
singles: \
	MOVB.P 1(R0), R10; \
	MOVB.P 1(R1), R11; \
	MADDW  R11, R12, R10, R12; \
	SUBS   $1, R2; \
	BNE    singles; \
	FMOVS  R12, F0; \
summed:

// func dotBytesNEON(a, b []int8) int32
TEXT ·dotBytesNEON(SB), NOSPLIT, $0-52
	ONE(BYTES)

// func dotBytesRowsNEON(q, data []int8, ids, out []int32, ahead int)
TEXT ·dotBytesRowsNEON(SB), NOSPLIT, $0-104
	ROWS(0, BYTES)
