package messagepack

type ptrUintEncodee uint

func (p *ptrUintEncodee) EncodeMessagePack(w Writer) (err error) { return w.EncodeUint64(uint64(*p)) }
