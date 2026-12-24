package messagepack

type ptrBytesDecodee []byte

func (p *ptrBytesDecodee) DecodeMessagePack(r Reader) (err error) {
	var v []byte
	v, err = r.DecodeBytes()
	*p = ptrBytesDecodee(v)
	return err
}
