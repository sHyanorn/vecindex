// How the row kernels load rows from memory (D046). In a graph search the
// rows lie at random places, and a row takes several times as long to arrive
// as to compute. So a loop asks for the rows up to AHEAD bytes before it
// needs them, at least for the next one, into the second cache: the first
// has room for few loads at a time.
//
//	R8 the first row of the data
//	R9 the next id to ask for, which the macros move on
//	DI scratch
#define AHEAD 6144

// FETCH asks for the row of the id at R9, every cache line of it: the start
// of each 64 bytes and the row's last byte. bytes holds the size of a row,
// at is scratch, line a label.
#define FETCH(bytes, at, line) \
	MOVLQSX (R9), DI; \
	ADDQ $4, R9; \
	IMULQ bytes, DI; \
	ADDQ R8, DI; \
	XORQ at, at; \
line: \
	PREFETCHT1 (DI)(at*1); \
	ADDQ $64, at; \
	CMPQ at, bytes; \
	JLT  line; \
	PREFETCHT1 -1(DI)(bytes*1)

// FETCHFIRST asks for the first rows, one at least, before the loop begins.
// end is the end of the ids, left scratch.
#define FETCHFIRST(bytes, at, left, end) \
	MOVQ $AHEAD, left; \
first: \
	FETCH(bytes, at, firstline); \
	SUBQ bytes, left; \
	CMPQ left, bytes; \
	JLT  fetched; \
	CMPQ R9, end; \
	JLT  first; \
fetched:

// FETCHNEXT asks for one more row, if there is one, before a row is computed.
#define FETCHNEXT(bytes, at, end) \
	CMPQ R9, end; \
	JGE  asked; \
	FETCH(bytes, at, nextline); \
asked:
