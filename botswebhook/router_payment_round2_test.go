package botswebhook

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bots-go-framework/bots-fw/botinput"
	"github.com/bots-go-framework/bots-fw/botmsg"
	"github.com/bots-go-framework/bots-fw/botsfw"
	"github.com/bots-go-framework/bots-fw/mocks/mock_botinput"
	"github.com/bots-go-framework/bots-fw/mocks/mock_botsfw"
	"github.com/bots-go-framework/bots-fw/mocks/mock_botsfwmodels"
	"go.uber.org/mock/gomock"
)

type paymentCase struct {
	name      string
	inputType botinput.Type
	payload   string
}

var paymentCases = []paymentCase{
	{"pre_checkout", botinput.TypePreCheckoutQuery, "unknown_cmd"},
	{"successful_payment", botinput.TypeSuccessfulPayment, "unknown_cmd"},
	{"refunded_payment", botinput.TypeRefundedPayment, "unknown_cmd"},
}

func paymentInput(ctrl *gomock.Controller, typ botinput.Type, payload string) botinput.InputMessage {
	im := newMockIM(ctrl, typ)
	switch typ {
	case botinput.TypePreCheckoutQuery:
		return &preCheckoutQueryInput{MockInputMessage: im, payload: payload}
	case botinput.TypeRefundedPayment:
		// Only the methods of botinput.RefundedPayment must be visible to the router
		return struct {
			botinput.InputMessage
			botinput.RefundedPayment
		}{im, &successfulPaymentInput{MockInputMessage: im, payload: payload}}
	}
	return &successfulPaymentInput{MockInputMessage: im, payload: payload}
}

// paymentCommand builds a command for the given payment type that records calls.
func paymentCommand(typ botinput.Type, code string, matcher func(botsfw.Command, botsfw.WebhookContext) bool, called *[]string) botsfw.Command {
	c := botsfw.Command{Code: botsfw.CommandCode(code), Matcher: matcher}
	switch typ {
	case botinput.TypePreCheckoutQuery:
		c.PreCheckoutQueryAction = func(botsfw.WebhookContext, botinput.PreCheckoutQuery) (botmsg.MessageFromBot, error) {
			*called = append(*called, code)
			return botmsg.MessageFromBot{}, nil
		}
	case botinput.TypeRefundedPayment:
		c.RefundedPaymentAction = func(botsfw.WebhookContext, botinput.RefundedPayment) (botmsg.MessageFromBot, error) {
			*called = append(*called, code)
			return botmsg.MessageFromBot{}, nil
		}
	default:
		c.SuccessfulPaymentAction = func(botsfw.WebhookContext, botinput.SuccessfulPayment) (botmsg.MessageFromBot, error) {
			*called = append(*called, code)
			return botmsg.MessageFromBot{}, nil
		}
	}
	return c
}

// An empty HandleUnmatched (what Telegram returns) must not make the router send
// "did not understand" text: pre-checkout has no chat (NewTgMessage panics) and a
// payer must not be told so after paying.
func TestDispatch_Payment_NoMatch_EmptyHandleUnmatched_SendsNothing(t *testing.T) {
	for _, tc := range paymentCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			whc, responder, analytics, _ := setupDispatchWHC(ctrl, paymentInput(ctrl, tc.inputType, tc.payload))
			responder.EXPECT().SendMessage(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			analytics.EXPECT().Enqueue(gomock.Any()).AnyTimes()
			var called []string
			router := NewWebhookRouter(nil).(*webhooksRouter)
			router.RegisterCommands(paymentCommand(tc.inputType, "pay_a", nil, &called), paymentCommand(tc.inputType, "pay_b", nil, &called))
			handler := mock_botsfw.NewMockWebhookHandler(ctrl)
			handler.EXPECT().HandleUnmatched(gomock.Any()).Return(botmsg.MessageFromBot{}).Times(1)
			if err := router.Dispatch(handler, responder, whc); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(called) != 0 {
				t.Fatalf("no command must run, got %v", called)
			}
		})
	}
}

// A payment fallback handler that returns an error must not nil-deref matchedCommand.
func TestDispatch_Payment_NoMatch_FallbackHandlerError_NoPanic(t *testing.T) {
	for _, tc := range paymentCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			whc, responder, analytics, _ := setupDispatchWHC(ctrl, paymentInput(ctrl, tc.inputType, tc.payload))
			responder.EXPECT().SendMessage(gomock.Any(), gomock.Any(), gomock.Any()).Return(botsfw.OnMessageSentResponse{}, nil).AnyTimes()
			analytics.EXPECT().Enqueue(gomock.Any()).AnyTimes()
			var called []string
			router := NewWebhookRouter(nil).(*webhooksRouter)
			router.RegisterCommands(paymentCommand(tc.inputType, "pay_a", nil, &called), paymentCommand(tc.inputType, "pay_b", nil, &called))
			router.SetFallbackHandler(tc.inputType, func(botsfw.WebhookContext) (botmsg.MessageFromBot, error) {
				return botmsg.MessageFromBot{}, errors.New("boom")
			})
			handler := mock_botsfw.NewMockWebhookHandler(ctrl)
			_ = router.Dispatch(handler, responder, whc)
		})
	}
}

// A Matcher must be consulted before the payload is parsed as a URL:
// "cmt_abc:1" is not a valid URL ("first path segment cannot contain colon").
func TestDispatch_Payment_MatcherClaimsUnparsablePayload(t *testing.T) {
	for _, tc := range paymentCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			whc, responder, analytics, _ := setupDispatchWHC(ctrl, paymentInput(ctrl, tc.inputType, "cmt_abc:1"))
			responder.EXPECT().SendMessage(gomock.Any(), gomock.Any(), gomock.Any()).Return(botsfw.OnMessageSentResponse{}, nil).AnyTimes()
			analytics.EXPECT().Enqueue(gomock.Any()).AnyTimes()
			var called []string
			router := NewWebhookRouter(nil).(*webhooksRouter)
			router.RegisterCommands(
				paymentCommand(tc.inputType, "pay_a", func(botsfw.Command, botsfw.WebhookContext) bool { return false }, &called),
				paymentCommand(tc.inputType, "pay_b", func(botsfw.Command, botsfw.WebhookContext) bool { return true }, &called),
			)
			handler := mock_botsfw.NewMockWebhookHandler(ctrl)
			if err := router.Dispatch(handler, responder, whc); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(called) != 1 || called[0] != "pay_b" {
				t.Fatalf("expected pay_b to run, got %v", called)
			}
		})
	}
}

// With exactly one registered command, a non-matching payload still reaches it.
func TestDispatch_Payment_SingleCommand_NonMatchingPayload_Runs(t *testing.T) {
	for _, tc := range paymentCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			whc, responder, analytics, _ := setupDispatchWHC(ctrl, paymentInput(ctrl, tc.inputType, tc.payload))
			responder.EXPECT().SendMessage(gomock.Any(), gomock.Any(), gomock.Any()).Return(botsfw.OnMessageSentResponse{}, nil).AnyTimes()
			analytics.EXPECT().Enqueue(gomock.Any()).AnyTimes()
			var called []string
			router := NewWebhookRouter(nil).(*webhooksRouter)
			router.RegisterCommands(paymentCommand(tc.inputType, "only_cmd", nil, &called))
			handler := mock_botsfw.NewMockWebhookHandler(ctrl)
			if err := router.Dispatch(handler, responder, whc); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(called) != 1 || called[0] != "only_cmd" {
				t.Fatalf("expected only_cmd to run, got %v", called)
			}
		})
	}
}

func TestDispatch_LocationMessage_ActionOnlyCommandRuns(t *testing.T) {
	ctrl := gomock.NewController(t)
	locInput := mock_botinput.NewMockLocationMessage(ctrl)
	locInput.EXPECT().InputType().Return(botinput.TypeLocation).AnyTimes()
	locInput.EXPECT().LogRequest().AnyTimes()
	locInput.EXPECT().Chat().Return(nil).AnyTimes()
	locInput.EXPECT().GetSender().Return(nil).AnyTimes()
	locInput.EXPECT().GetRecipient().Return(nil).AnyTimes()
	locInput.EXPECT().GetTime().Return(time.Now()).AnyTimes()
	locInput.EXPECT().BotChatID().Return("chat1", nil).AnyTimes()
	locInput.EXPECT().MessageIntID().Return(0).AnyTimes()
	locInput.EXPECT().MessageStringID().Return("").AnyTimes()
	locInput.EXPECT().GetLatitude().Return(51.5074).AnyTimes()
	locInput.EXPECT().GetLongitude().Return(-0.1278).AnyTimes()

	whc := mock_botsfw.NewMockWebhookContext(ctrl)
	whc.EXPECT().Context().Return(context.Background()).AnyTimes()
	whc.EXPECT().Input().Return(locInput).AnyTimes()

	responder := mock_botsfw.NewMockWebhookResponder(ctrl)
	whc.EXPECT().Responder().Return(responder).AnyTimes()
	responder.EXPECT().SendMessage(gomock.Any(), gomock.Any(), gomock.Any()).Return(botsfw.OnMessageSentResponse{}, nil).AnyTimes()

	analytics := mock_botsfw.NewMockWebhookAnalytics(ctrl)
	analytics.EXPECT().Enqueue(gomock.Any()).AnyTimes()
	whc.EXPECT().Analytics().Return(analytics).AnyTimes()

	platform := mock_botsfw.NewMockBotPlatform(ctrl)
	platform.EXPECT().ID().Return("test").AnyTimes()
	whc.EXPECT().BotPlatform().Return(platform).AnyTimes()
	whc.EXPECT().GetBotCode().Return("testbot").AnyTimes()
	whc.EXPECT().GetBotSettings().Return(&botsfw.BotSettings{Env: "local"}).AnyTimes()
	whc.EXPECT().SaveBotChat().Return(nil).AnyTimes()

	chatData := mock_botsfwmodels.NewMockBotChatData(ctrl)
	chatData.EXPECT().GetAwaitingReplyTo().Return("loc_cmd").AnyTimes()
	chatData.EXPECT().IsChanged().Return(false).AnyTimes()
	chatData.EXPECT().HasChangedVars().Return(false).AnyTimes()
	chatData.EXPECT().SetDtLastInteraction(gomock.Any()).AnyTimes()
	chatData.EXPECT().SetUpdatedTime(gomock.Any()).AnyTimes()
	whc.EXPECT().ChatData().Return(chatData).AnyTimes()

	ran := false
	router := NewWebhookRouter(nil).(*webhooksRouter)
	router.RegisterCommands(botsfw.Command{
		Code:       "loc_cmd",
		InputTypes: []botinput.Type{botinput.TypeLocation},
		Action: func(botsfw.WebhookContext) (botmsg.MessageFromBot, error) {
			ran = true
			return botmsg.MessageFromBot{}, nil
		},
	})

	handler := mock_botsfw.NewMockWebhookHandler(ctrl)

	err := router.Dispatch(handler, responder, whc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ran {
		t.Fatal("expected the Action-only location command to run")
	}
}
