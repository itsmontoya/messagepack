package messagepack

type ptrBoolEncodee bool

func (p *ptrBoolEncodee) EncodeMessagePack(w Writer) (err error) { return w.EncodeBool(bool(*p)) }
