package botsfw

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/bots-go-framework/bots-fw-store/botsfwmodels"
	"github.com/bots-go-framework/bots-fw-store/botsfwstore"
	"github.com/bots-go-framework/bots-fw-store/botsfwstore/botsfwstoretest"
	"github.com/bots-go-framework/bots-fw/botinput"
	"github.com/strongo/analytics"
	"github.com/strongo/i18n"
)

var errLinking = errors.New("linking test error")

// linkingFixture is a valid context linked to a fake store. Tests break or
// change one thing of it before using the context.
type linkingFixture struct {
	*WebhookContextBase
	store        *botsfwstoretest.FakeStateStore
	input        *moreTestInputMessage
	profile      *linkingProfile
	fields       *linkingFieldsSetter
	chatLanguage string // Preferred language stored for the chat
	appUserID    string
}

type linkingProfile struct {
	BotProfile
	noUserData, noChatData bool
}

func (p *linkingProfile) NewPlatformUserData() botsfwmodels.PlatformUserData {
	if p.noUserData {
		return nil
	}
	return p.BotProfile.NewPlatformUserData()
}

func (p *linkingProfile) NewBotChatData() botsfwmodels.BotChatData {
	if p.noChatData {
		return nil
	}
	return p.BotProfile.NewBotChatData()
}

type linkingFieldsSetter struct {
	storeTestFieldsSetter
	userErr, chatErr error
}

func (s *linkingFieldsSetter) SetBotUserFields(data botsfwmodels.PlatformUserData, sender botinput.Sender, botID, botUserID, appUserID string) error {
	if s.userErr != nil {
		return s.userErr
	}
	return s.storeTestFieldsSetter.SetBotUserFields(data, sender, botID, botUserID, appUserID)
}

func (s *linkingFieldsSetter) SetBotChatFields(data botsfwmodels.BotChatData, chat botinput.Chat, botID, botUserID, appUserID string, accessGranted bool) error {
	if s.chatErr != nil {
		return s.chatErr
	}
	return s.storeTestFieldsSetter.SetBotChatFields(data, chat, botID, botUserID, appUserID, accessGranted)
}

func newLinkingFixture(t *testing.T) *linkingFixture {
	f := &linkingFixture{
		WebhookContextBase: newMoreTestWHCB(t),
		profile:            &linkingProfile{BotProfile: newTestProfile("linking")},
		fields:             &linkingFieldsSetter{},
		appUserID:          "app1",
	}
	f.input = f.WebhookContextBase.input.(*moreTestInputMessage)
	f.botContext.BotSettings.Profile = f.profile
	f.recordsFieldsSetter = f.fields
	f.whAnalytics = webhookAnalytics{whcb: f.WebhookContextBase}
	f.store = &botsfwstoretest.FakeStateStore{
		EnsureLinkedFunc: func(_ context.Context, request botsfwstore.LinkRequest) (linked botsfwstore.LinkedIdentity, err error) {
			linked.AppUser.ID = f.appUserID
			linked.PlatformUser.ID = request.Identity.BotUserID
			if linked.PlatformUser.Data, err = request.NewPlatformUserData(f.appUserID); err != nil {
				return
			}
			if request.NewChatData != nil {
				if linked.ChatData, err = request.NewChatData(f.appUserID, true); err != nil {
					return
				}
				linked.ChatData.SetPreferredLanguage(f.chatLanguage)
			}
			return
		},
	}
	f.WebhookContextBase.store = f.store
	return f
}

func panicText(call func()) (text string) {
	defer func() {
		if r := recover(); r != nil {
			text = fmt.Sprint(r)
		}
	}()
	call()
	return ""
}

func TestIdentityLinking_Failures(t *testing.T) {
	inChat := func(f *linkingFixture) { f.ChatData() }
	withoutChat := func(f *linkingFixture) { f.input.chatID = ""; f.AppUserID() }
	for name, tc := range map[string]struct {
		breakIt func(f *linkingFixture)
		call    func(f *linkingFixture)
		want    string
	}{
		"fields setter missing":    {func(f *linkingFixture) { f.recordsFieldsSetter = nil }, inChat, "recordsFieldsSetter == nil"},
		"no setter, no chat":       {func(f *linkingFixture) { f.recordsFieldsSetter = nil }, withoutChat, "recordsFieldsSetter == nil"},
		"invalid identity":         {func(f *linkingFixture) { f.botContext.BotSettings.Code = "" }, inChat, "invalid identity-link request: identity bot ID is required"},
		"nil platform-user data":   {func(f *linkingFixture) { f.profile.noUserData = true }, withoutChat, "bot profile returned nil platform-user data"},
		"nil chat data":            {func(f *linkingFixture) { f.profile.noChatData = true }, inChat, "bot profile returned nil chat data"},
		"platform-user fields":     {func(f *linkingFixture) { f.fields.userErr = errLinking }, withoutChat, "ensure linked bot identity: set platform-user fields: linking test error"},
		"chat fields":              {func(f *linkingFixture) { f.fields.chatErr = errLinking }, inChat, "ensure linked bot identity: set chat fields: linking test error"},
		"chat ID error, chat data": {func(f *linkingFixture) { f.breakChatID() }, inChat, "failed to call whcb.BotChatID(): linking test error"},
		"chat ID error, app user": {func(f *linkingFixture) {
			f.appUserID = ""
			f.ChatData() // Linked to no app user
			f.SetChatID("")
			f.breakChatID()
		}, func(f *linkingFixture) { f.AppUserID() }, "resolve bot chat before linking application user: linking test error"},
		"must have chat ID": {func(f *linkingFixture) { f.breakChatID() }, func(f *linkingFixture) { f.MustBotChatID() }, "linking test error"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newLinkingFixture(t)
			tc.breakIt(f)
			if got := panicText(func() { tc.call(f) }); !strings.Contains(got, tc.want) {
				t.Errorf("panic = %q, want it to contain %q", got, tc.want)
			}
		})
	}
}

func (f *linkingFixture) breakChatID() {
	f.input.chatID = ""
	f.getLocaleAndChatID = func() (string, string, error) { return "", "", errLinking }
}

func TestIdentityLinking_IsDoneOnce(t *testing.T) {
	f := newLinkingFixture(t)
	f.input.chatID = ""
	if got := f.AppUserID(); got != "app1" {
		t.Fatalf("AppUserID() = %q", got)
	}
	f.SetUser("", nil)
	f.store.EnsureLinkedFunc = nil // Any further call would panic
	if got := f.AppUserID(); got != "app1" {
		t.Errorf("AppUserID() = %q after it was reset, want the linked one", got)
	}
}

func TestChatData_StoreWithoutChat(t *testing.T) {
	f := newLinkingFixture(t)
	f.store.EnsureLinkedFunc = func(context.Context, botsfwstore.LinkRequest) (botsfwstore.LinkedIdentity, error) {
		return botsfwstore.LinkedIdentity{AppUser: botsfwstore.AppUser{ID: "app1"}}, nil
	}
	if chatData := f.ChatData(); chatData != nil {
		t.Errorf("ChatData() = %v, want an untyped nil", chatData)
	}
	if err := f.SaveBotChat(); err != nil {
		t.Errorf("SaveBotChat() without a chat = %v", err)
	}
	if got := f.AppUserID(); got != "app1" {
		t.Errorf("AppUserID() = %q", got)
	}
}

func TestLocale_FromChat(t *testing.T) {
	for language, want := range map[string]string{
		"en-US": "en-US", "xx-XX": "en-UK", // An unknown language is replaced by the locale of the bot
	} {
		t.Run(language, func(t *testing.T) {
			f := newLinkingFixture(t)
			f.botContext.BotSettings.Locale = i18n.LocaleEnUK
			f.chatLanguage = language
			if got := f.Locale().Code5; got != want {
				t.Errorf("Locale() = %q, want %q", got, want)
			}
		})
	}
}

type noLocalesAppContext struct{ testAppContext }

func (noLocalesAppContext) SupportedLocales() []i18n.Locale { return nil }

func TestSetLocale_NoSupportedLocales(t *testing.T) {
	f := newLinkingFixture(t)
	f.appContext = noLocalesAppContext{}
	if err := f.SetLocale("en-US"); err == nil || err.Error() != "supportedLocales is nil" {
		t.Errorf("SetLocale() = %v", err)
	}
}

func TestSaveBotChat_ChatIDError(t *testing.T) {
	f := newLinkingFixture(t)
	f.ChatData()
	f.SetChatID("")
	f.breakChatID()
	if err := f.SaveBotChat(); !errors.Is(err, errLinking) {
		t.Errorf("SaveBotChat() = %v, want %v", err, errLinking)
	}
}

func TestGetBotUser(t *testing.T) {
	t.Run("linked", func(t *testing.T) {
		f := newLinkingFixture(t)
		for range 2 { // Links first, then uses the linked identity
			if user, err := f.GetBotUser(); err != nil || user.ID != "user123" || user.Data == nil {
				t.Fatalf("GetBotUser() = %+v, %v", user, err)
			}
		}
	})
	t.Run("without chat", func(t *testing.T) {
		f := newLinkingFixture(t)
		f.input.chatID = ""
		f.store.PlatformUserFunc = func(_ context.Context, identity botsfwstore.Identity, _ func() botsfwmodels.PlatformUserData) (botsfwstore.PlatformUser, error) {
			if identity.BotUserID != "user123" || identity.ChatID != "" || identity.FirstName != "John" {
				t.Errorf("identity = %+v", identity)
			}
			return botsfwstore.PlatformUser{ID: "stored"}, errLinking
		}
		if user, err := f.GetBotUser(); user.ID != "stored" || !errors.Is(err, errLinking) {
			t.Errorf("GetBotUser() = %+v, %v", user, err)
		}
	})
}

func TestSetBotUserAccessGranted_Error(t *testing.T) {
	f := newLinkingFixture(t)
	f.store.SetPlatformUserAccessGrantedFunc = func(context.Context, botsfwstore.Identity, func() botsfwmodels.PlatformUserData, bool) (botsfwstore.PlatformUser, error) {
		return botsfwstore.PlatformUser{}, errLinking
	}
	if err := f.SetBotUserAccessGranted(true); !errors.Is(err, errLinking) {
		t.Errorf("SetBotUserAccessGranted() = %v", err)
	}
}

func TestAppUserData(t *testing.T) {
	type appUser struct{ botsfwmodels.AppUserData }
	stored := &appUser{}

	t.Run("is loaded once", func(t *testing.T) {
		f := newLinkingFixture(t)
		loads := 0
		f.store.AppUserFunc = func(_ context.Context, botID, appUserID string) (botsfwstore.AppUser, error) {
			loads++
			if botID != "testbot" || appUserID != "app1" {
				t.Errorf("AppUser(%q, %q)", botID, appUserID)
			}
			return botsfwstore.AppUser{ID: appUserID, Data: stored}, nil
		}
		for range 2 {
			if data, err := f.GetAppUser(); err != nil || data != botsfwmodels.AppUserData(stored) {
				t.Fatalf("GetAppUser() = %v, %v", data, err)
			}
		}
		if loads != 1 {
			t.Errorf("loaded %d times, want 1", loads)
		}
	})
	t.Run("store error", func(t *testing.T) {
		f := newLinkingFixture(t)
		f.store.AppUserFunc = func(context.Context, string, string) (botsfwstore.AppUser, error) {
			return botsfwstore.AppUser{}, errLinking
		}
		if _, err := f.AppUserData(); !errors.Is(err, errLinking) {
			t.Errorf("AppUserData() = %v", err)
		}
	})
	t.Run("not linked", func(t *testing.T) {
		f := newLinkingFixture(t)
		f.appUserID = ""
		if _, err := f.AppUserData(); !errors.Is(err, botsfwstore.ErrNotFound) {
			t.Errorf("AppUserData() = %v, want %v", err, botsfwstore.ErrNotFound)
		}
	})
}

// chatlessCallback is a callback query of a platform that does not tell the chat.
type chatlessCallback struct {
	*moreTestInputMessage
	data string
}

func (c chatlessCallback) BotChatID() (string, error)   { return "", nil }
func (c chatlessCallback) GetData() string              { return c.data }
func (c chatlessCallback) GetID() string                { return "cb1" }
func (c chatlessCallback) GetFrom() botinput.Sender     { return nil }
func (c chatlessCallback) GetMessage() botinput.Message { return nil }

type failingChatIDInput struct{ *moreTestInputMessage }

func (failingChatIDInput) BotChatID() (string, error) { return "", errLinking }

func TestBotChatID_Sources(t *testing.T) {
	callback := func(data string) func(*linkingFixture) {
		return func(f *linkingFixture) { f.WebhookContextBase.input = chatlessCallback{f.input, data} }
	}
	for name, tc := range map[string]struct {
		change  func(f *linkingFixture)
		want    string
		wantErr string
	}{
		"input error":     {change: func(f *linkingFixture) { f.WebhookContextBase.input = failingChatIDInput{f.input} }, wantErr: "linking test error"},
		"locale resolver": {change: func(f *linkingFixture) { f.input.chatID = ""; f.setResolvedChatID("resolved") }, want: "resolved"},
		"nothing resolved": {change: func(f *linkingFixture) {
			f.input.chatID = ""
			f.setResolvedChatID("")
		}},
		"callback URL":             {change: callback("open?botChat=42&x=1"), want: "42"},
		"callback parameters":      {change: callback("x=1&botChat=42"), want: "42"},
		"callback without chat":    {change: callback("open?x=1")},
		"callback of invalid data": {change: callback("open?botChat=%zz"), wantErr: "invalid URL escape"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newLinkingFixture(t)
			tc.change(f)
			got, err := f.BotChatID()
			if got != tc.want || (err == nil) != (tc.wantErr == "") || err != nil && !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("BotChatID() = %q, %v; want %q, error %q", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func (f *linkingFixture) setResolvedChatID(chatID string) {
	f.getLocaleAndChatID = func() (string, string, error) { return "", chatID, nil }
}

type sentAnalytics struct{ messages []analytics.Message }

func (s *sentAnalytics) QueueMessage(_ context.Context, m analytics.Message) {
	s.messages = append(s.messages, m)
}

func TestAnalytics_EnqueueSetsUser(t *testing.T) {
	sender := &sentAnalytics{}
	analytics.AddSender(sender)
	f := newLinkingFixture(t)
	f.chatLanguage = "en-US"
	event := analytics.NewEvent("opened", "category", "action")
	f.Analytics().Enqueue(event)
	if len(sender.messages) != 1 || sender.messages[0] != analytics.Message(event) {
		t.Fatalf("sent %v, want the event", sender.messages)
	}
	if user := event.User(); user.GetUserID() != "app1" || user.GetUserLanguage() != "en-us" {
		t.Errorf("user = %+v", user)
	}
}

// resolvingFieldsSetter asks for the application user while it is being linked.
type resolvingFieldsSetter struct {
	storeTestFieldsSetter
	f         *linkingFixture
	appUserID *string
}

func (s resolvingFieldsSetter) SetBotUserFields(botsfwmodels.PlatformUserData, botinput.Sender, string, string, string) error {
	*s.appUserID = s.f.AppUserID()
	return nil
}

func TestAppUserID_WhileLinking(t *testing.T) {
	f := newLinkingFixture(t)
	duringLinking := "not called"
	f.recordsFieldsSetter = resolvingFieldsSetter{f: f, appUserID: &duringLinking}
	if got := f.AppUserID(); got != "app1" || duringLinking != "" {
		t.Errorf("AppUserID() = %q, while linking = %q; want app1 and an empty string", got, duringLinking)
	}
}

type localeTranslator struct{ testTranslator }

func (localeTranslator) Translate(key, locale string, _ ...any) string { return locale + ":" + key }

type translatingAppContext struct{ testAppContext }

func (translatingAppContext) GetTranslator(context.Context) i18n.Translator {
	return localeTranslator{}
}

func TestGetTranslator_UsesRequestedLocale(t *testing.T) {
	f := newLinkingFixture(t)
	f.appContext = translatingAppContext{}
	if got := f.GetTranslator("ru-RU").Translate("hi"); got != "ru-RU:hi" {
		t.Errorf("Translate() = %q", got)
	}
}

func TestNewWebhookContextBase_StoreAndTranslator(t *testing.T) {
	f := newLinkingFixture(t)
	args := CreateWebhookContextArgs{
		HttpRequest:  f.r,
		AppContext:   translatingAppContext{},
		BotContext:   BotContext{BotHost: testBotHost{}, BotSettings: f.botContext.BotSettings},
		WebhookInput: f.input,
	}
	create := func() (*WebhookContextBase, error) {
		return NewWebhookContextBase(args, testBotPlatformMore{}, f.fields, nil, nil)
	}
	if got := panicText(func() { _, _ = create() }); got != "args.Store == nil" {
		t.Errorf("panic = %q", got)
	}
	args.Store = f.store
	whcb, err := create()
	if err != nil {
		t.Fatal(err)
	}
	if err = whcb.SetLocale("en-US"); err != nil {
		t.Fatal(err)
	}
	if got := whcb.Translate("hi"); got != "en-US:hi" {
		t.Errorf("Translate() = %q, want it to use the current locale", got)
	}
}
