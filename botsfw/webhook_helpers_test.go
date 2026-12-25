package botsfw_test

import (
	"errors"
	"testing"
	"time"

	"github.com/bots-go-framework/bots-fw-store/botsfwmodels"
	"github.com/bots-go-framework/bots-fw/botmsg"
	"github.com/bots-go-framework/bots-fw/botsfw"
	"github.com/bots-go-framework/bots-fw/botsfwtest"
	"github.com/strongo/i18n"
)

var errHelper = errors.New("helper test error")

// helperContext records the changes made by the functions taking a webhook context.
type helperContext struct {
	*botsfwtest.FakeWebhookContext
	noChat             bool
	saveErr, accessErr error
	saves              int
	userAccess         []bool
}

func (c *helperContext) ChatData() botsfwmodels.BotChatData {
	if c.noChat {
		return nil
	}
	return c.FakeWebhookContext.ChatData()
}

func (c *helperContext) SaveBotChat() error { c.saves++; return c.saveErr }
func (c *helperContext) SetBotUserAccessGranted(value bool) error {
	c.userAccess = append(c.userAccess, value)
	return c.accessErr
}

func TestSetAccessGranted(t *testing.T) {
	for _, tc := range []struct {
		name      string
		context   helperContext
		granted   bool // Access of the chat before the call
		wantErr   string
		wantSaves int
		wantUser  int
	}{
		{name: "granted", wantSaves: 1, wantUser: 1},
		{name: "already granted to chat", granted: true, wantUser: 1},
		{name: "no chat", context: helperContext{noChat: true}, wantUser: 1},
		{name: "chat is not saved", context: helperContext{saveErr: errHelper}, wantSaves: 1, wantErr: "failed to save bot botChat entity to db"},
		{name: "user is not saved", context: helperContext{accessErr: errHelper}, wantSaves: 1, wantUser: 1, wantErr: "failed to update platform-user access"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			whc := tc.context
			whc.FakeWebhookContext = botsfwtest.NewFakeWebhookContext()
			chatData := whc.FakeWebhookContext.ChatData()
			chatData.SetAccessGranted(tc.granted)
			started := time.Now()

			err := botsfw.SetAccessGranted(&whc, true)
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (!errors.Is(err, errHelper) || err.Error() != tc.wantErr+": "+errHelper.Error()) {
				t.Errorf("SetAccessGranted() = %v, want %q", err, tc.wantErr)
			}
			if whc.saves != tc.wantSaves || len(whc.userAccess) != tc.wantUser {
				t.Errorf("saves=%d user updates=%v, want %d and %d", whc.saves, whc.userAccess, tc.wantSaves, tc.wantUser)
			}
			if tc.wantSaves > 0 && (!chatData.IsAccessGranted() || chatData.Base().DtUpdated.Before(started)) {
				t.Errorf("chat: granted=%t, updated at %v", chatData.IsAccessGranted(), chatData.Base().DtUpdated)
			}
		})
	}
}

type acknowledgingContext struct {
	botsfw.WebhookContext
	text  string
	alert bool
}

func (c *acknowledgingContext) AcknowledgeCallbackQuery(text string, showAlert bool) error {
	c.text, c.alert = text, showAlert
	return errHelper
}
func (c *acknowledgingContext) WasCallbackQueryAcknowledged() bool { return c.text != "" }

func TestAcknowledgeCallbackQuery(t *testing.T) {
	for name, tc := range map[string]struct {
		whc  botsfw.WebhookContext
		want string
	}{
		"nil context":          {nil, "callback query acknowledgement is not supported: nil webhook context"},
		"unsupported platform": {botsfwtest.NewFakeWebhookContext(), `callback query acknowledgement is not supported for platform "fake"`},
	} {
		t.Run(name, func(t *testing.T) {
			err := botsfw.AcknowledgeCallbackQuery(tc.whc, "text", true)
			if !errors.Is(err, botsfw.ErrCallbackQueryAcknowledgementUnsupported) || err.Error() != tc.want {
				t.Errorf("AcknowledgeCallbackQuery() = %v, want %q", err, tc.want)
			}
			if botsfw.WasCallbackQueryAcknowledged(tc.whc) {
				t.Error("WasCallbackQueryAcknowledged() = true")
			}
		})
	}
	t.Run("supported platform", func(t *testing.T) {
		whc := &acknowledgingContext{}
		if botsfw.WasCallbackQueryAcknowledged(whc) {
			t.Error("acknowledged before the call")
		}
		if err := botsfw.AcknowledgeCallbackQuery(whc, "wait", true); !errors.Is(err, errHelper) {
			t.Errorf("error of the platform is lost: %v", err)
		}
		if whc.text != "wait" || !whc.alert || !botsfw.WasCallbackQueryAcknowledged(whc) {
			t.Errorf("text=%q alert=%t", whc.text, whc.alert)
		}
	})
}

func TestIgnoreCommand_SendsNothing(t *testing.T) {
	c, whc := botsfw.IgnoreCommand, botsfwtest.NewFakeWebhookContext()
	for name, call := range map[string]func() (botmsg.MessageFromBot, error){
		"Action":                   func() (botmsg.MessageFromBot, error) { return c.Action(whc) },
		"CallbackAction":           func() (botmsg.MessageFromBot, error) { return c.CallbackAction(whc, nil) },
		"TextAction":               func() (botmsg.MessageFromBot, error) { return c.TextAction(whc, "text") },
		"InlineQueryAction":        func() (botmsg.MessageFromBot, error) { return c.InlineQueryAction(whc, nil, nil) },
		"ChosenInlineResultAction": func() (botmsg.MessageFromBot, error) { return c.ChosenInlineResultAction(whc, nil, nil) },
	} {
		if m, err := call(); err != nil || m.Text != "" || m.BotMessage != nil {
			t.Errorf("%s() = %+v, %v; want nothing to send", name, m, err)
		}
	}
	if len(whc.SentMessages()) != 0 {
		t.Error("a message was sent directly")
	}
}

func TestCommandTitle(t *testing.T) {
	whc := translating{botsfwtest.NewFakeWebhookContext()}
	for want, command := range map[string]botsfw.Command{
		"translated TITLE_KEY": {Code: "c", Title: "TITLE_KEY"},
		"🔧":                    {Code: "c", Icon: "🔧"},
		"TITLE_KEY 🔧":          {Code: "c", Title: "TITLE_KEY", Icon: "🔧"},
		"c":                    {Code: "c"},
	} {
		if got := command.DefaultTitle(whc); got != want {
			t.Errorf("DefaultTitle() = %q, want %q", got, want)
		}
	}
}

type translating struct{ botsfw.WebhookContext }

func (translating) Translate(key string, _ ...any) string { return "translated " + key }

func TestNewBotProfile_NilOptionPanics(t *testing.T) {
	defer func() {
		if got := recover(); got != "nil bot profile option at index 0" {
			t.Errorf("panic = %v", got)
		}
	}()
	botsfw.NewBotProfile("p", nil,
		func() botsfwmodels.BotChatData { return nil }, func() botsfwmodels.PlatformUserData { return nil },
		i18n.LocaleEnUS, nil, botsfw.BotTranslations{}, nil)
}
