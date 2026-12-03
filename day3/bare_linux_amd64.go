//go:build bare && linux && amd64 && amd64.v3 && go1.22 && !go1.23

package main

import (
	"math/bits"
	"unsafe"
)

const bareMaxSide = 512

// Raw slice descriptors avoid generating GC write barriers in the bare path.
type bareRow struct {
	data             uintptr
	length, capacity int
}

var (
	bareInput  [bareMaxSide*(bareMaxSide+2) + 1]byte
	bareRows   [bareMaxSide]bareRow
	bareRays   [3 * (bareMaxSide + 1) * (bareMaxSide + 1)]uint64
	bareStarts [2*bareMaxSide + 1]int
	bareOutput [128]byte
	bareUsed   int
)

// The custom ELF entry calls bareMain instead of the standard Go startup.
func main() {
	bareReport("", "bare build requires -ldflags='-E main.bareStart'\n")
	bareSyscall3(231, 2, 0, 0)
}

//go:noescape
func bareSyscall3(number, a1, a2, a3 uintptr) int64

//go:noescape
func bareZero(address *uint64, count uintptr)

//go:nosplit
func bareMain() int {
	if !bareSolve("ex1.txt\x00") || !bareSolve("input.txt\x00") {
		return 1
	}
	if !bareWriteAll(1, uintptr(unsafe.Pointer(&bareOutput[0])), bareUsed) {
		bareReport("", "stdout: write failed\n")
		return 1
	}
	return 0
}

//go:nosplit
func bareSolve(path string) bool {
	n, status := bareRead(path)
	switch status {
	case 1:
		bareReport(path, ": open failed\n")
		return false
	case 2:
		bareReport(path, ": read failed\n")
		return false
	case 3:
		bareReport(path, ": input exceeds fixed workspace\n")
		return false
	case 4:
		bareReport(path, ": close failed\n")
		return false
	}
	height, width, valid := bareParse(n)
	if !valid {
		bareReport(path, ": ragged grid or dimensions exceed 512\n")
		return false
	}
	part1, part2 := bareCount(height, width)
	bareAppend("Part 1: ")
	bareNumber(part1)
	bareAppend(", Part 2: ")
	bareNumber(part2)
	bareAppend("\n")
	return true
}

//go:nosplit
func bareRead(path string) (used, status int) {
	var fd int64
	for {
		fd = bareSyscall3(2, uintptr(unsafe.Pointer(unsafe.StringData(path))), 0, 0)
		if fd != -4 { // EINTR
			break
		}
	}
	if fd < 0 {
		return 0, 1
	}
	for used < len(bareInput) {
		n := bareSyscall3(0, uintptr(fd), uintptr(unsafe.Pointer(&bareInput[used])), uintptr(len(bareInput)-used))
		if n == -4 {
			continue
		}
		if n < 0 {
			status = 2
			break
		}
		if n == 0 {
			break
		}
		used += int(n)
	}
	if used == len(bareInput) {
		status = 3
	}
	if closed := bareSyscall3(3, uintptr(fd), 0, 0); closed < 0 && status == 0 {
		status = 4
	}
	return used, status
}

//go:nosplit
func bareParse(n int) (height, width int, valid bool) {
	for start := 0; start < n; {
		end := start
		for end < n && bareInput[end] != '\n' {
			end++
		}
		stop := end
		if stop > start && bareInput[stop-1] == '\r' {
			stop--
		}
		if height == bareMaxSide || stop-start > bareMaxSide {
			return 0, 0, false
		}
		if height == 0 {
			width = stop - start
		} else if stop-start != width {
			return 0, 0, false
		}
		bareRows[height] = bareRow{uintptr(unsafe.Pointer(&bareInput[start])), stop - start, stop - start}
		height++
		start = end + 1
	}
	return height, width, true
}

//go:nosplit
func bareCount(height, width int) (axisAligned, all int) {
	if height < 2 || width < 2 {
		return 0, 0
	}
	rowStride, columnStride := width+1, height+1
	area := rowStride * columnStride
	bareZero(&bareRays[0], uintptr(3*area))
	right := bareRays[:area]
	down := bareRays[area : 2*area]
	diagonal := bareRays[2*area : 3*area]
	starts := bareStarts[:height+width+1]
	next := 0
	for sum := range starts {
		first, last := max(0, sum-width), min(height, sum)
		starts[sum] = next - first
		next += last - first + 1
	}
	lines := (*[bareMaxSide][]byte)(unsafe.Pointer(&bareRows[0]))[:height]
	buildRays(lines, right, down, diagonal, starts)
	for r, row := range lines {
		for c, tree := range row {
			if tree != '#' {
				continue
			}
			maxDx := min(width-c-1, height-r-1)
			for dxBase := 1; dxBase <= maxDx; dxBase += 64 {
				maxDy := min(c, height-r-dxBase-1)
				rightIx := (c+dxBase)*columnStride + r
				downIx := (r+dxBase)*rowStride + c
				diagonalIx := starts[r+c+2*dxBase] + r + dxBase
				axisAligned += bits.OnesCount64(right[rightIx] & down[downIx] & diagonal[diagonalIx])
				all += countMatches(right[rightIx:rightIx+maxDy+1],
					down[downIx-maxDy:downIx+1], diagonal[diagonalIx:diagonalIx+maxDy+1])
			}
		}
	}
	return axisAligned, all
}

//go:nosplit
func bareAppend(text string) {
	for i := 0; i < len(text); i++ {
		bareOutput[bareUsed] = text[i]
		bareUsed++
	}
}

//go:nosplit
func bareNumber(value int) {
	var digits [20]byte
	i := len(digits)
	for {
		i--
		digits[i] = byte(value%10) + '0'
		value /= 10
		if value == 0 {
			break
		}
	}
	for ; i < len(digits); i++ {
		bareOutput[bareUsed] = digits[i]
		bareUsed++
	}
}

//go:nosplit
func bareWriteAll(fd, address uintptr, size int) bool {
	for used := 0; used < size; {
		n := bareSyscall3(1, fd, address+uintptr(used), uintptr(size-used))
		if n == -4 {
			continue
		}
		if n <= 0 {
			return false
		}
		used += int(n)
	}
	return true
}

//go:nosplit
func bareReport(path, message string) {
	if len(path) > 0 && !bareWriteAll(2, uintptr(unsafe.Pointer(unsafe.StringData(path))), len(path)-1) {
		return
	}
	bareWriteAll(2, uintptr(unsafe.Pointer(unsafe.StringData(message))), len(message))
}
