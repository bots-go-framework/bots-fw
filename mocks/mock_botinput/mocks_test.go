package mock_botinput

import (
	"testing"

	"github.com/bots-go-framework/bots-fw/botinput"
	"github.com/bots-go-framework/bots-fw/mocks/internal/mocktest"
)

// Every mock exported by this package must be listed here.
func TestMocks(t *testing.T) {
	t.Run("Actor", func(t *testing.T) { mocktest.Verify[botinput.Actor](t, NewMockActor) })
	t.Run("Attachment", func(t *testing.T) { mocktest.Verify[botinput.Attachment](t, NewMockAttachment) })
	t.Run("AudioMessage", func(t *testing.T) { mocktest.Verify[botinput.AudioMessage](t, NewMockAudioMessage) })
	t.Run("CallbackQuery", func(t *testing.T) { mocktest.Verify[botinput.CallbackQuery](t, NewMockCallbackQuery) })
	t.Run("Chat", func(t *testing.T) { mocktest.Verify[botinput.Chat](t, NewMockChat) })
	t.Run("ChosenInlineResult", func(t *testing.T) { mocktest.Verify[botinput.ChosenInlineResult](t, NewMockChosenInlineResult) })
	t.Run("ContactMessage", func(t *testing.T) { mocktest.Verify[botinput.ContactMessage](t, NewMockContactMessage) })
	t.Run("ConversationStarted", func(t *testing.T) { mocktest.Verify[botinput.ConversationStarted](t, NewMockConversationStarted) })
	t.Run("Delivery", func(t *testing.T) { mocktest.Verify[botinput.Delivery](t, NewMockDelivery) })
	t.Run("Entry", func(t *testing.T) { mocktest.Verify[botinput.Entry](t, NewMockEntry) })
	t.Run("InlineQuery", func(t *testing.T) { mocktest.Verify[botinput.InlineQuery](t, NewMockInlineQuery) })
	t.Run("InputMessage", func(t *testing.T) { mocktest.Verify[botinput.InputMessage](t, NewMockInputMessage) })
	t.Run("LocationMessage", func(t *testing.T) { mocktest.Verify[botinput.LocationMessage](t, NewMockLocationMessage) })
	t.Run("Message", func(t *testing.T) { mocktest.Verify[botinput.Message](t, NewMockMessage) })
	t.Run("PhotoMessage", func(t *testing.T) { mocktest.Verify[botinput.PhotoMessage](t, NewMockPhotoMessage) })
	t.Run("Postback", func(t *testing.T) { mocktest.Verify[botinput.Postback](t, NewMockPostback) })
	t.Run("PreCheckoutQuery", func(t *testing.T) { mocktest.Verify[botinput.PreCheckoutQuery](t, NewMockPreCheckoutQuery) })
	t.Run("Recipient", func(t *testing.T) { mocktest.Verify[botinput.Recipient](t, NewMockRecipient) })
	t.Run("ReferralMessage", func(t *testing.T) { mocktest.Verify[botinput.ReferralMessage](t, NewMockReferralMessage) })
	t.Run("RefundedPayment", func(t *testing.T) { mocktest.Verify[botinput.RefundedPayment](t, NewMockRefundedPayment) })
	t.Run("Sender", func(t *testing.T) { mocktest.Verify[botinput.Sender](t, NewMockSender) })
	t.Run("SharedUserMessageItem", func(t *testing.T) { mocktest.Verify[botinput.SharedUserMessageItem](t, NewMockSharedUserMessageItem) })
	t.Run("SharedUsersMessage", func(t *testing.T) { mocktest.Verify[botinput.SharedUsersMessage](t, NewMockSharedUsersMessage) })
	t.Run("StickerMessage", func(t *testing.T) { mocktest.Verify[botinput.StickerMessage](t, NewMockStickerMessage) })
	t.Run("Subscribed", func(t *testing.T) { mocktest.Verify[botinput.Subscribed](t, NewMockSubscribed) })
	t.Run("SuccessfulPayment", func(t *testing.T) { mocktest.Verify[botinput.SuccessfulPayment](t, NewMockSuccessfulPayment) })
	t.Run("TextMessage", func(t *testing.T) { mocktest.Verify[botinput.TextMessage](t, NewMockTextMessage) })
	t.Run("Unsubscribed", func(t *testing.T) { mocktest.Verify[botinput.Unsubscribed](t, NewMockUnsubscribed) })
	t.Run("User", func(t *testing.T) { mocktest.Verify[botinput.User](t, NewMockUser) })
	t.Run("VoiceMessage", func(t *testing.T) { mocktest.Verify[botinput.VoiceMessage](t, NewMockVoiceMessage) })
	t.Run("LeftChatMembersMessage", func(t *testing.T) { mocktest.Verify[botinput.LeftChatMembersMessage](t, NewMockLeftChatMembersMessage) })
	t.Run("NewChatMembersMessage", func(t *testing.T) { mocktest.Verify[botinput.NewChatMembersMessage](t, NewMockNewChatMembersMessage) })
}
