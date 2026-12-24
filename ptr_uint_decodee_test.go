package messagepack

type ptrUintDecodee uint

// DecodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrUintDecodee) DecodeMessagePack(r Reader) (err error) {
	var v uint64
	v, err = r.DecodeUint64()
	*p = ptrUintDecodee(v)
	return err
}
