package messagepack

type ptrBoolEncodee bool

// EncodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrBoolEncodee) EncodeMessagePack(w Writer) (err error) { return w.EncodeBool(bool(*p)) }
