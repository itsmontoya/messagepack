package messagepack

type ptrBoolDecodee bool

// DecodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrBoolDecodee) DecodeMessagePack(r Reader) (err error) {
	var v bool
	v, err = r.DecodeBool()
	*p = ptrBoolDecodee(v)
	return err
}
