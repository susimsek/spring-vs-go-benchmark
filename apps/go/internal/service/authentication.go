package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
	"golang.org/x/crypto/bcrypt"
)

// A valid hash ensures a password comparison also occurs for unknown users.
const dummyPasswordHash = "$2a$10$.mTNN2CcLCNMvYl5HpdD0erMAyDPUyRWn71rCEgV3gRo/KVKelh0G" //nolint:gosec // Fixed dummy hash for timing equalization; not an account credential.

func (s *Application) Login(ctx context.Context, request dto.LoginRequest) (dto.LoginResponse, error) {
	if strings.IndexByte(request.Username, 0) >= 0 {
		return dto.LoginResponse{}, invalidInput("username", "validation.noNullCharacter")
	}
	if len(request.Password) > 72 {
		return dto.LoginResponse{}, invalidInput("password", "validation.passwordBytes")
	}

	user, err := s.userByUsername(ctx, request.Username)
	if errors.Is(err, entity.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword([]byte(dummyPasswordHash), []byte(request.Password))
		return dto.LoginResponse{}, ErrUnauthorized
	}
	if err != nil {
		return dto.LoginResponse{}, fmt.Errorf("look up login user: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)) != nil {
		return dto.LoginResponse{}, ErrUnauthorized
	}

	now := time.Now().UTC()
	raw, digest, err := generateRefreshToken()
	if err != nil {
		return dto.LoginResponse{}, fmt.Errorf("generate refresh token: %w", err)
	}
	token, err := s.issueTokens(user, raw, now)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	refresh := entity.RefreshToken{TokenHash: digest, UserID: user.ID, CreatedAt: now, ExpiresAt: now.Add(time.Duration(s.tokens.RefreshTTLSeconds()) * time.Second)}
	if err := s.repository.CreateRefreshToken(ctx, refresh); err != nil {
		return dto.LoginResponse{}, fmt.Errorf("store refresh token: %w", err)
	}
	return token, nil
}

func (s *Application) userByUsername(ctx context.Context, username string) (entity.User, error) {
	if s.cache != nil {
		if user, ok := s.cache.users.Get(username); ok {
			return user, nil
		}
	}
	user, err := s.repository.UserByUsername(ctx, username)
	if err == nil && s.cache != nil {
		s.cache.users.SetWithTTL(username, user, 1, s.cache.ttl)
	}
	return user, err
}

func (s *Application) Refresh(ctx context.Context, request dto.RefreshRequest) (dto.LoginResponse, error) {
	raw, digest, err := generateRefreshToken()
	if err != nil {
		return dto.LoginResponse{}, fmt.Errorf("generate refresh token: %w", err)
	}
	user, err := s.repository.RotateRefreshToken(ctx, hashRefreshToken(request.RefreshToken), digest, time.Duration(s.tokens.RefreshTTLSeconds())*time.Second)
	if errors.Is(err, entity.ErrInvalidRefreshToken) {
		return dto.LoginResponse{}, ErrUnauthorized
	}
	if err != nil {
		return dto.LoginResponse{}, fmt.Errorf("find refresh token: %w", err)
	}
	return s.issueTokens(user, raw, time.Now().UTC())
}

func (s *Application) Logout(ctx context.Context, request dto.RefreshRequest) error {
	if err := s.repository.RevokeRefreshToken(ctx, hashRefreshToken(request.RefreshToken)); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (s *Application) issueTokens(user entity.User, refresh string, now time.Time) (dto.LoginResponse, error) {
	roles := make([]string, 0, len(user.Authorities))
	for _, authority := range user.Authorities {
		roles = append(roles, authority.Name)
	}
	access, err := s.tokens.Issue(user.ID, now, roles...)
	if err != nil {
		return dto.LoginResponse{}, fmt.Errorf("issue access token: %w", err)
	}
	return dto.LoginResponse{TokenType: "Bearer", AccessToken: access, ExpiresIn: s.tokens.TTLSeconds(), RefreshToken: refresh}, nil
}

func generateRefreshToken() (string, string, error) {
	var token [32]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", "", err
	}
	raw := base64.RawURLEncoding.EncodeToString(token[:])
	return raw, hashRefreshToken(raw), nil
}

func hashRefreshToken(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}
