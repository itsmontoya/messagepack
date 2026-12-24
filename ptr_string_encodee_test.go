package messagepack

type ptrStringEncodee string

func (p *ptrStringEncodee) EncodeMessagePack(w Writer) (err error) { return w.EncodeString(string(*p)) }
