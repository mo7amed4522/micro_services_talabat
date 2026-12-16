package captcha

import (
	"context"
	"errors"
)

var ErrInvalidCaptcha = errors.New("invalid captcha")

type Store interface {
	Save(context.Context, string, string) error
	Verify(context.Context, string, string) (bool, error)
	Delete(context.Context, string) error
}
