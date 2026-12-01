package main

import (
	"errors"
	"flag"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	opt, err := parseArgs([]string{"-n", "20", "-i", "5s", "-q", "success_*.log"})
	if err != nil {
		t.Fatal(err)
	}
	if opt.Pattern != "success_*.log" || opt.Lines != 20 || opt.Interval != 5*time.Second || !opt.Quiet {
		t.Fatalf("parsed %+v", opt)
	}

	opt, err = parseArgs([]string{"-version"})
	if err != nil {
		t.Fatal(err)
	}
	if !opt.Version {
		t.Fatal("expected version flag")
	}

	_, err = parseArgs([]string{"-h"})
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("help: %v", err)
	}

	if _, err := parseArgs(nil); err == nil {
		t.Fatal("expected missing pattern to fail")
	}
	if _, err := parseArgs([]string{"-n", "-1", "a.log"}); err == nil {
		t.Fatal("expected negative -n to fail")
	}
	if _, err := parseArgs([]string{"-n", "1", "-from-start", "a.log"}); err == nil {
		t.Fatal("expected conflicting flags to fail")
	}
	if _, err := parseArgs([]string{"-i", "0s", "a.log"}); err == nil {
		t.Fatal("expected zero interval to fail")
	}
	if _, err := parseArgs([]string{"["}); err == nil {
		t.Fatal("expected a bad glob to fail")
	}

	opt, err = parseArgs([]string{"success_202612011709.log", "success_202612011710.log"})
	if err != nil {
		t.Fatal(err)
	}
	if opt.Pattern != "success_*.log" || !opt.Inferred {
		t.Fatalf("expanded names: %+v", opt)
	}
}
