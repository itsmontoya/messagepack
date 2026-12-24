package messagepack

type ptrStringDecodee string

func (p *ptrStringDecodee) DecodeMessagePack(r Reader) (err error) {
	var v string
	v, err = r.DecodeString()
	*p = ptrStringDecodee(v)
	return err
}
