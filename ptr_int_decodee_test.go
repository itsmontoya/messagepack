package messagepack

type ptrIntDecodee int

// DecodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrIntDecodee) DecodeMessagePack(r Reader) (err error) {
	var v int64
	v, err = r.DecodeInt64()
	*p = ptrIntDecodee(v)
	return err
}
