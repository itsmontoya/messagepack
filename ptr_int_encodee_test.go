package messagepack

type ptrIntEncodee int

func (p *ptrIntEncodee) EncodeMessagePack(w Writer) (err error) { return w.EncodeInt64(int64(*p)) }
