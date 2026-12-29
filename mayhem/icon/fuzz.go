package fuzzicon

import (
	"bytes"

	"github.com/disgoorg/disgo/discord"
)

// Fuzz sniffs the image type and builds the base64 data URI.
func Fuzz(data []byte) int {
	if i, err := discord.ParseIconRaw(data); err == nil {
		_ = i.String()
		_, _ = i.MarshalJSON()
	}
	_, _ = discord.ParseIcon(bytes.NewReader(data))
	return 0
}
