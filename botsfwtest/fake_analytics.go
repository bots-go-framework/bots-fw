package botsfwtest

import "github.com/strongo/analytics"

// fakeAnalytics implements botsfw.WebhookAnalytics without any network calls.
// Tests can inspect the enqueued messages by asserting whc.Analytics() to
// interface{ Messages() []analytics.Message }.
type fakeAnalytics struct {
	messages []analytics.Message
}

// Enqueue records the message in memory.
func (a *fakeAnalytics) Enqueue(msg analytics.Message) {
	a.messages = append(a.messages, msg)
}

// Messages returns all enqueued analytics messages.
func (a *fakeAnalytics) Messages() []analytics.Message {
	return a.messages
}
