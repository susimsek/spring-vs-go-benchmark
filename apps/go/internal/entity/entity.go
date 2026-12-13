package entity

import "errors"

var ErrNotFound = errors.New("record not found")

var ErrInvalidRefreshToken = errors.New("invalid refresh token")
