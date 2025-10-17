package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"sync"
	"unicode/utf8"
)

func rbg(i int) (int, int, int) {
	var f = 0.1
	return int(math.Sin(f*float64(i)+0)*127 + 128),
		int(math.Sin(f*float64(i)+2*math.Pi/3)*127 + 128),
		int(math.Sin(f*float64(i)+4*math.Pi/3)*127 + 128)
}

func fire(i int) (int, int, int) {
	// Red to yellow to white
	if i%3 == 0 {
		return 255, 0, 0 // red
	} else if i%3 == 1 {
		return 255, 165, 0 // orange
	}
	return 255, 255, 0 // yellow
}

func ocean(i int) (int, int, int) {
	// Cyan to blue to purple
	if i%3 == 0 {
		return 0, 255, 255 // cyan
	} else if i%3 == 1 {
		return 0, 0, 255 // blue
	}
	return 75, 0, 130 // indigo
}

func forest(i int) (int, int, int) {
	// Green shades
	if i%3 == 0 {
		return 0, 255, 0 // lime
	} else if i%3 == 1 {
		return 34, 139, 34 // forest green
	}
	return 0, 100, 0 // dark green
}

func sunset(i int) (int, int, int) {
	// Orange to pink to purple
	if i%3 == 0 {
		return 255, 140, 0 // dark orange
	} else if i%3 == 1 {
		return 255, 105, 180 // hot pink
	}
	return 186, 85, 211 // medium orchid
}

type rainbowWriter struct {
	dst      io.Writer
	colorIdx int
	colorMode string
	colorFunc func(int) (int, int, int)
}

func newRainbowWriter(w io.Writer, mode string) *rainbowWriter {
	var colorFunc func(int) (int, int, int)
	
	switch mode {
	case "fire":
		colorFunc = fire
	case "ocean":
		colorFunc = ocean
	case "forest":
		colorFunc = forest
	case "sunset":
		colorFunc = sunset
	default:
		colorFunc = rbg
	}
	
	return &rainbowWriter{dst: w, colorMode: mode, colorFunc: colorFunc}
}

func (w *rainbowWriter) stripANSI(data []byte) []byte {
	out := make([]byte, 0, len(data))
	i := 0
	for i < len(data) {
		if data[i] == 0x1b && i+1 < len(data) && data[i+1] == '[' {
			i += 2
			for i < len(data) && (data[i] < 0x40 || data[i] > 0x7e) {
				i++
			}
			if i < len(data) {
				i++
			}
		} else {
			out = append(out, data[i])
			i++
		}
	}
	return out
}

func (w *rainbowWriter) rainbowize(data []byte) []byte {
	out := make([]byte, 0, len(data)*20)
	colorIdx := w.colorIdx

	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		if r == utf8.RuneError && size == 1 {
			out = append(out, data[0])
			data = data[1:]
			continue
		}

		switch r {
		case '\n', '\r', '\t', ' ':
			out = append(out, data[:size]...)
		default:
			r, g, b := w.colorFunc(colorIdx)
			out = append(out, []byte(fmt.Sprintf("\033[38;2;%d;%d;%dm%s\033[0m", r, g, b, string(r)))...)
			colorIdx++
		}
		data = data[size:]
	}

	w.colorIdx = colorIdx
	return out
}

func (w *rainbowWriter) Write(p []byte) (int, error) {
	stripped := w.stripANSI(p)
	colored := w.rainbowize(stripped)
	_, err := w.dst.Write(colored)
	return len(p), err
}

func main() {
	colorMode := flag.String("c", "rbg", "Color mode: rbg, fire, ocean, forest, sunset")
	flag.Parse()
	
	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: gorainbow [-c colormode] <command> [args...]")
		fmt.Fprintln(os.Stderr, "color modes: rbg (default), fire, ocean, forest, sunset")
		os.Exit(2)
	}

	cmd := exec.Command(args[0], args[1:]...)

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

	rwOut := newRainbowWriter(os.Stdout, *colorMode)
	rwErr := newRainbowWriter(os.Stderr, *colorMode)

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