# ws-error-go

Structured, typed error values for Go. Package `wserror`, standard library only.

```sh
go get github.com/ws-base-libs/ws-error-go@v0.1.1
```

Requires Go 1.27 or later.

## Usage

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"

	wserror "github.com/ws-base-libs/ws-error-go"
)

type MyCode string

const (
	ErrNotFound   MyCode = "NotFound"
	ErrLoadFailed MyCode = "LoadFailed"
)

func find(id string) error {
	return wserror.New(ErrNotFound, "no record "+id, "store")
}

func load() error {
	return wserror.Wrap(ErrLoadFailed, "read settings", "config", fs.ErrNotExist)
}

func main() {
	err := fmt.Errorf("startup: %w", find("42"))
	fmt.Println(err) // startup: store [NotFound]: no record 42

	// Concrete type: the code keeps its own type.
	var typed *wserror.Error[MyCode]
	if errors.As(err, &typed) && typed.Code == ErrNotFound {
		fmt.Println("not found in", typed.Source) // not found in store
	}

	// Non-generic interface: works for any code type.
	var coded wserror.CodedError
	if errors.As(err, &coded) {
		fmt.Println(coded.ErrorCode(), coded.ErrorMessage(), coded.ErrorSource())
		// NotFound no record 42 store
	}

	// errors.Is follows Cause.
	err = load()
	fmt.Println(err)                            // config [LoadFailed]: read settings: file does not exist
	fmt.Println(errors.Is(err, fs.ErrNotExist)) // true
}
```

## API

```go
type CodedError interface {
	error
	ErrorCode() string
	ErrorMessage() string
	ErrorSource() string
}

type Error[Code ~string] struct {
	Code    Code   `json:"code"`
	Message string `json:"message,omitempty"`
	Source  string `json:"source,omitempty"`
	Cause   error  `json:"-"`
}

func New[Code ~string](code Code, message, source string) error
func Wrap[Code ~string](code Code, message, source string, cause error) error
```

`*Error[Code]` implements `CodedError` and `Unwrap() error`.

## Behaviour

- `Error()` returns `Source [Code]: Message: Cause`. Empty parts are left out,
  along with their separators. If every part is empty it returns `unknown error`.
- All methods are safe on a nil `*Error[Code]`: `Error()` returns `<nil>`,
  `Unwrap()` returns `nil`, and the accessors return `""`.
- `New` and `Wrap` return `error`, never a concrete pointer. Do the same in your
  own functions, so that a nil pointer is never boxed into a non-nil `error`.
- `Wrap` with a `nil` cause still returns a non-nil error. Call it only on a
  failure path.
- `errors.As` with `*Error[Code]` matches only that exact code type. With more
  than one structured error in a chain, `errors.As` returns the outermost match.
- `errors.Is` follows `Cause` and does **not** compare `Code` values. To inspect
  a code, use `errors.As` with `*Error[Code]` or `CodedError`.
- `CodedError` is a published interface: adding a method to it is a breaking
  change.
- The argument order of `New` and `Wrap` is `(code, message, source[, cause])`:
  `message` comes before `source`.
- `Cause` is tagged `json:"-"`, so `encoding/json` leaves it out instead of
  silently marshalling an ordinary Go error as `{}`. For wire responses, copy
  the values you need into a dedicated wire error DTO.
- `Error()` does not panic if `Cause` is a typed nil whose own `Error()` method
  is not nil-safe; a nil pointer of that kind is shown as `<nil>`.
