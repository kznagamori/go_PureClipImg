package main

import (
	"bytes"
	"errors"
	"testing"
)

func TestRunChanged(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(nil, &stdout, &stderr, func() (bool, error) {
		return true, nil
	})

	if code != 0 {
		t.Fatalf("run() exit code = %d, want 0", code)
	}
	if got, want := stdout.String(), "clipboard image data normalized\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunNoImage(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(nil, &stdout, &stderr, func() (bool, error) {
		return false, nil
	})

	if code != 0 {
		t.Fatalf("run() exit code = %d, want 0", code)
	}
	if got, want := stdout.String(), "no image data found\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunError(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(nil, &stdout, &stderr, func() (bool, error) {
		return false, errReadImageData
	})

	if code != 1 {
		t.Fatalf("run() exit code = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if got, want := stderr.String(), "failed to read image data\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}

func TestRunUnexpectedArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"x"}, &stdout, &stderr, func() (bool, error) {
		return false, errors.New("must not be called")
	})

	if code != 1 {
		t.Fatalf("run() exit code = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if got, want := stderr.String(), "unexpected arguments\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}
