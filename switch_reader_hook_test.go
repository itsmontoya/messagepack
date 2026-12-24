package messagepack

import "io"

type switchReaderHook struct {
	next io.Reader
}

// DecodeMessagePack can switch inputs before consuming nil.
func (h *switchReaderHook) DecodeMessagePack(r Reader) (err error) {
	if h.next != nil {
		r.Reset(h.next)
	}

	return r.DecodeNil()
}
