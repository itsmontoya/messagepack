package messagepack

type ptrStructDecodee struct{ V int }

// DecodeMessagePack consumes only the map header.
func (p *ptrStructDecodee) DecodeMessagePack(r Reader) (err error) {
	_, err = r.DecodeMapHeader()
	return err
}
