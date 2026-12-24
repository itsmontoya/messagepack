package messagepack

type safetyFuncWriter func(p []byte) (n int, err error)

func (w safetyFuncWriter) Write(p []byte) (n int, err error) {
	return w(p)
}
