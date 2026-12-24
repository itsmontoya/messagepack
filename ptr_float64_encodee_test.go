package messagepack

type ptrFloat64Encodee float64

// EncodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrFloat64Encodee) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeFloat64(float64(*p))
}
