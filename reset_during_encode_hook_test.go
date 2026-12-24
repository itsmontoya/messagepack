package messagepack

type resetDuringEncodeHook struct {
	fn func(w Writer) error
}

func (h resetDuringEncodeHook) EncodeMessagePack(w Writer) (err error) {
	return h.fn(w)
}
