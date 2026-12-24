package messagepack

import (
	"io"
)

type switchReaderHook struct {
	next io.Reader
}

func (h *switchReaderHook) DecodeMessagePack(r Reader) (err error) {
	if h.next != nil {
		r.Reset(h.next)
	}

	return r.DecodeNil()
}
