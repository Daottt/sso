package service

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

var ErrLoginTaken = errors.New("login is taken")

var ErrInvalidToken = errors.New("invalid token")

var ErrNotOwner = errors.New("not an owner")

var ErrInvalidSession = errors.New("invalid session")

type LoginData struct {
	SessionID             string    `json:"session_id"`
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time `json:"refrsh_token_expires_at"`
	Login                 string    `json:"login"`
}

type RenewData struct {
	AccessToken          string
	AccessTokenExpiresAt time.Time
}

type AuthorizationData struct {
	ID      int32
	Login   string
	IsAdmin bool
}

type User struct {
	ID          int32
	Name        string
	Description string
}
