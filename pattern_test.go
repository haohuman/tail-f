package main

import (
	"path/filepath"
	"testing"
)

func TestPatternFromNames(t *testing.T) {
	pattern, inferred, err := patternFromNames([]string{
		"success_202612011709.log",
		"success_202612011710.log",
	})
	if err != nil {
		t.Fatal(err)
	}
	if pattern != "success_*.log" || !inferred {
		t.Fatalf("got %q inferred=%v", pattern, inferred)
	}
	for _, name := range []string{
		"success_202612011709.log",
		"success_202612011710.log",
		"success_202612011800.log",
	} {
		ok, err := filepath.Match(pattern, name)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("%s does not match %s", name, pattern)
		}
	}

	pattern, inferred, err = patternFromNames([]string{"success_*.log"})
	if err != nil {
		t.Fatal(err)
	}
	if pattern != "success_*.log" || inferred {
		t.Fatalf("single pattern: %q inferred=%v", pattern, inferred)
	}

	pattern, inferred, err = patternFromNames([]string{
		filepath.Join("log", "app.1"),
		filepath.Join("log", "app.2"),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("log", "app.*")
	if pattern != want || !inferred {
		t.Fatalf("got %q, want %q", pattern, want)
	}

	if _, _, err := patternFromNames([]string{"a/one.log", "b/two.log"}); err == nil {
		t.Fatal("expected different directories to fail")
	}
}

func TestWidenNames(t *testing.T) {
	cases := []struct {
		names []string
		want  string
	}{
		{names: []string{"success_a.log", "success_b.log"}, want: "success_*.log"},
		{names: []string{"log.1", "log.2"}, want: "log.*"},
		{names: []string{"2020.log", "2021.log"}, want: "*.log"},
		{names: []string{"a[1].log", "a[2].log"}, want: `a\[*].log`},
	}
	for _, tc := range cases {
		got := widenNames(tc.names)
		if got != tc.want {
			t.Fatalf("widen(%q) = %q, want %q", tc.names, got, tc.want)
		}
	}
}
