package messagepack

type ptrFloat64Encodee float64

func (p *ptrFloat64Encodee) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeFloat64(float64(*p))
}
