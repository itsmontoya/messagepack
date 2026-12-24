package messagepack

import (
	"bytes"
)

func newHotPathDomainRecord() (out hotPathDomainRecord) {
	return hotPathDomainRecord{
		ID:     1<<40 | 77,
		Delta:  -123456,
		Name:   "event.order.created",
		Score:  98.625,
		Active: true,
		Tags:   []string{"prod", "us-west", "v2", "billing"},
		Meta: hotPathDomainMeta{
			Source:  "checkout-service",
			Region:  "us-west-2",
			Version: 14,
		},
		Payload: bytes.Repeat([]byte{0x42}, 64),
	}
}

type hotPathDomainRecord struct {
	ID      uint64
	Delta   int64
	Name    string
	Score   float64
	Active  bool
	Tags    []string
	Meta    hotPathDomainMeta
	Payload []byte
}
