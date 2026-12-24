package messagepack

type ptrStringDecodee string

// DecodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrStringDecodee) DecodeMessagePack(r Reader) (err error) {
	var v string
	v, err = r.DecodeString()
	*p = ptrStringDecodee(v)
	return err
}
