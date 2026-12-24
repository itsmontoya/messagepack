package messagepack

type ptrChanDecodee chan int

// DecodeMessagePack rejects a channel through the hook path.
func (p *ptrChanDecodee) DecodeMessagePack(_ Reader) (err error) { return ErrUnsupportedType }
