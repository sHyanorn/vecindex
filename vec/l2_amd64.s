#include "textflag.h"
#include "rows_amd64.h"

// func l2Sq32AVX2(a, b []float32) float32
// dot32AVX2 with a subtraction before each product: Y0 to Y3 hold the 32
// partial sums of the squared differences, as there. Differences, squares
// and sums are rounded separately, as in l2Sq32Go: no FMA.
TEXT ·l2Sq32AVX2(SB), NOSPLIT, $0-52
	MOVQ a_base+0(FP), SI
	MOVQ a_len+8(FP), CX
	MOVQ b_base+24(FP), DI
	VXORPS Y0, Y0, Y0
	VXORPS Y1, Y1, Y1
	VXORPS Y2, Y2, Y2
	VXORPS Y3, Y3, Y3
	XORQ AX, AX

blocks32:
	LEAQ 32(AX), DX
	CMPQ DX, CX
	JGT  blocks8
	VMOVUPS (SI)(AX*4), Y4
	VSUBPS  (DI)(AX*4), Y4, Y4
	VMULPS  Y4, Y4, Y4
	VADDPS  Y4, Y0, Y0
	VMOVUPS 32(SI)(AX*4), Y5
	VSUBPS  32(DI)(AX*4), Y5, Y5
	VMULPS  Y5, Y5, Y5
	VADDPS  Y5, Y1, Y1
	VMOVUPS 64(SI)(AX*4), Y6
	VSUBPS  64(DI)(AX*4), Y6, Y6
	VMULPS  Y6, Y6, Y6
	VADDPS  Y6, Y2, Y2
	VMOVUPS 96(SI)(AX*4), Y7
	VSUBPS  96(DI)(AX*4), Y7, Y7
	VMULPS  Y7, Y7, Y7
	VADDPS  Y7, Y3, Y3
	MOVQ DX, AX
	JMP  blocks32

blocks8:
	LEAQ 8(AX), DX
	CMPQ DX, CX
	JGT  lanes
	VMOVUPS (SI)(AX*4), Y4
	VSUBPS  (DI)(AX*4), Y4, Y4
	VMULPS  Y4, Y4, Y4
	VADDPS  Y4, Y0, Y0
	MOVQ DX, AX
	JMP  blocks8

lanes:
	VADDPS Y1, Y0, Y0         // acc0 + acc1
	VADDPS Y3, Y2, Y2         // acc2 + acc3
	VADDPS Y2, Y0, Y0         // v
	VEXTRACTF128 $1, Y0, X1   // v4..v7
	VADDPS X1, X0, X0         // t_l = v_l + v_l+4
	VMOVHLPS X0, X1, X1       // t2, t3
	VADDPS X1, X0, X0         // t0 + t2, t1 + t3
	VMOVSHDUP X0, X1          // t1 + t3
	VADDSS X1, X0, X0         // (t0 + t2) + (t1 + t3)

singles:
	CMPQ AX, CX
	JGE  done
	VMOVSS (SI)(AX*4), X2
	VSUBSS (DI)(AX*4), X2, X2
	VMULSS X2, X2, X2
	VADDSS X2, X0, X0
	INCQ AX
	JMP  singles

done:
	VZEROUPPER
	MOVSS X0, ret+48(FP)
	RET

// func l2Sq32RowsAVX2(q, data []float32, ids []int32, out []float32, ahead int)
// dot32RowsAVX2 with l2Sq32AVX2's instructions in place of dot32AVX2's:
// out[k] = l2Sq32AVX2(q, row ids[k] of data), rows of len(q) values.
// L2Sq32Rows has checked the ids and len(out). Registers as in dot32RowsAVX2.
TEXT ·l2Sq32RowsAVX2(SB), NOSPLIT, $0-104
	MOVQ q_base+0(FP), SI
	MOVQ q_len+8(FP), CX
	MOVQ data_base+24(FP), R8
	MOVQ ids_base+48(FP), R10
	MOVQ ids_len+56(FP), R13
	MOVQ out_base+72(FP), R11
	LEAQ (R10)(R13*4), R13
	CMPQ R10, R13
	JGE  rowsret
	MOVQ CX, R12
	SHLQ $2, R12
	MOVQ R10, R9
	FETCHFIRST(R12, BX, DX, R13)

row:
	FETCHNEXT(R12, BX, R13)
	MOVLQSX (R10), DI
	ADDQ $4, R10
	IMULQ R12, DI
	ADDQ R8, DI
	VXORPS Y0, Y0, Y0
	VXORPS Y1, Y1, Y1
	VXORPS Y2, Y2, Y2
	VXORPS Y3, Y3, Y3
	XORQ AX, AX

	PCALIGN $32

rblocks32:
	LEAQ 32(AX), DX
	CMPQ DX, CX
	JGT  rblocks8
	VMOVUPS (SI)(AX*4), Y4
	VSUBPS  (DI)(AX*4), Y4, Y4
	VMULPS  Y4, Y4, Y4
	VADDPS  Y4, Y0, Y0
	VMOVUPS 32(SI)(AX*4), Y5
	VSUBPS  32(DI)(AX*4), Y5, Y5
	VMULPS  Y5, Y5, Y5
	VADDPS  Y5, Y1, Y1
	VMOVUPS 64(SI)(AX*4), Y6
	VSUBPS  64(DI)(AX*4), Y6, Y6
	VMULPS  Y6, Y6, Y6
	VADDPS  Y6, Y2, Y2
	VMOVUPS 96(SI)(AX*4), Y7
	VSUBPS  96(DI)(AX*4), Y7, Y7
	VMULPS  Y7, Y7, Y7
	VADDPS  Y7, Y3, Y3
	MOVQ DX, AX
	JMP  rblocks32

rblocks8:
	LEAQ 8(AX), DX
	CMPQ DX, CX
	JGT  rlanes
	VMOVUPS (SI)(AX*4), Y4
	VSUBPS  (DI)(AX*4), Y4, Y4
	VMULPS  Y4, Y4, Y4
	VADDPS  Y4, Y0, Y0
	MOVQ DX, AX
	JMP  rblocks8

rlanes:
	VADDPS Y1, Y0, Y0         // acc0 + acc1
	VADDPS Y3, Y2, Y2         // acc2 + acc3
	VADDPS Y2, Y0, Y0         // v
	VEXTRACTF128 $1, Y0, X1   // v4..v7
	VADDPS X1, X0, X0         // t_l = v_l + v_l+4
	VMOVHLPS X0, X1, X1       // t2, t3
	VADDPS X1, X0, X0         // t0 + t2, t1 + t3
	VMOVSHDUP X0, X1          // t1 + t3
	VADDSS X1, X0, X0         // (t0 + t2) + (t1 + t3)

rsingles:
	CMPQ AX, CX
	JGE  rstore
	VMOVSS (SI)(AX*4), X2
	VSUBSS (DI)(AX*4), X2, X2
	VMULSS X2, X2, X2
	VADDSS X2, X0, X0
	INCQ AX
	JMP  rsingles

rstore:
	VMOVSS X0, (R11)
	ADDQ $4, R11
	CMPQ R10, R13
	JLT  row
	VZEROUPPER

rowsret:
	RET
