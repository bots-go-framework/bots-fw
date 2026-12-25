package botswebhook

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/bots-go-framework/bots-fw-store/botsfwstore"
	"github.com/bots-go-framework/bots-fw-store/botsfwstore/botsfwstoretest"
	"github.com/bots-go-framework/bots-fw/botinput"
	"github.com/bots-go-framework/bots-fw/botsfw"
	"github.com/bots-go-framework/bots-fw/mocks/mock_botsfw"
	"github.com/strongo/analytics"
	"go.uber.org/mock/gomock"
)

func TestRegisterWebhookHandlers(t *testing.T) {
	ctrl := gomock.NewController(t)
	router := struct{ botsfw.HttpRouter }{}
	driver := NewWebhookDriver(AnalyticsSettings{}, testBotHostForDriver{}, "")
	var handlers []botsfw.WebhookHandler
	for range 2 {
		handler := mock_botsfw.NewMockWebhookHandler(ctrl)
		handler.EXPECT().RegisterHttpHandlers(gomock.Any(), testBotHostForDriver{}, router, "/bots")
		handlers = append(handlers, handler)
	}
	driver.RegisterWebhookHandlers(router, "/bots", handlers...)
}

func TestHandleWebhook_RequiredArguments(t *testing.T) {
	w, r := httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/webhook", nil)
	for want, call := range map[string]func(webhookDriver){
		"'w http.ResponseWriter'":         func(d webhookDriver) { d.HandleWebhook(nil, r, envelopeWebhookHandler{}) },
		"'r *http.Request'":               func(d webhookDriver) { d.HandleWebhook(w, nil, envelopeWebhookHandler{}) },
		"'webhookHandler WebhookHandler'": func(d webhookDriver) { d.HandleWebhook(w, r, nil) },
	} {
		t.Run(want, func(t *testing.T) {
			defer func() {
				if got := fmt.Sprint(recover()); !strings.Contains(got, want) {
					t.Errorf("panic = %q, want it to name %s", got, want)
				}
			}()
			call(webhookDriver{botHost: testBotHostForDriver{}})
		})
	}
}

// routedHandler dispatches every input to the same context and router responder.
type routedHandler struct {
	envelopeWebhookHandler
	routerResponder botsfw.WebhookResponder
}

func (h routedHandler) GetRouterResponder(botsfw.WebhookContext, botsfw.WebhookResponder) botsfw.WebhookResponder {
	return h.routerResponder
}

func TestHandleWebhook_ClaimOutcomes(t *testing.T) {
	errStore := errors.New("PRIVATE-STORE-DETAIL")
	claimed := func(status botsfwstore.WebhookUpdateClaimStatus, err error) func(*botsfwstoretest.FakeStateStore) {
		return func(store *botsfwstoretest.FakeStateStore) {
			store.ClaimWebhookUpdateFunc = func(context.Context, botsfwstore.WebhookUpdateKey, time.Time) (botsfwstore.WebhookUpdateClaim, error) {
				return botsfwstore.WebhookUpdateClaim{Status: status, LeaseID: "lease"}, err
			}
		}
	}
	for name, tc := range map[string]struct {
		store          func(*botsfwstoretest.FakeStateStore) // nil when the bot has no store
		wantStatus     int
		wantDispatched int
		wantFailed     int
	}{
		"no store":          {store: nil, wantStatus: http.StatusInternalServerError},
		"claim error":       {store: claimed("", errStore), wantStatus: http.StatusInternalServerError},
		"unknown status":    {store: claimed("odd", nil), wantStatus: http.StatusInternalServerError},
		"already completed": {store: claimed(botsfwstore.WebhookUpdateClaimCompleted, nil), wantStatus: http.StatusOK},
		"cannot complete and cannot mark as failed": {
			store: claimed(botsfwstore.WebhookUpdateClaimAcquired, nil), wantStatus: http.StatusInternalServerError,
			wantDispatched: 2, wantFailed: 2,
		},
	} {
		t.Run(name, func(t *testing.T) {
			var dispatched, failed int
			responder := &stubResponder{}
			settings := &botsfw.BotSettings{Code: "bot", Platform: "telegram", Env: botsfw.EnvLocal, Profile: envelopeBotProfile{router: envelopeRouter{
				dispatch: func(_ botsfw.WebhookHandler, got botsfw.WebhookResponder, _ botsfw.WebhookContext) error {
					if got != botsfw.WebhookResponder(responder) {
						t.Errorf("router got responder %T, want the one of RouterResponderProvider", got)
					}
					dispatched++
					return nil
				},
			}}}
			if tc.store != nil {
				store := &botsfwstoretest.FakeStateStore{
					FailWebhookUpdateFunc: func(_ context.Context, _ botsfwstore.WebhookUpdateKey, leaseID string, _ botsfwstore.WebhookUpdateFailureCode) error {
						if leaseID != "lease" {
							t.Errorf("failed lease ID = %q", leaseID)
						}
						failed++
						return errStore
					},
					CompleteWebhookUpdateFunc: func(context.Context, botsfwstore.WebhookUpdateKey, string) error { return errStore },
				}
				tc.store(store)
				settings.Store = store
			}
			whc := newStubContext("hello")
			handler := routedHandler{routerResponder: responder, envelopeWebhookHandler: envelopeWebhookHandler{
				get: func(context.Context, *http.Request) (*botsfw.BotContext, []botinput.EntryInputs, error) {
					entry := func(id int) botinput.EntryInputs {
						return botinput.EntryInputs{Entry: testWebhookEntry{id: id}, Inputs: []botinput.InputMessage{whc.Input()}}
					}
					return &botsfw.BotContext{BotSettings: settings}, []botinput.EntryInputs{entry(1), entry(2)}, nil
				},
				create:    func(botsfw.CreateWebhookContextArgs) (botsfw.WebhookContext, error) { return whc, nil },
				responder: func(http.ResponseWriter, botsfw.WebhookContext) botsfw.WebhookResponder { return nil },
			}}
			recorder := httptest.NewRecorder()
			webhookDriver{botHost: testBotHostForDriver{}}.HandleWebhook(
				recorder, httptest.NewRequest(http.MethodPost, "http://localhost/webhook", nil), handler)

			if recorder.Code != tc.wantStatus || strings.Contains(recorder.Body.String(), "PRIVATE") {
				t.Errorf("response = %d %q, want status %d without details", recorder.Code, recorder.Body, tc.wantStatus)
			}
			if dispatched != tc.wantDispatched || failed != tc.wantFailed {
				t.Errorf("dispatched=%d failed=%d, want %d and %d", dispatched, failed, tc.wantDispatched, tc.wantFailed)
			}
		})
	}
}

func TestProcessWebhookInput_PanicReport(t *testing.T) {
	for name, tc := range map[string]struct {
		responder *stubResponder
		wantLog   string
	}{
		"send fails":   {&stubResponder{errs: []error{errors.New("offline 100%d")}}, "failed to report error to user: offline 100%d"},
		"send refused": {&stubResponder{gateErr: botsfw.ErrSendNotPermitted}, "not reporting error to user"},
	} {
		t.Run(name, func(t *testing.T) {
			whc := newStubContext("hello")
			whc.responder = tc.responder
			router := envelopeRouter{dispatch: func(botsfw.WebhookHandler, botsfw.WebhookResponder, botsfw.WebhookContext) error {
				panic(strings.Repeat("я", 4096)) // Two bytes a letter, so a cut at 3KB splits one
			}}
			handler := envelopeWebhookHandler{
				create:    func(botsfw.CreateWebhookContextArgs) (botsfw.WebhookContext, error) { return whc, nil },
				responder: func(http.ResponseWriter, botsfw.WebhookContext) botsfw.WebhookResponder { return tc.responder },
			}
			botContext := &botsfw.BotContext{BotSettings: &botsfw.BotSettings{Env: botsfw.EnvProduction, Profile: envelopeBotProfile{router: router}}}
			err := webhookDriver{}.processWebhookInput(whc.Context(), httptest.NewRecorder(),
				httptest.NewRequest(http.MethodPost, "/webhook", nil), handler, botContext, 0, whc.Input(), func(error, string) {})
			if err == nil {
				t.Fatal("processWebhookInput() = nil, want the recovered panic")
			}
			whc.wantLog(t, tc.wantLog)

			events := recordedAnalytics(whc)
			if len(events) != 1 {
				t.Fatalf("reported %d analytics messages, want 1", len(events))
			}
			report := events[0].(analytics.ErrorMessage).ErrorText()
			if !utf8.ValidString(report) || !strings.Contains(report, "Text truncated at 3KB") {
				t.Errorf("report is not a valid truncated text: %q", report)
			}
		})
	}
}

func TestLogInput_KeepsValuesReadable(t *testing.T) {
	whc := newStubContext("ignored")
	base := &logInputBase{sender: logInputSender{id: "u1", firstName: "Test", lastName: "User"}}
	webhookDriver{}.logInput(whc.Context(), 0, &logInputLocation{logInputBase: base, lat: 51.5, lon: -0.25})
	webhookDriver{}.logInput(whc.Context(), 0, &logInputNewChatMembers{logInputBase: base, members: []botinput.Actor{percentActor{}}})
	whc.wantLog(t, "location: 51.5:-0.25")
	whc.wantLog(t, "(100%d) - Alice")
}

type percentActor struct{ logInputActor }

func (percentActor) GetUserName() string { return "100%d" }

type fullResponseWriter struct {
	optionalResponseWriter
	hijackErr error
}

func (w *fullResponseWriter) FlushError() error { w.flushed = true; return nil }
func (w *fullResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return nil, nil, w.hijackErr
}

func TestWebhookResponse_CommitTracking(t *testing.T) {
	for name, tc := range map[string]struct {
		hijackErr     error
		use           func(w http.ResponseWriter) error
		wantCommitted bool
		wantBody      string
	}{
		"Write": {use: func(w http.ResponseWriter) error {
			_, err := w.Write([]byte("bytes"))
			return err
		}, wantCommitted: true, wantBody: "bytes"},
		"WriteString": {use: func(w http.ResponseWriter) error {
			_, err := w.(io.StringWriter).WriteString("hello")
			return err
		}, wantCommitted: true, wantBody: "hello"},
		"ReadFrom": {use: func(w http.ResponseWriter) error {
			_, err := w.(io.ReaderFrom).ReadFrom(strings.NewReader("source"))
			return err
		}, wantCommitted: true, wantBody: "source"},
		"FlushError": {use: func(w http.ResponseWriter) error {
			return w.(interface{ FlushError() error }).FlushError()
		}, wantCommitted: true},
		"Hijack": {use: func(w http.ResponseWriter) error {
			_, _, err := w.(http.Hijacker).Hijack()
			return err
		}, wantCommitted: true},
		"failed Hijack": {hijackErr: errors.New("not supported"), use: func(w http.ResponseWriter) error {
			if _, _, err := w.(http.Hijacker).Hijack(); err == nil {
				return errors.New("Hijack() error is lost")
			}
			return nil
		}},
		"informational status": {use: func(w http.ResponseWriter) error {
			w.WriteHeader(http.StatusEarlyHints)
			return nil
		}},
	} {
		t.Run(name, func(t *testing.T) {
			raw := &fullResponseWriter{hijackErr: tc.hijackErr}
			raw.header = make(http.Header)
			response := newWebhookResponse(raw)
			if err := tc.use(response.writer); err != nil {
				t.Fatal(err)
			}
			if response.isCommitted() != tc.wantCommitted || raw.body.String() != tc.wantBody {
				t.Errorf("committed=%t body=%q, want %t %q", response.isCommitted(), raw.body.String(), tc.wantCommitted, tc.wantBody)
			}
			if wrote := response.writeError(http.StatusTeapot); wrote == tc.wantCommitted {
				t.Errorf("writeError() = %t after committed=%t", wrote, tc.wantCommitted)
			}
		})
	}
}
