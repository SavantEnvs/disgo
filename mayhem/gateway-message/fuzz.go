package fuzzgatewaymessage

import (
	"encoding/json"

	"github.com/disgoorg/disgo/gateway"
)

// Fuzz decodes a gateway opcode envelope (+ per-opcode data) as received from the Discord gateway.
func Fuzz(data []byte) int {
	var m gateway.Message
	_ = json.Unmarshal(data, &m)
	return 0
}
