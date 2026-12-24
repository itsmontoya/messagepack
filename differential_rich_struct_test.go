package messagepack

type differentialRichStruct struct {
	ID      int64
	Count   uint64
	Name    string
	Payload []byte
	Tags    []string
	Score   float32
	Ratio   float64
	Active  bool
	Nested  differentialNestedStruct
	OptID   *int64
	OptName *string
	OptVal  *float64
}
