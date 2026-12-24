package messagepack

type ptrStringEncodee string

// EncodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrStringEncodee) EncodeMessagePack(w Writer) (err error) { return w.EncodeString(string(*p)) }
