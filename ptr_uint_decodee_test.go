package messagepack

type ptrUintDecodee uint

func (p *ptrUintDecodee) DecodeMessagePack(r Reader) (err error) {
	var v uint64
	v, err = r.DecodeUint64()
	*p = ptrUintDecodee(v)
	return err
}
