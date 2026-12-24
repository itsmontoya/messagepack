package messagepack

type safetyValMapHook map[string]int64

func (v safetyValMapHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("val-map-hook")
}
