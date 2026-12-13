package controller

import (
	"context"
	"strings"
	"time"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/audit"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/security"
)

func (s *Server) jwtMiddleware() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{JWTAlg: jwt.SigningMethodHS256.Alg(), Key: s.tokens.SigningKey()},
		Claims:     &security.Claims{},
		ParserOptions: []jwt.ParserOption{
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(s.tokens.Issuer()),
			jwt.WithExpirationRequired(),
			jwt.WithLeeway(time.Minute),
		},
		ErrorHandler: func(c fiber.Ctx, _ error) error {
			return writeFiberProblem(c, dto.APIErrorCodeUnauthorized)
		},
		SuccessHandler: func(c fiber.Ctx) error {
			token := jwtware.FromContext(c)
			claims, ok := token.Claims.(*security.Claims)
			if !ok {
				return rejectBearerClaims(c)
			}
			userID, err := uuid.Parse(claims.Subject)
			if err != nil || !strings.EqualFold(userID.String(), claims.Subject) {
				return rejectBearerClaims(c)
			}
			ctx := audit.WithActor(c.Context(), userID.String())
			c.SetContext(context.WithValue(ctx, userIDContextKey{}, userID))
			return c.Next()
		},
	})
}

// The JWT middleware adds challenges on parsing errors; post-parse claim
// rejection occurs in the success handler and needs its own challenge.
func rejectBearerClaims(c fiber.Ctx) error {
	c.Set(fiber.HeaderWWWAuthenticate, `Bearer error="invalid_token"`)
	return writeFiberProblem(c, dto.APIErrorCodeUnauthorized)
}

func userIDFromContext(ctx context.Context) uuid.UUID {
	userID, _ := ctx.Value(userIDContextKey{}).(uuid.UUID)
	return userID
}
