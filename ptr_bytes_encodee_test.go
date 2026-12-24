package messagepack

type ptrBytesEncodee []byte

func (p *ptrBytesEncodee) EncodeMessagePack(w Writer) (err error) { return w.EncodeBytes(*p) }
