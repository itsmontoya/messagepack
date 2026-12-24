package messagepack

type ptrIntEncodee int

// EncodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrIntEncodee) EncodeMessagePack(w Writer) (err error) { return w.EncodeInt64(int64(*p)) }
