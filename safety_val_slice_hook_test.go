package messagepack

type safetyValSliceHook []int64

func (v safetyValSliceHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("val-slice-hook")
}
