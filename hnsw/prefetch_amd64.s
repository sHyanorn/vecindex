#include "textflag.h"

// func prefetch(s []int32)
// PREFETCHT0 on every cache line of s: the start of each 64 bytes and the
// last byte.
TEXT ·prefetch(SB), NOSPLIT, $0-24
	MOVQ s_base+0(FP), AX
	MOVQ s_len+8(FP), CX
	TESTQ CX, CX
	JZ   done
	SHLQ $2, CX
	XORQ BX, BX

loop:
	PREFETCHT0 (AX)(BX*1)
	ADDQ $64, BX
	CMPQ BX, CX
	JLT  loop
	PREFETCHT0 -1(AX)(CX*1)

done:
	RET
