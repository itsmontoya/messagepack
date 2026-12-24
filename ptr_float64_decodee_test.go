package messagepack

type ptrFloat64Decodee float64

// DecodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrFloat64Decodee) DecodeMessagePack(r Reader) (err error) {
	var v float64
	v, err = r.DecodeFloat64()
	*p = ptrFloat64Decodee(v)
	return err
}
