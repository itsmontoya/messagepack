package messagepack

type ptrUintEncodee uint

// EncodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrUintEncodee) EncodeMessagePack(w Writer) (err error) { return w.EncodeUint64(uint64(*p)) }
