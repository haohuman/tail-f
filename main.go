package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

// version is replaced with the release tag in published binaries.
var version = "0.1.1"

const usageText = `tail-f — follow the newest file matching a pattern

Usage:
  tail-f [options] <pattern>
  tail-f [options] <file>...

tail-f watches files matched by a glob and prints new lines from whichever
file was modified most recently. When a newer match appears, it switches to
that file. An unquoted glob may be expanded by the shell into filenames;
those names are turned back into one pattern. Quote the pattern when only
one file currently matches, so later files are still included.

Options:
  -n, -lines N        lines to print from the end when switching (default 0)
  -i, -interval DUR   how often to look for a newer file (default 1s)
  -from-start         print the current file, then follow
  -q, -quiet          suppress status messages
  -version            print version and exit

Examples:
  tail-f 'success_*.log'
  tail-f success_*.log
  tail-f -n 50 -i 5s /var/log/app/success_*.log
  tail-f -from-start 'logs/*.log'
`

func main() {
	opt, err := parseArgs(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(os.Stdout, usageText)
			os.Exit(0)
		}
		fmt.Fprintf(os.Stderr, "tail-f: %v\n\n%s", err, usageText)
		os.Exit(2)
	}
	if opt.Version {
		fmt.Printf("tail-f %s\n", version)
		os.Exit(0)
	}
	if opt.Inferred && !opt.Quiet {
		fmt.Fprintf(os.Stderr, "using pattern %s\n", opt.Pattern)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := Run(ctx, opt); err != nil {
		fmt.Fprintf(os.Stderr, "tail-f: %v\n", err)
		os.Exit(1)
	}
}

func parseArgs(args []string) (Options, error) {
	fs := flag.NewFlagSet("tail-f", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}

	var (
		lines       int
		interval    time.Duration
		fromStart   bool
		quiet       bool
		showVersion bool
	)
	fs.IntVar(&lines, "n", 0, "lines to print from the end when switching")
	fs.IntVar(&lines, "lines", 0, "lines to print from the end when switching")
	fs.DurationVar(&interval, "i", time.Second, "how often to look for a newer file")
	fs.DurationVar(&interval, "interval", time.Second, "how often to look for a newer file")
	fs.BoolVar(&fromStart, "from-start", false, "print the current file, then follow")
	fs.BoolVar(&quiet, "q", false, "suppress status messages")
	fs.BoolVar(&quiet, "quiet", false, "suppress status messages")
	fs.BoolVar(&showVersion, "version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		return Options{}, err
	}
	if showVersion {
		return Options{Version: true}, nil
	}
	if fs.NArg() == 0 {
		return Options{}, errors.New("a pattern or file list is required")
	}
	if lines < 0 {
		return Options{}, errors.New("-n must be zero or positive")
	}
	if fromStart && lines > 0 {
		return Options{}, errors.New("-n and -from-start cannot be used together")
	}
	if interval <= 0 {
		return Options{}, errors.New("-i must be positive")
	}
	pattern, inferred, err := patternFromNames(fs.Args())
	if err != nil {
		return Options{}, err
	}
	if _, err := filepath.Glob(pattern); err != nil {
		return Options{}, fmt.Errorf("pattern: %w", err)
	}
	return Options{
		Pattern:   pattern,
		Interval:  interval,
		Lines:     lines,
		FromStart: fromStart,
		Quiet:     quiet,
		Inferred:  inferred,
	}, nil
}
