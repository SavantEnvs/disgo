package fuzzmodels

import (
	"encoding/json"

	"github.com/disgoorg/disgo/discord"
)

// Fuzz: first byte selects a REST response model (channels, commands, webhooks, integrations,
// permissions, applications), the rest is its JSON.
func Fuzz(data []byte) int {
	if len(data) < 1 {
		return -1
	}
	b := data[1:]
	switch data[0] % 10 {
	case 0:
		var v discord.UnmarshalChannel
		_ = json.Unmarshal(b, &v)
	case 1:
		var v discord.UnmarshalApplicationCommand
		_ = json.Unmarshal(b, &v)
	case 2:
		var v discord.UnmarshalApplicationCommandOption
		_ = json.Unmarshal(b, &v)
	case 3:
		var v discord.UnmarshalWebhook
		_ = json.Unmarshal(b, &v)
	case 4:
		var v discord.UnmarshalIntegration
		_ = json.Unmarshal(b, &v)
	case 5:
		var v discord.UnmarshalPermissionOverwrite
		_ = json.Unmarshal(b, &v)
	case 6:
		var v discord.Permissions
		_ = json.Unmarshal(b, &v)
	case 7:
		var v discord.Application
		_ = json.Unmarshal(b, &v)
	case 8:
		var v discord.AuditLog
		_ = json.Unmarshal(b, &v)
	default:
		var v discord.UnmarshalApplicationCommandPermission
		_ = json.Unmarshal(b, &v)
	}
	return 0
}
