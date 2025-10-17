package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"sync"
)

func rbg(i int) (int, int, int) {
	var f = 0.1
	return int(math.Sin(f*float64(i)+0)*127 + 128),
		int(math.Sin(f*float64(i)+2*math.Pi/3)*127 + 128),
		int(math.Sin(f*float64(i)+4*math.Pi/3)*127 + 128)
}

type rainbowWriter struct {
	dst      io.Writer
	seenANSI bool
	colorIdx int
	buffer   []byte
}

func newRainbowWriter(w io.Writer) *rainbowWriter {
	return &rainbowWriter{dst: w, buffer: make([]byte, 0)}
}

// hasANSI checks if buffer contains ANSI escape sequences
func (w *rainbowWriter) hasANSI(data []byte) bool {
	return bytes.IndexByte(data, 0x1b) >= 0
}

func (w *rainbowWriter) rainbowize(data []byte) []byte {
	out := make([]byte, 0, len(data)*20)
	colorIdx := w.colorIdx

	for _, b := range data {
		c := rune(b)
		if c == '\n' || c == '\r' || c == '\t' || c == ' ' {
			out = append(out, b)
		} else if b < 128 { // ASCII printable
			r, g, b := rbg(colorIdx)
			out = append(out, []byte(fmt.Sprintf("\033[38;2;%d;%d;%dm%c\033[0m", r, g, b, c))...)
			colorIdx++
		} else {
			out = append(out, b)
		}
	}

	w.colorIdx = colorIdx
	return out
}

func (w *rainbowWriter) Write(p []byte) (int, error) {
	if w.seenANSI {
		_, err := w.dst.Write(p)
		return len(p), err
	}

	// Check if output contains ANSI codes
	if w.hasANSI(p) {
		w.seenANSI = true
		_, err := w.dst.Write(p)
		return len(p), err
	}

	// Rainbowize the output
	colored := w.rainbowize(p)
	_, err := w.dst.Write(colored)
	return len(p), err
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: gorainbow <command> [args...]")
		os.Exit(2)
	}

	cmd := exec.Command(os.Args[1], os.Args[2:]...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdout pipe:", err)
		os.Exit(1)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stderr pipe:", err)
		os.Exit(1)
	}

	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "start:", err)
		os.Exit(1)
	}

	rwOut := newRainbowWriter(os.Stdout)
	rwErr := newRainbowWriter(os.Stderr)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		io.Copy(rwOut, stdout)
	}()

	go func() {
		defer wg.Done()
		io.Copy(rwErr, stderr)
	}()

	waitErr := cmd.Wait()
	wg.Wait()

	if waitErr != nil {
		if ee, ok := waitErr.(*exec.ExitError); ok {
			os.Exit(ee.ExitCode())
		}
		fmt.Fprintln(os.Stderr, waitErr)
		os.Exit(1)
		
	}
}