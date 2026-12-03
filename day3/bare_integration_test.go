//go:build linux && amd64 && amd64.v3 && !bare && go1.22 && !go1.23

package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBareExecutable(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "day3-bare")
	build := exec.Command("go", "build", "-tags=bare", "-ldflags=-E main.bareStart", "-o", binary, ".")
	build.Env = append(os.Environ(), "GOAMD64=v3")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building custom-entry executable: %v\n%s", err, out)
	}
	t.Run("entry flag required", func(t *testing.T) {
		wrong := filepath.Join(t.TempDir(), "wrong-entry")
		build := exec.Command("go", "build", "-tags=bare", "-o", wrong, ".")
		build.Env = append(os.Environ(), "GOAMD64=v3")
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("building default-entry executable: %v\n%s", err, out)
		}
		out, err := exec.Command(wrong).CombinedOutput()
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 2 || !bytes.Contains(out, []byte("requires")) {
			t.Fatalf("error %v, output %q; want explicit missing-entry error", err, out)
		}
	})
	dir := t.TempDir()
	put := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(want string) {
		t.Helper()
		cmd := exec.Command(binary)
		cmd.Dir = dir
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil || stderr.Len() != 0 || string(out) != want {
			t.Fatalf("got %q, stderr %q, error %v; want %q", out, stderr.String(), err, want)
		}
	}
	for _, pair := range [][2]string{
		{"", ""},
		{"\n\n", "\r\n"},
		{"##\n##\n", "##\n.#"},
		{"##\r\n##\r\n", "..\n##\r\n"},
	} {
		want := ""
		for i, name := range []string{"ex1.txt", "input.txt"} {
			put(name, pair[i])
			lines, err := parseGrid([]byte(pair[i]))
			if err != nil {
				t.Fatal(err)
			}
			axis, all := referenceSquares(lines)
			want += fmt.Sprintf("Part 1: %d, Part 2: %d\n", axis, all)
		}
		run(want)
	}
	random := rand.New(rand.NewSource(42))
	for _, side := range []int{63, 64, 65, 127, 128, 129} {
		var data strings.Builder
		for r := 0; r < side; r++ {
			for c := 0; c < side+2; c++ {
				if random.Intn(3) == 0 {
					data.WriteByte('#')
				} else {
					data.WriteByte('.')
				}
			}
			data.WriteByte('\n')
		}
		put("ex1.txt", data.String())
		put("input.txt", "##\n##\n")
		lines, err := parseGrid([]byte(data.String()))
		if err != nil {
			t.Fatal(err)
		}
		axis, all := referenceSquares(lines)
		run(fmt.Sprintf("Part 1: %d, Part 2: %d\nPart 1: 1, Part 2: 1\n", axis, all))
	}
	// Exercise the capacity boundary and reuse its workspace with new strides.
	const side = 512
	put("ex1.txt", strings.Repeat(strings.Repeat("#", side)+"\r\n", side))
	put("input.txt", "##\n##\n")
	run(fmt.Sprintf("Part 1: %d, Part 2: %d\nPart 1: 1, Part 2: 1\n",
		side*(side-1)*(2*side-1)/6, side*side*(side*side-1)/12))

	for _, name := range []string{"ex1.txt", "input.txt"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		put(name, string(data))
	}
	run("Part 1: 91, Part 2: 196\nPart 1: 352, Part 2: 1794\n")

	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary)
	cmd.Dir, cmd.Stdout = dir, full
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err = cmd.Run()
	full.Close()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || !strings.Contains(stderr.String(), "write failed") {
		t.Fatalf("stdout failure: error %v, stderr %q", err, stderr.String())
	}

	for _, test := range []struct {
		name, data, message string
	}{
		{"ragged", "##\n#", "ragged"},
		{"wide", strings.Repeat("#", 513), "dimensions"},
		{"tall", strings.Repeat("#\n", 513), "dimensions"},
		{"oversize", strings.Repeat("#", 512*514+1), "exceeds"},
		{"missing", "", "open failed"},
		{"directory", "", "read failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			failureDir := t.TempDir()
			name := filepath.Join(failureDir, "ex1.txt")
			switch test.name {
			case "missing":
			case "directory":
				if err := os.Mkdir(name, 0700); err != nil {
					t.Fatal(err)
				}
			default:
				if err := os.WriteFile(name, []byte(test.data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(binary)
			cmd.Dir = failureDir
			out, err := cmd.CombinedOutput()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || !bytes.Contains(out, []byte(test.message)) {
				t.Fatalf("error %v, output %q; want deliberate failure containing %q", err, out, test.message)
			}
		})
	}
}
