package mock_botsfw

import (
	"testing"

	"github.com/bots-go-framework/bots-fw/botsfw"
	"github.com/bots-go-framework/bots-fw/mocks/internal/mocktest"
)

// Every mock exported by this package must be listed here.
func TestMocks(t *testing.T) {
	t.Run("BotContextProvider", func(t *testing.T) { mocktest.Verify[botsfw.BotContextProvider](t, NewMockBotContextProvider) })
	t.Run("BotHost", func(t *testing.T) { mocktest.Verify[botsfw.BotHost](t, NewMockBotHost) })
	t.Run("BotPlatform", func(t *testing.T) { mocktest.Verify[botsfw.BotPlatform](t, NewMockBotPlatform) })
	t.Run("BotProfile", func(t *testing.T) { mocktest.Verify[botsfw.BotProfile](t, NewMockBotProfile) })
	t.Run("WebhookAnalytics", func(t *testing.T) { mocktest.Verify[botsfw.WebhookAnalytics](t, NewMockWebhookAnalytics) })
	t.Run("WebhookContext", func(t *testing.T) { mocktest.Verify[botsfw.WebhookContext](t, NewMockWebhookContext) })
	t.Run("WebhookHandler", func(t *testing.T) { mocktest.Verify[botsfw.WebhookHandler](t, NewMockWebhookHandler) })
	t.Run("WebhookI18n", func(t *testing.T) { mocktest.Verify[botsfw.WebhookI18n](t, NewMockWebhookI18n) })
	t.Run("WebhookInputContext", func(t *testing.T) { mocktest.Verify[botsfw.WebhookInputContext](t, NewMockWebhookInputContext) })
	t.Run("WebhookMessaging", func(t *testing.T) { mocktest.Verify[botsfw.WebhookMessaging](t, NewMockWebhookMessaging) })
	t.Run("WebhookRequestContext", func(t *testing.T) { mocktest.Verify[botsfw.WebhookRequestContext](t, NewMockWebhookRequestContext) })
	t.Run("WebhookTelemetry", func(t *testing.T) { mocktest.Verify[botsfw.WebhookTelemetry](t, NewMockWebhookTelemetry) })
	t.Run("WebhookUserData", func(t *testing.T) { mocktest.Verify[botsfw.WebhookUserData](t, NewMockWebhookUserData) })
	t.Run("WebhookResponder", func(t *testing.T) { mocktest.Verify[botsfw.WebhookResponder](t, NewMockWebhookResponder) })
}
