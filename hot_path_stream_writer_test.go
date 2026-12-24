package messagepack

import "bytes"

// hotPathStreamWriter hides *bytes.Buffer behind a plain io.Writer.
type hotPathStreamWriter struct {
	buffer *bytes.Buffer
}

// Write appends bytes through the generic writer interface.
func (w *hotPathStreamWriter) Write(data []byte) (n int, err error) {
	return w.buffer.Write(data)
}

func (w *hotPathStreamWriter) reset() {
	w.buffer.Reset()
}
