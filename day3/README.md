# Day 3

Build the **package**, not just `main.go`, so Go includes its assembly files:

```sh
GOAMD64=v3 go build -ldflags="-s -w" -o day3-turbo .
GOMAXPROCS=1 ./day3-turbo
```

Run from the directory containing `ex1.txt` and `input.txt`. The output contains
both parts for each file.
The solver is single-threaded; `GOMAXPROCS=1` reduces scheduler startup overhead.

The `v3` build targets AVX2/POPCNT CPUs, including the i7-13800H. It uses
hand-written assembly to prepare the ray tables and AVX2 nibble lookups to
count their intersections. Default builds use a portable Go implementation;
do not run a `v3` binary on a CPU without the required instructions.

Input rows are zero-copy byte slices of the file. LF, CRLF and a missing final
newline are supported; ragged grids return an error. Each ray word represents
64 possible square sizes. The three tables use different memory layouts so
their intersections can be read contiguously, with one stream reversed.
Part 1 is the axis-aligned subset of the same calculation used for part 2.

```sh
GOAMD64=v3 go test ./...
GOMAXPROCS=1 GOAMD64=v3 go test -run '^$' -bench '^BenchmarkSolve$' -benchmem -count 5
GOMAXPROCS=1 GOAMD64=v3 go test -run '^$' -bench '^BenchmarkMatches$'
```

`BenchmarkSolve` includes opening, reading and parsing **both files**, both
parts and result formatting. It excludes process startup and console writes.
For whole-process timings, build first and run the executable repeatedly in
an already-running WSL shell, with the binary and inputs on its Linux
filesystem. A single shell `time` result is too coarse to compare submillisecond
solver improvements.

## Experimental Linux entry without Go runtime startup

Using **Go 1.22.x**, on Linux amd64 with the same AVX2/v3 CPU requirement:

```sh
GOAMD64=v3 go build -tags bare -ldflags="-E main.bareStart -s -w" -o day3-bare .
./day3-bare
```

This is deliberately not ordinary supported Go execution. The ELF entry skips
`runtime.rt0_go`, package initialization, the scheduler, and GC. It installs
the minimal TLS slot required by Go 1.22's assembly-call wrappers, then calls
allocation-free, `nosplit` Go code on the initial Linux process stack. The
assembly ray-building and AVX2 counting kernels are shared with the normal build.
Files are read using raw Linux syscalls; both answer lines are formatted by hand
and written together, with short reads/writes and EINTR handled.

The fixed BSS workspace accepts rectangular grids up to **512 x 512**. Input
validation failures and returned syscall errors produce stderr diagnostics and
exit status 1; signals retain Linux's default dispositions.
There are no heap allocations, goroutines, runtime CPU checks, signal handlers,
or panic recovery. Bounds-check panic branches remain in the machine code but
must never be reached. Raw row descriptors intentionally avoid GC write barriers.
Do not add ordinary library calls or remove `nosplit` casually: compiler-emitted
runtime dependencies can make this executable crash. Build constraints reject
other Go minor versions rather than assume their internal ABI is compatible.
Omitting the custom entry linker flag produces an explicit error, not a silent
empty program.

`GOAMD64=v3 go test ./...` on Go 1.22 Linux also builds and executes the custom-entry
binary against the puzzle files, synthetic/word-boundary/capacity cases, and
malformed-input and I/O failures. Normal builds retain the portable/runtime-backed
implementation and have no fixed grid-size limit.
