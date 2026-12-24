package messagepack

type resetDuringEncodeHook struct {
	fn func(w Writer) error
}

// EncodeMessagePack lets a fixture reset the active writer.
func (h resetDuringEncodeHook) EncodeMessagePack(w Writer) (err error) {
	return h.fn(w)
}
