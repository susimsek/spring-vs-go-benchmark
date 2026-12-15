package service

import (
	"errors"
	"testing"
)

func TestInputValidationErrorWrapsInvalidInput(t *testing.T) {
	err := invalidInput("title", "validation.title")
	if !errors.Is(err, ErrInvalidInput) || err.Error() != ErrInvalidInput.Error() {
		t.Fatalf("invalidInput() = %v, want wrapped %v", err, ErrInvalidInput)
	}
}
