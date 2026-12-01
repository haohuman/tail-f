package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewestMatch(t *testing.T) {
	dir := t.TempDir()
	older := filepath.Join(dir, "success_1.log")
	newer := filepath.Join(dir, "success_2.log")
	if err := os.WriteFile(older, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newer, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(older, past, past); err != nil {
		t.Fatal(err)
	}
	dirMatch := filepath.Join(dir, "success_dir.log")
	if err := os.Mkdir(dirMatch, 0o755); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(dirMatch, future, future); err != nil {
		t.Fatal(err)
	}

	got, err := newestMatch(filepath.Join(dir, "success_*.log"), "")
	if err != nil {
		t.Fatal(err)
	}
	if got != newer {
		t.Fatalf("got %s, want %s", got, newer)
	}

	none, err := newestMatch(filepath.Join(dir, "missing_*.log"), "")
	if err != nil {
		t.Fatal(err)
	}
	if none != "" {
		t.Fatalf("expected no match, got %s", none)
	}
}

func TestNewestMatchPrefersCurrentOnTie(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "success_1.log")
	second := filepath.Join(dir, "success_2.log")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stamp := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(first, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(second, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	pattern := filepath.Join(dir, "success_*.log")

	got, err := newestMatch(pattern, first)
	if err != nil {
		t.Fatal(err)
	}
	if got != first {
		t.Fatalf("prefer current: got %s, want %s", got, first)
	}

	got, err = newestMatch(pattern, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != second {
		t.Fatalf("tie break: got %s, want %s", got, second)
	}
}
