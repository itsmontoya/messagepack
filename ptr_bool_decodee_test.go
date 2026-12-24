package messagepack

type ptrBoolDecodee bool

func (p *ptrBoolDecodee) DecodeMessagePack(r Reader) (err error) {
	var v bool
	v, err = r.DecodeBool()
	*p = ptrBoolDecodee(v)
	return err
}
