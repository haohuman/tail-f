package main

import (
	"os"
	"path/filepath"
	"time"
)

// newestMatch returns the regular file matching pattern with the latest
// modification time. prefer is kept when it shares that latest time, so equal
// timestamps do not flap between files. An empty path means nothing matches.
func newestMatch(pattern, prefer string) (string, error) {
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return "", err
	}
	prefer = filepath.Clean(prefer)

	var bestPath string
	var bestTime time.Time
	preferOK := false
	var preferTime time.Time

	for _, match := range matches {
		info, err := os.Stat(match)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		match = filepath.Clean(match)
		mod := info.ModTime()
		if match == prefer {
			preferOK = true
			preferTime = mod
		}
		if bestPath == "" || mod.After(bestTime) || (mod.Equal(bestTime) && match > bestPath) {
			bestPath = match
			bestTime = mod
		}
	}
	if preferOK && !preferTime.Before(bestTime) {
		return prefer, nil
	}
	return bestPath, nil
}
