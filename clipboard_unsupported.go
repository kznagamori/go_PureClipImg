//go:build !windows

package main

func normalizeClipboard() (bool, error) {
	return false, errOpenClipboard
}
