package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const defaultReadInterval = 200 * time.Millisecond

// Options configures a follow session. Zero Stdout and Stderr mean the process
// standard streams. ReadInterval is how often new bytes are read; values at or
// below zero use the default, and a shorter Interval wins.
type Options struct {
	Pattern      string
	Interval     time.Duration
	ReadInterval time.Duration
	Lines        int
	FromStart    bool
	Quiet        bool
	Version      bool
	Inferred     bool
	Stdout       io.Writer
	Stderr       io.Writer
}

type follower struct {
	path         string
	file         *os.File
	offset       int64
	snapshotSize int64
	lines        int
	fromStart    bool
	primed       bool
	quiet        bool
	stderr       io.Writer
}

func (fl *follower) Close() {
	if fl != nil && fl.file != nil {
		_ = fl.file.Close()
		fl.file = nil
	}
}

// replaced reports whether path now names a different file than the one open,
// including when the path has been removed.
func (fl *follower) replaced() (bool, error) {
	current, err := os.Stat(fl.path)
	if err != nil {
		if os.IsNotExist(err) {
			return true, nil
		}
		return false, err
	}
	openInfo, err := fl.file.Stat()
	if err != nil {
		return false, err
	}
	return !os.SameFile(openInfo, current), nil
}

// prime prints the historical lines selected by -n or -from-start.
// The read position stays at the file size captured when the file was opened,
// so bytes appended during priming are picked up by the next drain.
func (fl *follower) prime(w io.Writer) error {
	if fl.primed {
		return nil
	}
	fl.primed = true
	if fl.fromStart {
		if _, err := fl.file.Seek(0, io.SeekStart); err != nil {
			return err
		}
		copied, err := io.CopyN(w, fl.file, fl.snapshotSize)
		fl.offset = copied
		if err != nil && err != io.EOF {
			return err
		}
		return nil
	}
	if fl.lines > 0 {
		buf, err := readLastLines(fl.file, fl.snapshotSize, fl.lines)
		if err != nil {
			return err
		}
		if _, err := w.Write(buf); err != nil {
			return err
		}
	}
	fl.offset = fl.snapshotSize
	return nil
}

// drain writes bytes appended since offset. A shrink is treated as truncation
// and the file is followed again from the start.
func (fl *follower) drain(w io.Writer) error {
	info, err := fl.file.Stat()
	if err != nil {
		return err
	}
	size := info.Size()
	if size < fl.offset {
		if !fl.quiet && fl.stderr != nil {
			fmt.Fprintf(fl.stderr, "%s truncated %s\n", time.Now().Format("15:04:05"), fl.path)
		}
		fl.offset = 0
	}
	if size == fl.offset {
		return nil
	}
	if _, err := fl.file.Seek(fl.offset, io.SeekStart); err != nil {
		return err
	}
	n, err := io.Copy(w, io.LimitReader(fl.file, size-fl.offset))
	fl.offset += n
	return err
}

func openFollower(path string, opt Options) (*follower, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	stderr := opt.stderr()
	return &follower{
		path:         path,
		file:         file,
		snapshotSize: info.Size(),
		lines:        opt.Lines,
		fromStart:    opt.FromStart,
		quiet:        opt.Quiet,
		stderr:       stderr,
	}, nil
}

func (opt Options) readEvery() time.Duration {
	every := opt.ReadInterval
	if every <= 0 {
		every = defaultReadInterval
	}
	if opt.Interval > 0 && opt.Interval < every {
		return opt.Interval
	}
	return every
}

func (opt Options) stdout() io.Writer {
	if opt.Stdout != nil {
		return opt.Stdout
	}
	return os.Stdout
}

func (opt Options) stderr() io.Writer {
	if opt.Stderr != nil {
		return opt.Stderr
	}
	return os.Stderr
}

// Run follows the newest file matching opt.Pattern until ctx is cancelled.
func Run(ctx context.Context, opt Options) error {
	if opt.Interval <= 0 {
		return fmt.Errorf("interval must be positive")
	}
	if _, err := filepath.Glob(opt.Pattern); err != nil {
		return fmt.Errorf("pattern: %w", err)
	}

	var current *follower
	defer func() { current.Close() }()

	var lastScan time.Time
	var notedWait bool
	var failedPath string

	for {
		if ctx.Err() != nil {
			return nil
		}
		if lastScan.IsZero() || time.Since(lastScan) >= opt.Interval {
			lastScan = time.Now()
			prefer := ""
			if current != nil {
				prefer = current.path
			}
			next, err := newestMatch(opt.Pattern, prefer)
			if err != nil {
				return err
			}
			if next == "" {
				if current != nil {
					_ = current.drain(opt.stdout())
					current.Close()
					current = nil
				}
				if !notedWait && !opt.Quiet {
					fmt.Fprintf(opt.stderr(), "waiting for files matching %s\n", opt.Pattern)
					notedWait = true
				}
			} else {
				hop, err := retarget(opt, current, next)
				if err != nil {
					return err
				}
				if hop.changed {
					current = hop.file
					if hop.openErr != nil {
						if failedPath != next {
							fmt.Fprintf(opt.stderr(), "tail-f: %s: %v\n", next, hop.openErr)
							failedPath = next
						}
					} else {
						failedPath = ""
						notedWait = false
					}
				}
			}
		}
		if current != nil {
			if err := current.drain(opt.stdout()); err != nil {
				fmt.Fprintf(opt.stderr(), "tail-f: %s: %v\n", current.path, err)
				current.Close()
				current = nil
			}
		}
		if !wait(ctx, opt.readEvery()) {
			return nil
		}
	}
}

type retargetResult struct {
	file    *follower
	changed bool
	openErr error
}

// retarget keeps current when it still names the newest file. When a switch
// is required it closes current. Open failures come back as openErr with a
// nil file so the caller can retry on a later pass.
func retarget(opt Options, current *follower, next string) (retargetResult, error) {
	need := current == nil || current.path != next
	if !need {
		replaced, err := current.replaced()
		if err != nil {
			fmt.Fprintf(opt.stderr(), "tail-f: %s: %v\n", current.path, err)
			need = true
		} else {
			need = replaced
		}
	}
	if !need {
		return retargetResult{}, nil
	}
	if current != nil {
		_ = current.drain(opt.stdout())
		current.Close()
	}
	opened, err := openFollower(next, opt)
	if err != nil {
		return retargetResult{changed: true, openErr: err}, nil
	}
	if !opt.Quiet {
		fmt.Fprintf(opt.stderr(), "%s following %s\n", time.Now().Format("15:04:05"), next)
	}
	if err := opened.prime(opt.stdout()); err != nil {
		opened.Close()
		return retargetResult{}, err
	}
	return retargetResult{file: opened, changed: true}, nil
}

func wait(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
