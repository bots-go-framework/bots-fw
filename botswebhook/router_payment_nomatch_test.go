package botswebhook

import (
	"testing"

	"github.com/bots-go-framework/bots-fw/botinput"
	"github.com/bots-go-framework/bots-fw/botmsg"
	"github.com/bots-go-framework/bots-fw/botsfw"
	"github.com/bots-go-framework/bots-fw/mocks/mock_botsfw"
	"go.uber.org/mock/gomock"
)

// Two payment commands registered, payload matches neither: Dispatch must not
// panic or pick an arbitrary command; it routes to HandleUnmatched.
func TestDispatch_PreCheckoutQuery_NoMatchAmongSeveral(t *testing.T) {
	ctrl := gomock.NewController(t)
	im := newMockIM(ctrl, botinput.TypePreCheckoutQuery)
	whc, responder, analytics, _ := setupDispatchWHC(ctrl, &preCheckoutQueryInput{MockInputMessage: im, payload: "unknown_cmd"})
	responder.EXPECT().SendMessage(gomock.Any(), gomock.Any(), gomock.Any()).Return(botsfw.OnMessageSentResponse{}, nil).AnyTimes()
	analytics.EXPECT().Enqueue(gomock.Any()).AnyTimes()

	called := false
	router := NewWebhookRouter(nil).(*webhooksRouter)
	router.RegisterCommands(
		botsfw.Command{Code: "pay_a", PreCheckoutQueryAction: func(botsfw.WebhookContext, botinput.PreCheckoutQuery) (botmsg.MessageFromBot, error) {
			called = true
			return botmsg.MessageFromBot{}, nil
		}},
		botsfw.Command{Code: "pay_b", PreCheckoutQueryAction: func(botsfw.WebhookContext, botinput.PreCheckoutQuery) (botmsg.MessageFromBot, error) {
			called = true
			return botmsg.MessageFromBot{}, nil
		}},
	)
	handler := mock_botsfw.NewMockWebhookHandler(ctrl)
	handler.EXPECT().HandleUnmatched(gomock.Any()).Return(botmsg.MessageFromBot{TextMessageFromBot: botmsg.TextMessageFromBot{Text: "unmatched"}}).Times(1)

	if err := router.Dispatch(handler, responder, whc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called {
		t.Fatal("no payment command must be invoked when none matches")
	}
}

func TestDispatch_SuccessfulPayment_NoMatchAmongSeveral(t *testing.T) {
	ctrl := gomock.NewController(t)
	im := newMockIM(ctrl, botinput.TypeSuccessfulPayment)
	whc, responder, analytics, _ := setupDispatchWHC(ctrl, &successfulPaymentInput{MockInputMessage: im, payload: "unknown_cmd"})
	responder.EXPECT().SendMessage(gomock.Any(), gomock.Any(), gomock.Any()).Return(botsfw.OnMessageSentResponse{}, nil).AnyTimes()
	analytics.EXPECT().Enqueue(gomock.Any()).AnyTimes()

	called := false
	router := NewWebhookRouter(nil).(*webhooksRouter)
	router.RegisterCommands(
		botsfw.Command{Code: "pay_a", SuccessfulPaymentAction: func(botsfw.WebhookContext, botinput.SuccessfulPayment) (botmsg.MessageFromBot, error) {
			called = true
			return botmsg.MessageFromBot{}, nil
		}},
		botsfw.Command{Code: "pay_b", SuccessfulPaymentAction: func(botsfw.WebhookContext, botinput.SuccessfulPayment) (botmsg.MessageFromBot, error) {
			called = true
			return botmsg.MessageFromBot{}, nil
		}},
	)
	handler := mock_botsfw.NewMockWebhookHandler(ctrl)
	handler.EXPECT().HandleUnmatched(gomock.Any()).Return(botmsg.MessageFromBot{TextMessageFromBot: botmsg.TextMessageFromBot{Text: "unmatched"}}).Times(1)

	if err := router.Dispatch(handler, responder, whc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called {
		t.Fatal("no payment command must be invoked when none matches")
	}
}
