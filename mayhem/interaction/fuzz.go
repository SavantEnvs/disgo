package fuzzinteraction

import (
	"bytes"
	"context"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/http/httptest"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/httpserver"
)

// acceptAll stands in for ed25519 verification; Verify is only the signature check, the fuzzed
// surface is the request body that HandleInteraction decodes into a discord.Interaction.
type acceptAll struct{}

func (acceptAll) Verify(httpserver.PublicKey, []byte, []byte) bool { return true }
func (acceptAll) SignatureSize() int                                { return 64 }

var (
	sig     = hex.EncodeToString(make([]byte, 64))
	handler = httpserver.HandleInteraction(acceptAll{}, nil, slog.New(slog.DiscardHandler),
		func(_ context.Context, respond httpserver.RespondFunc, _ httpserver.EventInteractionCreate) {
			_ = respond(discord.InteractionResponse{Type: discord.InteractionResponseTypeAcknowledge})
		})
)

func Fuzz(data []byte) int {
	r := httptest.NewRequest(http.MethodPost, "/interactions", bytes.NewReader(data))
	r.Header.Set("X-Signature-Ed25519", sig)
	r.Header.Set("X-Signature-Timestamp", "0")
	handler(httptest.NewRecorder(), r)
	return 0
}
