package wserror_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	wserror "github.com/ws-base-libs/ws-error-go"
)

type testCode string

type otherCode string

const codeNotFound testCode = "NotFound"

var errSentinel = errors.New("sentinel")

func TestConstructors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		err   error
		code  testCode
		msg   string
		src   string
		cause error
	}{
		{"New", wserror.New(codeNotFound, "missing", "store"), codeNotFound, "missing", "store", nil},
		{"New zero values", wserror.New(testCode(""), "", ""), "", "", "", nil},
		{"Wrap", wserror.Wrap(codeNotFound, "missing", "store", errSentinel), codeNotFound, "missing", "store", errSentinel},
		{"Wrap nil cause", wserror.Wrap(codeNotFound, "missing", "store", nil), codeNotFound, "missing", "store", nil},
		{"Wrap zero values", wserror.Wrap(testCode(""), "", "", nil), "", "", "", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.err == nil {
				t.Fatal("constructor returned nil error")
			}
			var got *wserror.Error[testCode]
			if !errors.As(tc.err, &got) {
				t.Fatalf("errors.As(%T) = false", tc.err)
			}
			if got == nil {
				t.Fatal("constructor returned typed-nil error")
			}
			if got.Code != tc.code || got.Message != tc.msg || got.Source != tc.src {
				t.Errorf("fields = %q %q %q, want %q %q %q", got.Code, got.Message, got.Source, tc.code, tc.msg, tc.src)
			}
			//nolint:errorlint // identity check: the cause must be stored unmodified
			if unwrapped := errors.Unwrap(tc.err); unwrapped != tc.cause {
				t.Errorf("Unwrap() = %v, want %v", unwrapped, tc.cause)
			}
		})
	}
}

func TestErrorFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code  testCode
		src   string
		msg   string
		cause error
		want  string
	}{
		{"", "", "", nil, "unknown error"},
		{"", "", "", errSentinel, "sentinel"},
		{"", "", "msg", nil, "msg"},
		{"", "", "msg", errSentinel, "msg: sentinel"},
		{"", "src", "", nil, "src"},
		{"", "src", "", errSentinel, "src: sentinel"},
		{"", "src", "msg", nil, "src: msg"},
		{"", "src", "msg", errSentinel, "src: msg: sentinel"},
		{"C", "", "", nil, "[C]"},
		{"C", "", "", errSentinel, "[C]: sentinel"},
		{"C", "", "msg", nil, "[C]: msg"},
		{"C", "", "msg", errSentinel, "[C]: msg: sentinel"},
		{"C", "src", "", nil, "src [C]"},
		{"C", "src", "", errSentinel, "src [C]: sentinel"},
		{"C", "src", "msg", nil, "src [C]: msg"},
		{"C", "src", "msg", errSentinel, "src [C]: msg: sentinel"},
		// A cause with empty text must not leave a separator behind.
		{"C", "src", "msg", errors.New(""), "src [C]: msg"},
		{"", "", "", errors.New(""), "unknown error"},
	}
	for _, tc := range tests {
		name := fmt.Sprintf("code=%q source=%q message=%q cause=%v", tc.code, tc.src, tc.msg, tc.cause)
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := wserror.Wrap(tc.code, tc.msg, tc.src, tc.cause).Error()
			if got != tc.want {
				t.Errorf("Error() = %q, want %q", got, tc.want)
			}
			if got != strings.TrimSpace(got) || strings.HasSuffix(got, ":") || strings.HasPrefix(got, ":") {
				t.Errorf("Error() = %q has stray spaces or colons", got)
			}
		})
	}
}

// badErr has an Error method that panics on a nil receiver.
type badErr struct{ msg string }

func (b *badErr) Error() string { return b.msg }

// safeErr has an Error method that handles a nil receiver.
type safeErr struct{}

func (*safeErr) Error() string { return "nil-safe" }

func TestTypedNilCause(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		cause error
		want  string
	}{
		{"panicking Error", (*badErr)(nil), "src [C]: msg: <nil>"},
		{"nil-safe Error", (*safeErr)(nil), "src [C]: msg: nil-safe"},
		{"non-nil pointer", &badErr{msg: "boom"}, "src [C]: msg: boom"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := wserror.Wrap(testCode("C"), "msg", "src", tc.cause)
			if got := err.Error(); got != tc.want {
				t.Errorf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want string
	}{
		{"all fields", wserror.New(codeNotFound, "missing", "store"), `{"code":"NotFound","message":"missing","source":"store"}`},
		{"ordinary cause", wserror.Wrap(codeNotFound, "missing", "store", errSentinel), `{"code":"NotFound","message":"missing","source":"store"}`},
		{"exported cause fields", wserror.Wrap(codeNotFound, "", "", &json.SyntaxError{Offset: 7}), `{"code":"NotFound"}`},
		{"zero values", wserror.New(testCode(""), "", ""), `{"code":""}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := json.Marshal(tc.err)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}
			if string(got) != tc.want {
				t.Errorf("Marshal() = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestNilReceiver(t *testing.T) {
	t.Parallel()

	var e *wserror.Error[testCode]
	tests := []struct {
		name string
		got  any
		want any
	}{
		{"Error", e.Error(), "<nil>"},
		{"Unwrap", e.Unwrap(), nil},
		{"ErrorCode", e.ErrorCode(), ""},
		{"ErrorMessage", e.ErrorMessage(), ""},
		{"ErrorSource", e.ErrorSource(), ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.got != tc.want {
				t.Errorf("%s() = %#v, want %#v", tc.name, tc.got, tc.want)
			}
		})
	}
}

func TestErrorsAsAndIs(t *testing.T) {
	t.Parallel()

	base := wserror.Wrap(codeNotFound, "missing", "store", errSentinel)
	tests := []struct {
		name string
		err  error
	}{
		{"direct", base},
		{"fmt wrapped", fmt.Errorf("outer: %w", base)},
		{"joined", errors.Join(errors.New("first"), base)},
		{"inside another Error", wserror.Wrap(otherCode("Outer"), "failed", "app", base)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var concrete *wserror.Error[testCode]
			if !errors.As(tc.err, &concrete) || concrete.Code != codeNotFound {
				t.Errorf("errors.As concrete = %v", concrete)
			}
			var coded wserror.CodedError
			if !errors.As(tc.err, &coded) {
				t.Fatal("errors.As CodedError = false")
			}
			if !errors.Is(tc.err, errSentinel) {
				t.Error("errors.Is(sentinel) = false")
			}
		})
	}
}

func TestCodedErrorAccessors(t *testing.T) {
	t.Parallel()

	err := fmt.Errorf("outer: %w", wserror.New(codeNotFound, "missing", "store"))

	var coded wserror.CodedError
	if !errors.As(err, &coded) {
		t.Fatal("errors.As CodedError = false")
	}
	if coded.ErrorCode() != "NotFound" || coded.ErrorMessage() != "missing" || coded.ErrorSource() != "store" {
		t.Errorf("accessors = %q %q %q", coded.ErrorCode(), coded.ErrorMessage(), coded.ErrorSource())
	}

	var other *wserror.Error[otherCode]
	if errors.As(err, &other) {
		t.Error("errors.As matched a different code type")
	}
	if errors.Is(err, errSentinel) {
		t.Error("errors.Is matched a sentinel without a cause")
	}
}
