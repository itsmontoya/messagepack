package messagepack

type ptrChanDecodee chan int

func (p *ptrChanDecodee) DecodeMessagePack(_ Reader) (err error) { return ErrUnsupportedType }
