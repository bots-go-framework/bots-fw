package mock_botsfwmodels

import (
	"testing"

	"github.com/bots-go-framework/bots-fw-store/botsfwmodels"
	"github.com/bots-go-framework/bots-fw/mocks/internal/mocktest"
)

// Every mock exported by this package must be listed here.
func TestMocks(t *testing.T) {
	t.Run("BotChatData", func(t *testing.T) { mocktest.Verify[botsfwmodels.BotChatData](t, NewMockBotChatData) })
}
