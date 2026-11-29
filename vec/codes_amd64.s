#include "textflag.h"

// func dotInt8AVX2(c []int8, v []int16) int32
// Each step widens 16 codes to int16 (VPMOVSXBW), multiplies them with 16
// query values and adds neighbouring products into 8 int32 (VPMADDWD), and
// adds those to Y0. The products fit in int32 and the additions wrap, so
// the order of the additions does not change the result.
TEXT ·dotInt8AVX2(SB), NOSPLIT, $0-52
	MOVQ c_base+0(FP), SI
	MOVQ c_len+8(FP), CX
	MOVQ v_base+24(FP), DI
	VPXOR Y0, Y0, Y0
	XORQ AX, AX

blocks16:
	LEAQ 16(AX), DX
	CMPQ DX, CX
	JGT  lanes
	VPMOVSXBW (SI)(AX*1), Y1
	VPMADDWD (DI)(AX*2), Y1, Y1
	VPADDD Y1, Y0, Y0
	MOVQ DX, AX
	JMP  blocks16

lanes:
	VEXTRACTI128 $1, Y0, X1
	VPADDD X1, X0, X0
	VPSHUFD $0x4e, X0, X1
	VPADDD X1, X0, X0
	VPSHUFD $0xb1, X0, X1
	VPADDD X1, X0, X0
	MOVQ X0, BX

singles:
	CMPQ AX, CX
	JGE  done
	MOVBLSX (SI)(AX*1), R8
	MOVWLSX (DI)(AX*2), R9
	IMULL R9, R8
	ADDL R8, BX
	INCQ AX
	JMP  singles

done:
	VZEROUPPER
	MOVL BX, ret+48(FP)
	RET
