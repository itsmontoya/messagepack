package messagepack

func newLargeEncoderRecord() (out encoderBoundaryRecord) {
	var (
		bigSS  = make([]string, 20)
		bigSI  = make([]int, batchIntChunkElems+10)
		bigSI6 = make([]int64, batchIntChunkElems+10)
		bigSU6 = make([]uint64, batchIntChunkElems+10)
		bigSF6 = make([]float64, batchIntChunkElems+10)
		bigSB  = make([]bool, stageMaxSize+64)
	)

	for index := range bigSS {
		bigSS[index] = "item"
	}

	for index := range bigSI {
		bigSI[index] = index - 30
		bigSI6[index] = int64(index) - 30
		bigSU6[index] = uint64(index)
		bigSF6[index] = float64(index) * 0.5
	}

	for index := range bigSB {
		bigSB[index] = index%2 == 0
	}

	return encoderBoundaryRecord{SS: bigSS, SI: bigSI, SI6: bigSI6, SU6: bigSU6, SF6: bigSF6, SB: bigSB}
}

type encoderBoundaryRecord struct {
	Pad string
	U   uint64
	I   int64
	S   string
	B   bool
	F64 float64
	F32 float32
	By  []byte
	N   struct{ Z int }
	SS  []string
	SI  []int
	SI6 []int64
	SU6 []uint64
	SF6 []float64
	SB  []bool
}
