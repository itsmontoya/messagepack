package messagepack

import "io"

// hotPathStreamReader hides *bytes.Reader behind a plain io.Reader.
type hotPathStreamReader struct {
	data   []byte
	offset int
}

// Read advances through the fixture without exposing a seek method.
func (r *hotPathStreamReader) Read(dst []byte) (n int, err error) {
	if r.offset >= len(r.data) {
		return 0, io.EOF
	}

	n = copy(dst, r.data[r.offset:])
	r.offset += n
	return n, nil
}

func (r *hotPathStreamReader) reset() {
	r.offset = 0
}
