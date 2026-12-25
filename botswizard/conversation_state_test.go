package botswizard

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestConversationAdapterRoundTripAndCancel(t *testing.T) {
	st := &fakeState{}
	now := time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC)
	a := ConversationAdapter{Now: func() time.Time { return now }}
	expires := now.Add(time.Minute)
	if err := a.Save(st, ConversationState{Revision: 4, Feature: "debtus", Flow: "receipt", Step: "channel", Payload: map[string]string{"id": "r1"}, ExpiresAt: expires}); err != nil {
		t.Fatal(err)
	}
	got, ok := a.Load(st)
	if !ok || got.Version != 1 || got.Revision != 4 || got.Feature != "debtus" || got.Flow != "receipt" || got.Step != "channel" || got.Payload["id"] != "r1" {
		t.Fatalf("unexpected state: %#v, %v", got, ok)
	}
	a.Cancel(st)
	if st.GetAwaitingReplyTo() != "" {
		t.Fatal("cancel did not clear legacy state")
	}
}

func TestConversationAdapterExpiresAtClockBoundaryAndClearsState(t *testing.T) {
	now := time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC)
	a := ConversationAdapter{Now: func() time.Time { return now }}
	st := &fakeState{}
	if err := a.Save(st, ConversationState{Feature: "debtus", Flow: "receipt", ExpiresAt: now}); err != nil {
		t.Fatal(err)
	}
	_, ok, err := a.LoadChecked(st)
	if ok || !errors.Is(err, ErrConversationExpired) {
		t.Fatalf("load = ok:%v err:%v, want expired", ok, err)
	}
	if st.GetAwaitingReplyTo() != "" {
		t.Fatal("expired conversation was not cleared")
	}
}

func TestConversationAdapterRejectsCorruptAndOversizedState(t *testing.T) {
	st := &fakeState{awaiting: "receipt", params: map[string]string{
		conversationFlowKey:     "receipt",
		conversationFeatureKey:  "debtus",
		conversationRevisionKey: "not-a-number",
	}}
	_, ok, err := (ConversationAdapter{}).LoadChecked(st)
	if ok || !errors.Is(err, ErrConversationCorrupt) {
		t.Fatalf("load = ok:%v err:%v, want corrupt", ok, err)
	}
	if st.GetAwaitingReplyTo() != "" {
		t.Fatal("corrupt conversation was not cleared")
	}
	big := strings.Repeat("x", maxConversationPayloadValueLen+1)
	if err := (ConversationAdapter{}).Save(&fakeState{}, ConversationState{Feature: "debtus", Flow: "receipt", Payload: map[string]string{"x": big}}); err == nil {
		t.Fatal("oversized payload was accepted")
	}
}

func TestConversationAdapterSaveIfRevisionRejectsStaleWriter(t *testing.T) {
	st := &fakeState{}
	a := ConversationAdapter{}
	value := ConversationState{Feature: "debtus", Flow: "receipt"}
	if err := a.SaveIfRevision(st, value, 0); err != nil {
		t.Fatal(err)
	}
	if err := a.SaveIfRevision(st, value, 0); !errors.Is(err, ErrConversationRevisionConflict) {
		t.Fatalf("stale save error = %v", err)
	}
	got, ok := a.Load(st)
	if !ok || got.Revision != 1 {
		t.Fatalf("revision = %#v, %v", got, ok)
	}
}

func TestConversationAdapterMigratesAwaitingReplyTo(t *testing.T) {
	st := &fakeState{awaiting: "legacy-flow"}
	got, ok := (ConversationAdapter{}).Load(st)
	if !ok || got.Version != 0 || got.Flow != "legacy-flow" {
		t.Fatalf("unexpected migration: %#v, %v", got, ok)
	}
	if !IsUniversalCancel(" /cancel ") {
		t.Fatal("cancel command not recognized")
	}
}

func TestConversationAdapterSaveRejectsInvalidState(t *testing.T) {
	manyEntries := map[string]string{}
	for i := range maxConversationPayloadEntries + 1 {
		manyEntries[strings.Repeat("k", i+1)] = "v"
	}
	for want, change := range map[string]func(*ConversationState){
		"conversation feature and flow are required":    func(v *ConversationState) { v.Feature = " " },
		"conversation revision cannot be negative":      func(v *ConversationState) { v.Revision = -1 },
		"conversation payload has more than 32 entries": func(v *ConversationState) { v.Payload = manyEntries },
		"conversation payload key is invalid":           func(v *ConversationState) { v.Payload = map[string]string{"a,b": "v"} },
		"conversation payload value is too large":       func(v *ConversationState) { v.Payload["id"] = strings.Repeat("v", maxConversationPayloadValueLen+1) },
	} {
		t.Run(want, func(t *testing.T) {
			value := ConversationState{Feature: "debtus", Flow: "receipt", Payload: map[string]string{"id": "r1"}}
			change(&value)
			st := &fakeState{}
			if err := (ConversationAdapter{}).Save(st, value); err == nil || err.Error() != want {
				t.Errorf("Save() = %v, want %q", err, want)
			}
			if st.awaiting != "" || len(st.params) != 0 {
				t.Errorf("invalid state was partly saved: %+v", st)
			}
		})
	}
}

func TestConversationAdapterLoadCorruptState(t *testing.T) {
	for name, tc := range map[string]struct{ key, value, want string }{
		"version":            {conversationVersionKey, "-1", "invalid non-negative integer"},
		"revision":           {conversationRevisionKey, "1.5", "invalid non-negative integer"},
		"no feature":         {conversationFeatureKey, "", "feature and flow are required"},
		"expiry":             {conversationExpiresKey, "tomorrow", "cannot parse"},
		"too many keys":      {payloadKeysKey, strings.Repeat("a,", maxConversationPayloadEntries), "too many payload entries"},
		"empty payload key":  {payloadKeysKey, "id,", "payload key is invalid"},
		"duplicate key":      {payloadKeysKey, "id,id", "duplicate payload key"},
		"large stored value": {payloadPrefix + "id", strings.Repeat("v", maxConversationPayloadValueLen+1), "value is too large"},
	} {
		t.Run(name, func(t *testing.T) {
			st, a := &fakeState{}, ConversationAdapter{}
			// The default clock is used, so the expiry has to be in the real future
			value := ConversationState{Feature: "debtus", Flow: "receipt", Payload: map[string]string{"id": "r1"}, ExpiresAt: time.Now().Add(time.Hour)}
			if err := a.Save(st, value); err != nil {
				t.Fatal(err)
			}
			if got, ok, err := a.LoadChecked(st); err != nil || !ok || got.Payload["id"] != "r1" {
				t.Fatalf("valid state: %+v, %t, %v", got, ok, err)
			}
			st.params[tc.key] = tc.value
			err := a.SaveIfRevision(st, value, 0)
			if !errors.Is(err, ErrConversationCorrupt) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("SaveIfRevision() = %v, want corrupt: %q", err, tc.want)
			}
			if st.awaiting != "" {
				t.Error("corrupt conversation was not cleared")
			}
		})
	}
}

func TestConversationAdapterSaveIfRevisionWithoutState(t *testing.T) {
	value := ConversationState{Feature: "debtus", Flow: "receipt"}
	for revision, want := range map[int64]string{
		-1: "conversation revision conflict: expected revision cannot be negative",
		3:  "conversation revision conflict: no state, expected 3",
	} {
		err := (ConversationAdapter{}).SaveIfRevision(&fakeState{}, value, revision)
		if !errors.Is(err, ErrConversationRevisionConflict) || err.Error() != want {
			t.Errorf("SaveIfRevision(%d) = %v, want %q", revision, err, want)
		}
	}
}
