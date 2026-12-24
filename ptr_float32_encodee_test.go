package messagepack

type ptrFloat32Encodee float32

// EncodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrFloat32Encodee) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeFloat32(float32(*p))
}
