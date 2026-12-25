package botswebhook

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/bots-go-framework/bots-fw-store/botsfwmodels"
	"github.com/bots-go-framework/bots-fw/botinput"
	"github.com/bots-go-framework/bots-fw/botmsg"
	"github.com/bots-go-framework/bots-fw/botsfw"
	"github.com/bots-go-framework/bots-fw/botsfwconst"
	"github.com/bots-go-framework/bots-fw/botsfwtest"
	"github.com/strongo/analytics"
	"github.com/strongo/logus"
	"go.uber.org/mock/gomock"
)

// stubContext is botsfwtest.FakeWebhookContext with the few things replaced
// that the router reacts to and the fake keeps fixed.
type stubContext struct {
	*botsfwtest.FakeWebhookContext
	input     botinput.InputMessage
	responder *stubResponder
	noChat    bool // e.g. a callback query on an inline message
	saveErr   error
	saved     int
	logs      *watchLogCapture
}

// newStubContext returns a context for the given input: a string is a text
// message, anything else must be an input message.
func newStubContext(input any) *stubContext {
	fake := botsfwtest.NewFakeWebhookContext()
	whc := &stubContext{FakeWebhookContext: fake, responder: &stubResponder{}, logs: &watchLogCapture{}}
	switch input := input.(type) {
	case string:
		botsfwtest.WithTextMessage(input)(fake)
		whc.input = fake.Input()
	default:
		whc.input = input.(botinput.InputMessage)
	}
	logus.AddLogEntryHandler(whc.logs)
	fake.SetContext(context.WithValue(context.Background(), watchLogCaptureKey{}, whc.logs))
	return whc
}

func callbackOf(data string) botinput.InputMessage {
	return botsfwtest.NewFakeWebhookContext(botsfwtest.WithCallbackQuery(data)).Input()
}

func (c *stubContext) Input() botinput.InputMessage       { return c.input }
func (c *stubContext) Responder() botsfw.WebhookResponder { return c.responder }
func (c *stubContext) ChatData() botsfwmodels.BotChatData {
	if c.noChat {
		return nil
	}
	return c.FakeWebhookContext.ChatData()
}
func (c *stubContext) SaveBotChat() error { c.saved++; return c.saveErr }

func (c *stubContext) dispatch(router botsfw.Router) error {
	return router.Dispatch(updateInboxTestHandler{}, c.responder, c)
}

func (c *stubContext) wantLog(t *testing.T, want string) {
	t.Helper()
	c.logs.mu.Lock()
	defer c.logs.mu.Unlock()
	if all := strings.Join(c.logs.messages, "\n"); !strings.Contains(all, want) {
		t.Errorf("log does not contain %q:\n%s", want, all)
	}
}

// stubResponder fails sends with the given errors, one per call, and refuses
// all of them if gateErr is set.
type stubResponder struct {
	botsfwtest.FakeResponder
	errs    []error
	gateErr error
}

func (r *stubResponder) SendMessage(ctx context.Context, m botmsg.MessageFromBot, channel botmsg.BotAPISendMessageChannel) (response botsfw.OnMessageSentResponse, err error) {
	if len(r.errs) > 0 {
		err, r.errs = r.errs[0], r.errs[1:]
	}
	_, _ = r.FakeResponder.SendMessage(ctx, m, channel)
	return response, err
}

func (r *stubResponder) CanSend(context.Context, botmsg.MessageFromBot) error { return r.gateErr }

func (r *stubResponder) texts() (texts []string) {
	for _, m := range r.Sent {
		if _, isAck := m.BotMessage.(botmsg.AnswerCallbackQuery); !isAck {
			texts = append(texts, m.Text)
		}
	}
	return
}

func (r *stubResponder) wantTexts(t *testing.T, want ...string) {
	t.Helper()
	if got := r.texts(); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("sent texts = %q, want %q", got, want)
	}
}

func replyAction(text string) botsfw.CommandAction {
	return func(whc botsfw.WebhookContext) (botmsg.MessageFromBot, error) { return whc.NewMessage(text), nil }
}

func matchAnything(botsfw.Command, botsfw.WebhookContext) bool { return true }

func TestDispatch_CallbackDataThatIsNotURL(t *testing.T) {
	for _, data := range []string{"", "%zz"} {
		t.Run("no match for "+data, func(t *testing.T) {
			whc := newStubContext(callbackOf(data))
			router := NewWebhookRouter(nil)
			router.RegisterCommands(botsfw.Command{Code: "settings", CallbackAction: dummyCallbackAction})
			if err := whc.dispatch(router); err != nil {
				t.Fatal(err)
			}
			whc.responder.wantTexts(t, botsfw.MessageTextBotDidNotUnderstandTheCommand)
		})
		t.Run("claimed by matcher "+data, func(t *testing.T) {
			whc := newStubContext(callbackOf(data))
			router := NewWebhookRouter(nil)
			router.RegisterCommands(botsfw.Command{
				Code: "settings", Matcher: matchAnything,
				CallbackAction: func(whc botsfw.WebhookContext, u *url.URL) (botmsg.MessageFromBot, error) {
					return whc.NewMessage("path=" + u.Path), nil
				},
			})
			if err := whc.dispatch(router); err != nil {
				t.Fatal(err)
			}
			whc.responder.wantTexts(t, "path=")
		})
	}
}

func TestDispatch_CallbackRunsGenericAction(t *testing.T) {
	whc := newStubContext(callbackOf("settings"))
	router := NewWebhookRouter(nil)
	router.RegisterCommands(botsfw.Command{
		Code: "settings", InputTypes: []botinput.Type{botinput.TypeCallbackQuery}, Action: replyAction("settings opened"),
	})
	if err := whc.dispatch(router); err != nil {
		t.Fatal(err)
	}
	whc.responder.wantTexts(t, "settings opened")
}

func TestDispatch_WithoutChat(t *testing.T) {
	const notUnderstood = botsfw.MessageTextBotDidNotUnderstandTheCommand
	location := &logInputLocation{logInputBase: &logInputBase{MockInputMessage: newMockIM(gomock.NewController(t), botinput.TypeLocation)}}
	for name, tc := range map[string]struct {
		input any
		want  string
	}{
		"callback changing language": {callbackOf("settings?l=ru"), "locale ru-RU"},
		"text":                       {"hello", notUnderstood},
		"location":                   {location, notUnderstood},
	} {
		t.Run(name, func(t *testing.T) {
			whc := newStubContext(tc.input)
			whc.noChat = true
			router := NewWebhookRouter(nil)
			router.RegisterCommands(botsfw.Command{
				Code: "settings", TextAction: dummyTextAction, LocationAction: dummyLocationAction,
				CallbackAction: func(whc botsfw.WebhookContext, _ *url.URL) (botmsg.MessageFromBot, error) {
					return whc.NewMessage("locale " + whc.Locale().Code5), nil
				},
			})
			if err := whc.dispatch(router); err != nil {
				t.Fatal(err)
			}
			whc.responder.wantTexts(t, tc.want)
		})
	}
}

func TestDispatch_LocationHandledByTextAction(t *testing.T) {
	whc := newStubContext(&logInputLocation{logInputBase: &logInputBase{MockInputMessage: newMockIM(gomock.NewController(t), botinput.TypeLocation)}})
	whc.ChatData().SetAwaitingReplyTo("where?step=1")
	router := NewWebhookRouter(nil)
	router.RegisterCommandsForInputType(botinput.TypeLocation, botsfw.Command{
		Code: "where",
		TextAction: func(whc botsfw.WebhookContext, text string) (botmsg.MessageFromBot, error) {
			return whc.NewMessage("text=" + text), nil
		},
	})
	if err := whc.dispatch(router); err != nil {
		t.Fatal(err)
	}
	whc.responder.wantTexts(t, "text=")
}

func TestDispatch_FallbackHandler(t *testing.T) {
	failure := func(botsfw.WebhookContext) (botmsg.MessageFromBot, error) {
		return botmsg.MessageFromBot{}, errors.New("fallback failed")
	}
	registerNone := func(router botsfw.Router) { router.RegisterCommandsForInputType(botinput.TypeText) }
	registerOther := func(router botsfw.Router) {
		router.RegisterCommands(botsfw.Command{Code: "other", TextAction: dummyTextAction})
	}
	for name, tc := range map[string]struct {
		register func(botsfw.Router)
		fallback botsfw.CommandAction
		want     string
	}{
		"empty registration":                 {registerNone, replyAction("fallback"), "fallback"},
		"error without commands is reported": {registerNone, failure, "fallback failed"},
		"error with commands is reported":    {registerOther, failure, "fallback failed"},
	} {
		t.Run(name, func(t *testing.T) {
			whc := newStubContext("hello")
			router := NewWebhookRouter(nil)
			tc.register(router)
			router.SetFallbackHandler(botinput.TypeText, tc.fallback)
			if err := whc.dispatch(router); err != nil {
				t.Fatalf("Dispatch() = %v, want nil as the user got the response", err)
			}
			if got := whc.responder.texts(); len(got) != 1 || !strings.Contains(got[0], tc.want) {
				t.Errorf("sent texts = %q, want one containing %q", got, tc.want)
			}
		})
	}
}

type groupText struct{ botinput.TextMessage }

type groupChat struct{ botinput.Chat }

func (groupChat) IsGroupChat() bool { return true }

func (m groupText) Chat() botinput.Chat { return groupChat{m.TextMessage.Chat()} }

func TestDispatch_UnmatchedText(t *testing.T) {
	router := NewWebhookRouter(nil)
	router.RegisterCommands(botsfw.Command{Code: "other", TextAction: dummyTextAction})

	t.Run("awaiting reply is shown", func(t *testing.T) {
		whc := newStubContext("hello")
		whc.ChatData().SetAwaitingReplyTo("unknown-step")
		if err := whc.dispatch(router); err != nil {
			t.Fatal(err)
		}
		whc.responder.wantTexts(t, botsfw.MessageTextBotDidNotUnderstandTheCommand+"\n\n<i>AwaitingReplyTo: unknown-step</i>")
	})
	t.Run("group chat is not disturbed", func(t *testing.T) {
		whc := newStubContext("hello")
		whc.input = groupText{whc.input.(botinput.TextMessage)}
		if err := whc.dispatch(router); err != nil {
			t.Fatal(err)
		}
		whc.responder.wantTexts(t)
	})
}

func TestDispatch_ChatDataSaveFailure(t *testing.T) {
	errSave := errors.New("db is down")
	router := NewWebhookRouter(nil)
	router.RegisterCommands(botsfw.Command{Code: "next", TextAction: func(whc botsfw.WebhookContext, _ string) (botmsg.MessageFromBot, error) {
		whc.ChatData().SetAwaitingReplyTo("step2")
		return whc.NewMessage("next step"), nil
	}})
	whc := newStubContext("/next")
	whc.saveErr = errSave
	whc.responder.errs = []error{errors.New("send 1 failed"), errors.New("send 2 failed")}
	if err := whc.dispatch(router); !errors.Is(err, errSave) {
		t.Fatalf("Dispatch() = %v, want %v", err, errSave)
	}
	if whc.saved != 1 {
		t.Errorf("SaveBotChat() called %d times, want 1", whc.saved)
	}
	for _, text := range whc.responder.texts() {
		if strings.Contains(text, "next step") {
			t.Error("the command response was sent though its state was not saved")
		}
	}
	whc.wantLog(t, "Failed to send error message to user: send 1 failed")
}

func TestLogInputDetails(t *testing.T) {
	t.Run("text with formatting verbs", func(t *testing.T) {
		whc := newStubContext("50%d off")
		whc.responder.errs = []error{errors.New("network is down")}
		logInputDetails(whc, false)
		whc.wantLog(t, "message text: [50%d off]")
		whc.wantLog(t, "Failed to send message: network is down")
	})
	t.Run("send is not permitted", func(t *testing.T) {
		whc := newStubContext("hi")
		whc.responder.gateErr = botsfw.ErrSendNotPermitted
		logInputDetails(whc, true)
		whc.wantLog(t, "Not reporting unknown input type to the user")
		whc.responder.wantTexts(t)
	})
}

func TestProcessCommandResponse_ErrorTextIsLoggedVerbatim(t *testing.T) {
	for _, message := range []string{"message is not modified", "message to edit not found", "other"} {
		t.Run(message, func(t *testing.T) {
			whc := newStubContext(callbackOf("next"))
			whc.responder.errs = []error{errors.New(message + " 100%d"), errors.New("no ack")}
			router := NewWebhookRouter(nil).(*webhooksRouter)
			router.processCommandResponse(nil, whc.responder, whc, whc.NewMessage("text"), nil)
			whc.wantLog(t, message+" 100%d")
			whc.wantLog(t, "Failed to acknowledge callback query: no ack")
		})
	}
}

func TestProcessCommandResponse_CallbackInputWithoutQuery(t *testing.T) {
	whc := newStubContext(newMockIM(gomock.NewController(t), botinput.TypeCallbackQuery))
	NewWebhookRouter(nil).(*webhooksRouter).processCommandResponse(nil, whc.responder, whc, whc.NewMessage("text"), nil)
	whc.wantLog(t, "does not implement botinput.CallbackQuery")
	whc.responder.wantTexts(t, "text")
}

func TestProcessCommandResponse_PageviewOfCommandIsKept(t *testing.T) {
	user := analytics.NewUserContext("u1")
	original := analytics.NewPageview("example.com", "/custom").SetTitle("Custom title")
	original.SetUserContext(user)
	original.Properties().Set("plan", "pro")

	whc := newStubContext("/plans")
	m := whc.NewMessage("plans")
	m.Analytics = original
	command := botsfw.Command{Code: "plans", Title: "Plans"}
	NewWebhookRouter(nil).(*webhooksRouter).processCommandResponse(&command, whc.responder, whc, m, nil)

	events := recordedAnalytics(whc)
	if len(events) != 1 {
		t.Fatalf("enqueued %d analytics messages, want 1", len(events))
	}
	pageview := events[0].(analytics.Pageview)
	if pageview.Host() != "fake" || pageview.Title() != "Custom title" || pageview.User() != user {
		t.Errorf("host=%q title=%q user=%v", pageview.Host(), pageview.Title(), pageview.User())
	}
	props := pageview.Properties()
	for key, want := range map[string]any{"plan": "pro", "bot": "testbot", "input_type": "TypeText"} {
		if props[key] != want {
			t.Errorf("property %s = %v, want %v", key, props[key], want)
		}
	}
}

func TestProcessCommandResponse_TitleOfCommandCompletesPageview(t *testing.T) {
	whc := newStubContext("/plans")
	m := whc.NewMessage("plans")
	m.Analytics = analytics.NewPageview("fake", "/custom")
	command := botsfw.Command{Code: "plans", Title: "Plans"}
	NewWebhookRouter(nil).(*webhooksRouter).processCommandResponse(&command, whc.responder, whc, m, nil)
	pageview := recordedAnalytics(whc)[0].(analytics.Pageview)
	if pageview.Path() != "/custom" || pageview.Title() != "Plans" {
		t.Errorf("path=%q title=%q", pageview.Path(), pageview.Title())
	}
}

func recordedAnalytics(whc botsfw.WebhookContext) []analytics.Message {
	return whc.Analytics().(interface{ Messages() []analytics.Message }).Messages()
}

func TestRegisterCommandsForInputType_SeveralInlineQueryCommandsPanic(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("two inline query commands registered at once must panic")
		}
	}()
	NewWebhookRouter(nil).RegisterCommandsForInputType(botinput.TypeInlineQuery,
		botsfw.Command{Code: "a", InlineQueryAction: dummyInlineQueryAction},
		botsfw.Command{Code: "b", InlineQueryAction: dummyInlineQueryAction})
}

func TestDispatch_PaymentWithUnusablePayloadAmongSeveralCommands(t *testing.T) {
	for _, tc := range paymentCases {
		t.Run(tc.name, func(t *testing.T) {
			whc := newStubContext(paymentInput(gomock.NewController(t), tc.inputType, "cmt_abc:1"))
			var called []string
			router := NewWebhookRouter(nil)
			router.RegisterCommands(paymentCommand(tc.inputType, "a", nil, &called), paymentCommand(tc.inputType, "b", nil, &called))
			if err := whc.dispatch(router); err != nil {
				t.Fatal(err)
			}
			if len(called) != 0 {
				t.Errorf("commands %v ran for a payload that matches none", called)
			}
			whc.wantLog(t, "UNMATCHED")
			whc.wantLog(t, "payload=[cmt_abc:1] currency=USD amount=1000")
		})
	}
}

func TestRegisterCommands_InputTypeWithoutSpecificAction(t *testing.T) {
	router := NewWebhookRouter(nil)
	router.RegisterCommands(botsfw.Command{Code: "voice", InputTypes: []botinput.Type{botinput.TypeVoice}, Action: dummyAction})
	if _, ok := router.RegisteredCommands()[botinput.TypeVoice]["voice"]; !ok {
		t.Error("command is not registered for voice messages")
	}
}

func TestProcessCommandResponseError_PlainFallbackFails(t *testing.T) {
	whc := newStubContext("hello")
	settings := whc.GetBotSettings()
	settings.Platform = botsfwconst.PlatformTelegram
	settings.UserErrorDetails.Disclosure = botsfw.UserErrorDetailsDisclosureExpandable
	whc.responder.errs = []error{
		newTelegramProviderError(t, "123:TOKEN", http.StatusBadRequest, "Bad Request: can't parse entities"),
		errors.New("offline"),
	}
	router := NewWebhookRouter(nil).(*webhooksRouter)
	if router.processCommandResponseError(whc, nil, whc.responder, errors.New("storage unavailable")) {
		t.Error("the error is claimed to be reported though both sends failed")
	}
	if got := len(whc.responder.Sent); got != 2 {
		t.Errorf("sent %d messages, want the HTML one and its plain fallback", got)
	}
	whc.wantLog(t, "Failed to report a plain-text fallback error to user")
}
