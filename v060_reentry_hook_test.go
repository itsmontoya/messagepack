package messagepack

import "bytes"

type v060ReentryHook struct {
	mode  string
	seen  bool
	value int64
}

// DecodeMessagePack can replace the input or change limits after one integer.
func (h *v060ReentryHook) DecodeMessagePack(r Reader) (err error) {
	if h.value, err = r.DecodeInt64(); err != nil {
		return err
	}

	h.seen = true
	switch h.mode {
	case "reset-buffer":
		r.Reset(bytes.NewBuffer([]byte{0xa1, 'B', 0x09}))
	case "limit-small":
		err = r.SetLimits(ReaderLimits{MaxPayloadBytes: 2})
	}

	return err
}
