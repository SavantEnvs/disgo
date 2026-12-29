package fuzzvoice

import (
	"bytes"
	"encoding/json"

	"github.com/disgoorg/disgo/voice"
)

// Fuzz: first byte picks the voice gateway text (JSON) or binary (DAVE) message decoder.
func Fuzz(data []byte) int {
	if len(data) < 1 {
		return -1
	}
	var m voice.GatewayMessage
	if data[0]&1 == 0 {
		_ = json.Unmarshal(data[1:], &m)
	} else {
		_ = m.UnmarshalBinary(bytes.NewReader(data[1:]))
	}
	return 0
}
