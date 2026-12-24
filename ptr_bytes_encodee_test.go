package messagepack

type ptrBytesEncodee []byte

// EncodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrBytesEncodee) EncodeMessagePack(w Writer) (err error) { return w.EncodeBytes(*p) }
