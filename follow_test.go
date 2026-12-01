package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type safeBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *safeBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *safeBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func waitFor(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

func testOptions(pattern string, out, errBuf *safeBuf) Options {
	return Options{
		Pattern:      pattern,
		Interval:     20 * time.Millisecond,
		ReadInterval: 20 * time.Millisecond,
		Stdout:       out,
		Stderr:       errBuf,
	}
}

func startRun(t *testing.T, opt Options) (context.CancelFunc, <-chan error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, opt)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("Run: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Errorf("Run did not return after cancel")
		}
	})
	return cancel, done
}

func TestRunFollowsNewDataAndSwitches(t *testing.T) {
	dir := t.TempDir()
	pattern := filepath.Join(dir, "success_*.log")
	first := filepath.Join(dir, "success_1.log")
	if err := os.WriteFile(first, []byte("old-line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Minute)
	if err := os.Chtimes(first, past, past); err != nil {
		t.Fatal(err)
	}

	var out, errBuf safeBuf
	opt := testOptions(pattern, &out, &errBuf)
	cancel, _ := startRun(t, opt)
	defer cancel()

	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(errBuf.String(), first)
	})
	appendLog(t, first, "live-1\n")
	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(out.String(), "live-1\n")
	})
	if strings.Contains(out.String(), "old-line\n") {
		t.Fatalf("existing lines were printed: %q", out.String())
	}

	second := filepath.Join(dir, "success_2.log")
	if err := os.WriteFile(second, []byte("initial-2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(errBuf.String(), second)
	})
	if strings.Contains(out.String(), "initial-2\n") {
		t.Fatalf("new file history was printed: %q", out.String())
	}
	appendLog(t, second, "live-2\n")
	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(out.String(), "live-2\n")
	})
}

func TestRunPrintsLastLinesOnSwitch(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	if err := os.WriteFile(path, []byte("a\nb\nc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf safeBuf
	opt := testOptions(filepath.Join(dir, "*.log"), &out, &errBuf)
	opt.Lines = 2
	cancel, _ := startRun(t, opt)
	defer cancel()

	waitFor(t, 3*time.Second, func() bool {
		return out.String() == "b\nc\n"
	})
}

func TestRunFromStartThenFollow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	if err := os.WriteFile(path, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf safeBuf
	opt := testOptions(filepath.Join(dir, "*.log"), &out, &errBuf)
	opt.FromStart = true
	cancel, _ := startRun(t, opt)
	defer cancel()

	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(out.String(), "hello\n")
	})
	appendLog(t, path, "more\n")
	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(out.String(), "more\n")
	})
}

func TestRunWaitsForFirstFile(t *testing.T) {
	dir := t.TempDir()
	pattern := filepath.Join(dir, "success_*.log")
	var out, errBuf safeBuf
	cancel, _ := startRun(t, testOptions(pattern, &out, &errBuf))
	defer cancel()

	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(errBuf.String(), "waiting for files matching")
	})
	path := filepath.Join(dir, "success_1.log")
	if err := os.WriteFile(path, []byte("later\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(errBuf.String(), "following") && strings.Contains(errBuf.String(), path)
	})
	appendLog(t, path, "arrived\n")
	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(errBuf.String(), path) && strings.Contains(out.String(), "arrived\n")
	})
	if strings.Contains(out.String(), "later\n") {
		t.Fatalf("file contents from before follow were printed: %q", out.String())
	}
}

func appendLog(t *testing.T, path, text string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(text); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRunSwitchesWhenFileIsReplaced(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	if err := os.WriteFile(path, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf safeBuf
	cancel, _ := startRun(t, testOptions(filepath.Join(dir, "*.log"), &out, &errBuf))
	defer cancel()

	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(errBuf.String(), path)
	})
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("fresh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 3*time.Second, func() bool {
		return strings.Count(errBuf.String(), "following") >= 2
	})
	appendLog(t, path, "after\n")
	waitFor(t, 3*time.Second, func() bool {
		return strings.Contains(out.String(), "after\n")
	})
	if strings.Contains(out.String(), "old\n") || strings.Contains(out.String(), "fresh\n") {
		t.Fatalf("replaced file history was printed: %q", out.String())
	}
}

func TestDrainAppendAndTruncate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.log")
	if err := os.WriteFile(path, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var errBuf safeBuf
	fl := &follower{path: path, file: file, offset: 6, stderr: &errBuf}

	extra, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := extra.WriteString("world\n"); err != nil {
		t.Fatal(err)
	}
	extra.Close()

	var out bytes.Buffer
	if err := fl.drain(&out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "world\n" {
		t.Fatalf("append: got %q", out.String())
	}

	if err := os.WriteFile(path, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := fl.drain(&out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "world\nx\n" {
		t.Fatalf("truncate: got %q", out.String())
	}
	if !strings.Contains(errBuf.String(), "truncated") {
		t.Fatalf("stderr = %q", errBuf.String())
	}
}
