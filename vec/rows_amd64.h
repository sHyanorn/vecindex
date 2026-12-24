// How the row kernels load rows from memory (D046). In a graph search the
// rows lie at random places, and a row takes several times as long to arrive
// as to compute. So a loop asks for the rows up to "ahead" bytes before it
// needs them, at least for the next one: into the first cache up to nearAhead
// and into the second above that (rowsAhead in dot.go).
//
//	R8 the first row of the data
//	R9 the next id to ask for, which the macros move on
//	DI scratch
#include "go_asm.h"

// FETCH asks for the row of the id at R9, every cache line of it: the start
// of each 64 bytes and the row's last byte. bytes holds the size of a row,
// at is scratch, near, far and done are labels. Data in a cache takes the
// loop near, so that one goes on without a jump and is aligned: with the two
// the other way round searches of 1,000 rows were 5% slower.
#define FETCH(bytes, at, near, far, done) \
	MOVLQSX (R9), DI; \
	ADDQ $4, R9; \
	IMULQ bytes, DI; \
	ADDQ R8, DI; \
	XORQ at, at; \
	CMPQ ahead+96(FP), $const_nearAhead; \
	JLE  near; \
far: \
	PREFETCHT1 (DI)(at*1); \
	ADDQ $64, at; \
	CMPQ at, bytes; \
	JLT  far; \
	PREFETCHT1 -1(DI)(bytes*1); \
	JMP  done; \
	PCALIGN $32; \
near: \
	PREFETCHT0 (DI)(at*1); \
	ADDQ $64, at; \
	CMPQ at, bytes; \
	JLT  near; \
	PREFETCHT0 -1(DI)(bytes*1); \
done:

// FETCHFIRST asks for the first rows, one at least, before the loop begins.
// end is the end of the ids, left scratch.
#define FETCHFIRST(bytes, at, left, end) \
	MOVQ ahead+96(FP), left; \
first: \
	FETCH(bytes, at, near1, far1, done1); \
	SUBQ bytes, left; \
	CMPQ left, bytes; \
	JLT  fetched; \
	CMPQ R9, end; \
	JLT  first; \
fetched:

// FETCHNEXT asks for one more row, if there is one, before a row is computed.
#define FETCHNEXT(bytes, at, end) \
	CMPQ R9, end; \
	JGE  done2; \
	FETCH(bytes, at, near2, far2, done2)
