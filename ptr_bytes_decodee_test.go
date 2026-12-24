package messagepack

type ptrBytesDecodee []byte

// DecodeMessagePack exposes pointer hook dispatch for this named type.
func (p *ptrBytesDecodee) DecodeMessagePack(r Reader) (err error) {
	var v []byte
	v, err = r.DecodeBytes()
	*p = ptrBytesDecodee(v)
	return err
}
