package fuzzgatewayevent

import "github.com/disgoorg/disgo/gateway"

// Fuzz: first byte selects a gateway dispatch EventType, the rest is the JSON payload,
// fed to gateway.UnmarshalEventData (the typed decode of every dispatch event).
func Fuzz(data []byte) int {
	if len(data) < 1 {
		return -1
	}
	t := eventTypes[int(data[0])%len(eventTypes)]
	_, _ = gateway.UnmarshalEventData(data[1:], t)
	return 0
}
