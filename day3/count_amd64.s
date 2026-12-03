//go:build amd64 && amd64.v3

#include "textflag.h"

// AX walks row headers; DI/R10 are r/c; R8/R9 are byte strides.
// R12/R13 walk the right/down destinations backwards along each input row.
TEXT ·buildRays(SB), NOSPLIT, $0-120
	MOVQ lines_base+0(FP), AX
	MOVQ lines_len+8(FP), DI
	LEAQ 8(DI*8), R8
	MOVQ 8(AX), R9
	LEAQ 8(R9*8), R9
	MOVQ diagonal_base+72(FP), DX
	MOVQ starts_base+96(FP), SI
	DECQ DI
	IMUL3Q $24, DI, BX
	ADDQ BX, AX

build_row:
	MOVQ (AX), R11
	MOVQ 8(AX), R10
	DECQ R10
	MOVQ R10, R12
	IMULQ R8, R12
	LEAQ (R12)(DI*8), R12
	ADDQ right_base+24(FP), R12
	MOVQ DI, R13
	IMULQ R9, R13
	LEAQ (R13)(R10*8), R13
	ADDQ down_base+48(FP), R13

build_column:
	XORQ R15, R15
	CMPB (R11)(R10*1), $35
	SETEQ R15
	MOVQ (R12)(R8*1), BX
	ADDQ BX, BX
	ORQ R15, BX
	MOVQ BX, (R12)
	MOVQ (R13)(R9*1), CX
	ADDQ CX, CX
	ORQ R15, CX
	MOVQ CX, (R13)
	LEAQ (DI)(R10*1), BX
	MOVQ 16(SI)(BX*8), CX
	ADDQ DI, CX
	MOVQ 8(DX)(CX*8), CX
	ADDQ CX, CX
	ORQ R15, CX
	MOVQ (SI)(BX*8), BX
	ADDQ DI, BX
	MOVQ CX, (DX)(BX*8)
	SUBQ R8, R12
	SUBQ $8, R13
	DECQ R10
	JGE build_column
	SUBQ $24, AX
	DECQ DI
	JGE build_row
	RET

// Independent accumulators avoid serializing the four POPCNT results.
TEXT ·countMatchesScalar(SB), NOSPLIT, $0-80
	MOVQ right_base+0(FP), SI
	MOVQ right_len+8(FP), CX
	MOVQ down_base+24(FP), DI
	MOVQ diagonal_base+48(FP), DX
	LEAQ -8(DI)(CX*8), DI
	XORQ AX, AX
	XORQ BX, BX
	XORQ R8, R8
	XORQ R9, R9
	CMPQ CX, $4
	JL scalar_tail

scalar_loop:
	MOVQ 0(SI), R10
	MOVQ 8(SI), R11
	MOVQ 16(SI), R12
	MOVQ 24(SI), R13
	ANDQ 0(DI), R10
	ANDQ -8(DI), R11
	ANDQ -16(DI), R12
	ANDQ -24(DI), R13
	ANDQ 0(DX), R10
	ANDQ 8(DX), R11
	ANDQ 16(DX), R12
	ANDQ 24(DX), R13
	POPCNTQ R10, R10
	POPCNTQ R11, R11
	POPCNTQ R12, R12
	POPCNTQ R13, R13
	ADDQ R10, AX
	ADDQ R11, BX
	ADDQ R12, R8
	ADDQ R13, R9
	ADDQ $32, SI
	SUBQ $32, DI
	ADDQ $32, DX
	SUBQ $4, CX
	CMPQ CX, $4
	JGE scalar_loop

scalar_tail:
	ADDQ BX, AX
	ADDQ R8, AX
	ADDQ R9, AX
	TESTQ CX, CX
	JE scalar_done

scalar_tail_loop:
	MOVQ (SI), R10
	ANDQ (DI), R10
	ANDQ (DX), R10
	POPCNTQ R10, R10
	ADDQ R10, AX
	ADDQ $8, SI
	SUBQ $8, DI
	ADDQ $8, DX
	DECQ CX
	JNZ scalar_tail_loop

scalar_done:
	MOVQ AX, ret+72(FP)
	RET

DATA ·popcntTable<>+0(SB)/8, $0x0302020102010100
DATA ·popcntTable<>+8(SB)/8, $0x0403030203020201
DATA ·popcntTable<>+16(SB)/8, $0x0302020102010100
DATA ·popcntTable<>+24(SB)/8, $0x0403030203020201
GLOBL ·popcntTable<>(SB), RODATA|NOPTR, $32
DATA ·nibbleMask<>(SB)/1, $0x0f
GLOBL ·nibbleMask<>(SB), RODATA|NOPTR, $1

// AVX2 has no vector POPCNT: count low and high nibbles with VPSHUFB,
// then sum each group of eight bytes with VPSADBW.
TEXT ·countMatches(SB), NOSPLIT, $0-80
	MOVQ right_base+0(FP), SI
	MOVQ right_len+8(FP), CX
	MOVQ down_base+24(FP), DI
	MOVQ diagonal_base+48(FP), DX
	LEAQ -8(DI)(CX*8), DI
	XORQ AX, AX
	CMPQ CX, $8
	JL avx_tail
	VMOVDQU ·popcntTable<>(SB), Y3
	VPBROADCASTB ·nibbleMask<>(SB), Y4
	VPXOR Y5, Y5, Y5
	VPXOR Y6, Y6, Y6

avx_loop:
	VMOVDQU (SI), Y0
	VMOVDQU -24(DI), Y1
	VPERMQ $0x1b, Y1, Y1
	VPAND (DX), Y0, Y0
	VPAND Y1, Y0, Y0
	VPAND Y4, Y0, Y1
	VPSRLW $4, Y0, Y0
	VPAND Y4, Y0, Y0
	VPSHUFB Y1, Y3, Y1
	VPSHUFB Y0, Y3, Y0
	VPADDB Y1, Y0, Y0
	VPSADBW Y6, Y0, Y0
	VPADDQ Y0, Y5, Y5
	ADDQ $32, SI
	SUBQ $32, DI
	ADDQ $32, DX
	SUBQ $4, CX
	CMPQ CX, $4
	JGE avx_loop
	VEXTRACTI128 $1, Y5, X0
	VPADDQ X5, X0, X0
	VPSRLDQ $8, X0, X1
	VPADDQ X1, X0, X0
	VMOVQ X0, AX
	VZEROUPPER

avx_tail:
	TESTQ CX, CX
	JE avx_done

avx_tail_loop:
	MOVQ (SI), R10
	ANDQ (DI), R10
	ANDQ (DX), R10
	POPCNTQ R10, R10
	ADDQ R10, AX
	ADDQ $8, SI
	SUBQ $8, DI
	ADDQ $8, DX
	DECQ CX
	JNZ avx_tail_loop

avx_done:
	MOVQ AX, ret+72(FP)
	RET
