package mock_botmsg

import (
	"testing"

	"github.com/bots-go-framework/bots-fw/botmsg"
	"github.com/bots-go-framework/bots-fw/mocks/internal/mocktest"
)

// Every mock exported by this package must be listed here.
func TestMocks(t *testing.T) {
	t.Run("Attachment", func(t *testing.T) { mocktest.Verify[botmsg.Attachment](t, NewMockAttachment) })
}
