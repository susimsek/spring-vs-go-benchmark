package dto

import "github.com/google/uuid"

type UserSummary struct {
	ID       uuid.UUID `json:"id" format:"uuid" example:"550e8400-e29b-41d4-a716-446655440000" doc:"User ID."`
	Username string    `json:"username" example:"jane.doe" doc:"Username."`
}

type UserPageResponse struct {
	Content []UserSummary `json:"content" nullable:"false" doc:"Users on the requested page."`
	Page    PageMetadata  `json:"page" doc:"Pagination metadata."`
}

type LoginRequest struct {
	Username string `json:"username" maxLength:"64" pattern:"\\S" example:"jane.doe" doc:"Required non-blank username of at most 64 Unicode code points; U+0000 is not allowed."`
	Password string `json:"password" minLength:"1" maxLength:"64" example:"example-password" doc:"Required non-empty password of at most 64 UTF-16 code units and 72 UTF-8 bytes."`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]+$" doc:"Single-use opaque refresh token."`
}

type LoginResponse struct {
	RefreshToken string `json:"refreshToken" doc:"Single-use opaque refresh token."`
	TokenType    string `json:"tokenType" enum:"Bearer" example:"Bearer" doc:"Token type to use in the Authorization header."`
	AccessToken  string `json:"accessToken" example:"eyJhbGciOiJIUzI1NiJ9..." doc:"Signed HS256 JWT; sub is the canonical UUID string of the user ID."`
	ExpiresIn    int64  `json:"expiresIn" example:"1800" doc:"Token lifetime in seconds."`
}
