package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

var (
	errOpenClipboard  = errors.New("failed to open clipboard")
	errReadImageData  = errors.New("failed to read image data")
	errWriteImageData = errors.New("failed to write image data")
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, normalizeClipboard))
}

func run(args []string, stdout io.Writer, stderr io.Writer, normalize func() (bool, error)) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "unexpected arguments")
		return 1
	}

	changed, err := normalize()
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		return 1
	}
	if !changed {
		fmt.Fprintln(stdout, "no image data found")
		return 0
	}

	fmt.Fprintln(stdout, "clipboard image data normalized")
	return 0
}
