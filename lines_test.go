package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLastNLines(t *testing.T) {
	cases := []struct {
		name string
		in   string
		n    int
		want string
	}{
		{name: "one of three", in: "a\nb\nc\n", n: 1, want: "c\n"},
		{name: "two of three", in: "a\nb\nc\n", n: 2, want: "b\nc\n"},
		{name: "all", in: "a\nb\nc\n", n: 3, want: "a\nb\nc\n"},
		{name: "more than exist", in: "a\nb\nc\n", n: 10, want: "a\nb\nc\n"},
		{name: "no trailing newline", in: "a\nb\nc", n: 1, want: "c"},
		{name: "two without trailing newline", in: "a\nb\nc", n: 2, want: "b\nc"},
		{name: "blank line", in: "a\n\nb\n", n: 2, want: "\nb\n"},
		{name: "single line", in: "only\n", n: 1, want: "only\n"},
		{name: "empty", in: "", n: 1, want: ""},
		{name: "zero", in: "a\n", n: 0, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := string(lastNLines([]byte(tc.in), tc.n))
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReadLastLinesAcrossChunk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.log")
	var body strings.Builder
	body.WriteString(strings.Repeat("x", 9000))
	body.WriteString("\n")
	body.WriteString("tail-line\n")
	if err := os.WriteFile(path, []byte(body.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	got, err := readLastLines(file, info.Size(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "tail-line\n" {
		t.Fatalf("got %q", got)
	}
}
