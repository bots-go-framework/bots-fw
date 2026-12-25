// Package mocktest verifies the generated mocks this module exports.
package mocktest

import (
	"context"
	"errors"
	"reflect"
	"strconv"

	"go.uber.org/mock/gomock"
)

// Verify checks a generated mock against the interface I it stands for. For
// every method of I it records an expectation, calls the mock, and checks that
// the arguments and results pass through unchanged. It fails if the mock is
// out of date with I. The mock's own controller reports missing calls.
func Verify[I, M any](t gomock.TestHelper, newMock func(*gomock.Controller) M) {
	t.Helper()
	want := reflect.TypeFor[I]()
	mock := reflect.ValueOf(newMock(gomock.NewController(t)))
	if !mock.Type().Implements(want) {
		t.Errorf("%v does not implement %v, regenerate it", mock.Type(), want)
		return
	}
	recorder := mock.MethodByName("EXPECT").Call(nil)[0]
	var s samples
	for i := range want.NumMethod() {
		name := want.Method(i).Name
		method := mock.MethodByName(name)
		args, results := s.args(method.Type()), s.results(method.Type())

		returns := make([]any, len(results))
		for j, result := range results {
			returns[j] = result.Interface()
		}
		expected := recorder.MethodByName(name).Call(args)[0].Interface().(*gomock.Call)
		expected.Return(returns...)

		for j, got := range method.Call(args) {
			if !reflect.DeepEqual(got.Interface(), returns[j]) {
				t.Errorf("%v.%s: result #%d = %v, want %v", mock.Type(), name, j, got, returns[j])
			}
		}
	}
}

// samples makes values that differ from each other where the type allows it,
// so that swapped arguments or results do not go unnoticed.
type samples struct{ n int }

func (s *samples) args(method reflect.Type) (values []reflect.Value) {
	for i := range method.NumIn() {
		in := method.In(i)
		if method.IsVariadic() && i == method.NumIn()-1 {
			values = append(values, s.value(in.Elem()))
			in = in.Elem()
		}
		values = append(values, s.value(in))
	}
	return values
}

func (s *samples) results(method reflect.Type) (values []reflect.Value) {
	for i := range method.NumOut() {
		values = append(values, s.value(method.Out(i)))
	}
	return values
}

func (s *samples) value(t reflect.Type) reflect.Value {
	s.n++
	v := reflect.New(t).Elem()
	switch t.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.String:
		v.SetString("sample" + strconv.Itoa(s.n))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(int64(s.n))
	case reflect.Pointer:
		v.Set(reflect.New(t.Elem()))
	case reflect.Slice:
		v.Set(reflect.Append(v, s.value(t.Elem())))
	case reflect.Interface:
		for _, candidate := range []any{
			errors.New("sample" + strconv.Itoa(s.n)),
			context.WithValue(context.Background(), s, s.n),
		} {
			if reflect.TypeOf(candidate).Implements(t) {
				v.Set(reflect.ValueOf(candidate))
				break
			}
		}
	default: // The zero value is a valid sample of any other type.
	}
	return v
}
