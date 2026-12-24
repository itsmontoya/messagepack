package messagepack

type differentialDomainStruct struct {
	ID      int64
	Name    string
	Payload []byte
	Score   float32
	Active  bool
}
