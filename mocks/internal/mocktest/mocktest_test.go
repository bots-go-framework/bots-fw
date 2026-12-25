package mocktest

import (
	"fmt"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"
)

type greeter interface {
	Greet(name string, loud bool, titles []string, language *string, ages ...int) (greeting string, err error)
}

// mockGreeter is a hand-written mock whose Greet returns what reply makes of
// the expected results.
type mockGreeter struct {
	ctrl  *gomock.Controller
	reply func([]any) []any
}

func (m *mockGreeter) EXPECT() *greeterRecorder { return &greeterRecorder{m} }

func (m *mockGreeter) Greet(name string, loud bool, titles []string, language *string, ages ...int) (string, error) {
	args := []any{name, loud, titles, language}
	for _, age := range ages {
		args = append(args, age)
	}
	ret := m.reply(m.ctrl.Call(m, "Greet", args...))
	greeting, _ := ret[0].(string)
	err, _ := ret[1].(error)
	return greeting, err
}

type greeterRecorder struct{ mock *mockGreeter }

func (r *greeterRecorder) Greet(name, loud, titles, language any, ages ...any) *gomock.Call {
	return r.mock.ctrl.RecordCall(r.mock, "Greet", append([]any{name, loud, titles, language}, ages...)...)
}

// failures records errors instead of failing the test.
type failures struct {
	testing.TB
	messages []string
}

func (f *failures) Errorf(format string, args ...any) {
	f.messages = append(f.messages, fmt.Sprintf(format, args...))
}

func TestVerify(t *testing.T) {
	asIs := func(results []any) []any { return results }
	greeterReplying := func(reply func([]any) []any) func(*gomock.Controller) *mockGreeter {
		return func(ctrl *gomock.Controller) *mockGreeter { return &mockGreeter{ctrl, reply} }
	}
	for _, tt := range []struct {
		name   string
		verify func(gomock.TestHelper)
		want   []string // a part of each expected failure
	}{
		{"faithful mock", func(f gomock.TestHelper) {
			Verify[greeter](f, greeterReplying(asIs))
		}, nil},
		{"results are lost", func(f gomock.TestHelper) {
			Verify[greeter](f, greeterReplying(func([]any) []any { return []any{"", nil} }))
		}, []string{"Greet: result #0", "Greet: result #1"}},
		{"out of date mock", func(f gomock.TestHelper) {
			Verify[fmt.Stringer](f, greeterReplying(asIs))
		}, []string{"*mocktest.mockGreeter does not implement fmt.Stringer"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := &failures{TB: t}
			tt.verify(f)
			if len(f.messages) != len(tt.want) {
				t.Fatalf("got failures %q, want %d", f.messages, len(tt.want))
			}
			for i, want := range tt.want {
				if !strings.Contains(f.messages[i], want) {
					t.Errorf("failure #%d = %q, want it to contain %q", i, f.messages[i], want)
				}
			}
		})
	}
}
