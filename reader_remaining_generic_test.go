package messagepack

import (
	"io"
)

type readerRemainingGeneric struct {
	data []byte
}

func (r *readerRemainingGeneric) Read(dst []byte) (n int, err error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}

	n = copy(dst, r.data)
	return n, nil
}
