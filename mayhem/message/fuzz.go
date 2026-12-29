package fuzzmessage

import (
	"encoding/json"

	"github.com/disgoorg/disgo/discord"
)

// Fuzz: first byte selects the REST/gateway model, the rest is its JSON.
func Fuzz(data []byte) int {
	if len(data) < 1 {
		return -1
	}
	b := data[1:]
	switch data[0] % 5 {
	case 0:
		var v discord.Message
		_ = json.Unmarshal(b, &v)
	case 1:
		var v discord.PartialMessage
		_ = json.Unmarshal(b, &v)
	case 2:
		var v discord.UnmarshalComponent
		_ = json.Unmarshal(b, &v)
	case 3:
		var v discord.Embed
		_ = json.Unmarshal(b, &v)
	default:
		var v []discord.UnmarshalComponent
		_ = json.Unmarshal(b, &v)
	}
	return 0
}
