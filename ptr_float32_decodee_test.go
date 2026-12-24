package messagepack

type ptrFloat32Decodee float32

// DecodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrFloat32Decodee) DecodeMessagePack(r Reader) (err error) {
	var v float32
	v, err = r.DecodeFloat32()
	*p = ptrFloat32Decodee(v)
	return err
}
