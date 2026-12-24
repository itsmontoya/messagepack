package messagepack

import "bytes"

type coverageStringWriter struct {
	data       bytes.Buffer
	writes     int
	failCall   int
	accept     int
	err        error
	maxRequest int
}

// Write records accepted bytes and can fail on a selected call.
func (w *coverageStringWriter) Write(p []byte) (n int, err error) {
	return w.writeLen(len(p), func(limit int) { _, _ = w.data.Write(p[:limit]) })
}

// WriteString records accepted bytes and can fail on a selected call.
func (w *coverageStringWriter) WriteString(s string) (n int, err error) {
	return w.writeLen(len(s), func(limit int) { _, _ = w.data.WriteString(s[:limit]) })
}

func (w *coverageStringWriter) writeLen(length int, appendFn func(limit int)) (n int, err error) {
	w.writes++
	if length > w.maxRequest {
		w.maxRequest = length
	}

	if w.failCall > 0 && w.writes == w.failCall {
		var limit = w.accept
		if limit > length {
			limit = length
		}

		if limit > 0 {
			appendFn(limit)
		}

		if w.err != nil {
			return limit, w.err
		}

		return limit, nil
	}

	appendFn(length)
	return length, nil
}
