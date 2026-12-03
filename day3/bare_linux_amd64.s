//go:build bare && linux && amd64 && amd64.v3 && go1.22 && !go1.23

#include "textflag.h"

// Go 1.22's ABI wrappers restore R14 from FS:-8 even for nosplit functions.
// No goroutine is needed: all executed Go code is nosplit and allocation-free.
GLOBL ·bareTLS<>(SB), NOPTR, $16
DATA ·bareTLSError<>+0(SB)/8, $"TLS setu"
DATA ·bareTLSError<>+8(SB)/8, $"p failed"
DATA ·bareTLSError<>+16(SB)/1, $"\n"
GLOBL ·bareTLSError<>(SB), RODATA|NOPTR, $17

TEXT ·bareStart(SB), NOSPLIT|NOFRAME, $0-0
	CLD
	XORQ R14, R14
	XORPS X15, X15
	MOVQ $158, AX             // arch_prctl(ARCH_SET_FS, &bareTLS[1])
	MOVQ $0x1002, DI
	LEAQ ·bareTLS<>+8(SB), SI
	SYSCALL
	TESTQ AX, AX
	JNE tls_failed
	SUBQ $8, SP
	CALL ·bareMain(SB)
	MOVQ 0(SP), DI
	MOVQ $231, AX             // exit_group(status)
	SYSCALL

tls_failed:
	MOVQ $1, AX
	MOVQ $2, DI
	LEAQ ·bareTLSError<>(SB), SI
	MOVQ $17, DX
	SYSCALL
	MOVQ $1, DI
	MOVQ $231, AX
	SYSCALL
	HLT

TEXT ·bareSyscall3(SB), NOSPLIT, $0-40
	MOVQ number+0(FP), AX
	MOVQ a1+8(FP), DI
	MOVQ a2+16(FP), SI
	MOVQ a3+24(FP), DX
	SYSCALL
	MOVQ AX, ret+32(FP)
	RET

TEXT ·bareZero(SB), NOSPLIT, $0-16
	MOVQ address+0(FP), DI
	MOVQ count+8(FP), CX
	XORQ AX, AX
	REP; STOSQ
	RET
