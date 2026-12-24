package messagepack

import "io"

type coverageBoundaryReader struct {
	chunks []struct {
		data []byte
		err  error
	}
	index int
}

// Read returns the next chunk with its configured error.
func (r *coverageBoundaryReader) Read(dst []byte) (n int, err error) {
	if r.index >= len(r.chunks) {
		return 0, io.EOF
	}

	var ch = r.chunks[r.index]
	r.index++
	n = copy(dst, ch.data)
	return n, ch.err
}
