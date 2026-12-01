package main

import "io"

// readLastLines returns the last n lines inside the first size bytes of r.
// A trailing newline does not create an extra empty line, matching tail -n.
func readLastLines(r io.ReaderAt, size int64, n int) ([]byte, error) {
	if n <= 0 || size <= 0 {
		return nil, nil
	}
	const chunk = 8192
	var data []byte
	pos := size
	for {
		if pos == 0 || linesSatisfied(data, n) {
			return lastNLines(data, n), nil
		}
		sz := int64(chunk)
		if sz > pos {
			sz = pos
		}
		pos -= sz
		buf := make([]byte, sz)
		nread, err := r.ReadAt(buf, pos)
		if nread > 0 {
			data = append(buf[:nread], data...)
		}
		if err != nil && err != io.EOF {
			return nil, err
		}
		if nread == 0 {
			return lastNLines(data, n), nil
		}
	}
}

// linesSatisfied reports whether data contains enough newlines to know where
// the last n lines begin. When the snapshot ends in a newline, one extra
// newline is required so the line before the trailing break is counted.
func linesSatisfied(data []byte, n int) bool {
	if len(data) == 0 {
		return false
	}
	need := n
	if data[len(data)-1] == '\n' {
		need++
	}
	seen := 0
	for _, b := range data {
		if b == '\n' {
			seen++
			if seen >= need {
				return true
			}
		}
	}
	return false
}

func lastNLines(data []byte, n int) []byte {
	if n <= 0 || len(data) == 0 {
		return nil
	}
	end := len(data)
	if data[end-1] == '\n' {
		end--
	}
	seen := 0
	for i := end - 1; i >= 0; i-- {
		if data[i] == '\n' {
			seen++
			if seen == n {
				return data[i+1:]
			}
		}
	}
	return data
}
