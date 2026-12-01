package main

import (
	"errors"
	"path/filepath"
	"strings"
	"unicode"
)

// patternFromNames accepts either one glob or the filenames a shell produced
// by expanding a glob. Several names are folded back into one pattern, and a
// shared run of digits is widened so later rotated files still match.
func patternFromNames(paths []string) (pattern string, inferred bool, err error) {
	if len(paths) == 0 {
		return "", false, errors.New("a pattern or file list is required")
	}
	if len(paths) == 1 {
		return paths[0], false, nil
	}
	dir := filepath.Clean(filepath.Dir(paths[0]))
	bases := make([]string, len(paths))
	for i, path := range paths {
		if filepath.Clean(filepath.Dir(path)) != dir {
			return "", false, errors.New("files are in different directories")
		}
		bases[i] = filepath.Base(path)
	}
	pattern = widenNames(bases)
	if dir != "." {
		pattern = filepath.Join(dir, pattern)
	}
	return pattern, true, nil
}

func widenNames(names []string) string {
	prefix, suffix := commonEdges(names)
	prefix = strings.TrimRightFunc(prefix, unicode.IsDigit)
	suffix = strings.TrimLeftFunc(suffix, unicode.IsDigit)
	return escapeGlob(prefix) + "*" + escapeGlob(suffix)
}

func commonEdges(names []string) (string, string) {
	runes := make([][]rune, len(names))
	shortest := len([]rune(names[0]))
	for i, name := range names {
		runes[i] = []rune(name)
		if len(runes[i]) < shortest {
			shortest = len(runes[i])
		}
	}
	prefix := append([]rune(nil), runes[0]...)
	suffix := append([]rune(nil), runes[0]...)
	for _, name := range runes[1:] {
		n := 0
		for n < len(prefix) && n < len(name) && prefix[n] == name[n] {
			n++
		}
		prefix = prefix[:n]
		n = 0
		for n < len(suffix) && n < len(name) && suffix[len(suffix)-1-n] == name[len(name)-1-n] {
			n++
		}
		suffix = suffix[len(suffix)-n:]
	}
	for len(prefix)+len(suffix) > shortest {
		if len(prefix) >= len(suffix) && len(prefix) > 0 {
			prefix = prefix[:len(prefix)-1]
			continue
		}
		if len(suffix) > 0 {
			suffix = suffix[1:]
		}
	}
	return string(prefix), string(suffix)
}

func escapeGlob(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(`\*?[`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
