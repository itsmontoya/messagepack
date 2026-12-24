package messagepack

type ptrStructDecodee struct{ V int }

func (p *ptrStructDecodee) DecodeMessagePack(r Reader) (err error) {
	_, err = r.DecodeMapHeader()
	return err
}
