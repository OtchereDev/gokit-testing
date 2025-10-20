package services

import (
	"errors"
	"strings"

	"github.com/go-kit/log"
)

type Service struct{}

type LogMiddleware struct {
	Logger log.Logger
	Next   StringService
}

func (Service) Uppercase(s string) (string, error) {
	if s == "" {
		return "", ErrEmpty
	}

	return strings.ToUpper(s), nil
}

func (Service) Count(s string) int {
	return len(s)
}

var ErrEmpty = errors.New("Empty string")

type StringService interface {
	Uppercase(string) (string, error)
	Count(string) int
}
