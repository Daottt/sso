package service

import (
	"context"
	"database/sql"

	"sso/internal/configs"
	db "sso/internal/db/gen"
	"sso/internal/repo"
	pass "sso/pkg/password"
	"sso/pkg/token"
)

type AuthService interface {
	Login(ctx context.Context, login string, password string) (LoginData, error)
	Register(ctx context.Context, login string, password string) (int32, error)
	Logout(ctx context.Context, token string) error
	Renew(ctx context.Context, token string) (RenewData, error)
	Revoke(ctx context.Context, token string) error
	Authorize(ctx context.Context, token string) (AuthorizationData, error)
}

type authService struct {
	repo       repo.AuthRepository
	tokenMaker *token.JWTMaker
	config     configs.JWTConfig
}

func NewAuthService(repository repo.AuthRepository, tokenMaker *token.JWTMaker, config configs.JWTConfig) AuthService {
	return &authService{repo: repository, tokenMaker: tokenMaker, config: config}
}

func (s *authService) Login(ctx context.Context, login string, password string) (LoginData, error) {
	userAuth, err := s.repo.GetUserAuth(ctx, login)
	if err != nil {
		if err == repo.ErrNotFound {
			return LoginData{}, ErrNotFound
		} else {
			return LoginData{}, err
		}
	}

	err = pass.CheckPasswrod(password, userAuth.PasswordHash)
	if err != nil {
		return LoginData{}, ErrNotFound
	}

	accessToken, accessClaims, err := s.tokenMaker.CreateToken(userAuth.UserID, userAuth.Login, userAuth.IsAdmin.Bool, s.config.AccessTokenDuration)
	if err != nil {
		return LoginData{}, err
	}

	refreshToken, refreshClaims, err := s.tokenMaker.CreateToken(userAuth.UserID, userAuth.Login, userAuth.IsAdmin.Bool, s.config.RefreshTokenDuration)
	if err != nil {
		return LoginData{}, err
	}

	session, err := s.repo.CreateSession(ctx, db.CreateSessionParams{
		ID:           refreshClaims.RegisteredClaims.ID,
		UserLogin:    userAuth.Login,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		IsRevoked:    false,
		ExpiresAt:    sql.NullTime{Time: refreshClaims.RegisteredClaims.ExpiresAt.Time, Valid: true},
	})
	if err != nil {
		return LoginData{}, err
	}
	//session.SessionID, data.AccessToken, data.RefreshToken, data.AccessTokenExpiresAt, data.RefreshTokenExpiresAt, data.Login
	return LoginData{
		SessionID:             session.ID,
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  accessClaims.RegisteredClaims.ExpiresAt.Time,
		RefreshTokenExpiresAt: refreshClaims.RegisteredClaims.ExpiresAt.Time,
		Login:                 userAuth.Login}, nil
}

func (s *authService) Register(ctx context.Context, login string, password string) (int32, error) {
	hash, err := pass.HashPassword(password)
	if err != nil {
		return -1, err
	}

	createdUser, err := s.repo.Register(ctx, db.CreateUserAuthParams{
		Login:        login,
		PasswordHash: hash})
	if err != nil {
		return -1, err
	}

	return createdUser.ID, nil
}

func (s *authService) Logout(ctx context.Context, token string) error {
	_, err := VerifyClaims(token, s.tokenMaker)
	if err != nil {
		return ErrInvalidToken
	}

	err = s.repo.RevokeSession(ctx, token)
	if err != nil {
		return err
	}
	return nil
}

func (s *authService) Renew(ctx context.Context, token string) (RenewData, error) {
	claims, err := VerifyClaims(token, s.tokenMaker)
	if err != nil {
		return RenewData{}, ErrInvalidToken
	}

	session, err := s.repo.GetSessionByID(ctx, claims.RegisteredClaims.ID)
	if err != nil {
		return RenewData{}, err
	}

	if session.IsRevoked {
		return RenewData{}, ErrInvalidSession
	}

	if session.UserLogin != claims.Login {
		return RenewData{}, ErrInvalidSession
	}

	accessToken, accessClaims, err := s.tokenMaker.CreateToken(claims.ID, claims.Login, claims.IsAdmin, s.config.AccessTokenDuration)
	if err != nil {
		return RenewData{}, err
	}

	err = s.repo.RenewSession(ctx, session.ID, accessToken)
	if err != nil {
		return RenewData{}, err
	}
	data := RenewData{AccessToken: accessToken, AccessTokenExpiresAt: accessClaims.RegisteredClaims.ExpiresAt.Time}
	return data, err
}

func (s *authService) Revoke(ctx context.Context, token string) error {
	claims, err := VerifyClaims(token, s.tokenMaker)
	if err != nil {
		return ErrInvalidToken
	}

	err = s.repo.RevokeAllSessions(ctx, claims.Login)
	if err != nil {
		return err
	}
	return nil
}

func (s *authService) Authorize(ctx context.Context, token string) (AuthorizationData, error) {
	claims, err := VerifyClaims(token, s.tokenMaker)
	if err != nil {
		return AuthorizationData{}, ErrInvalidToken
	}
	data := AuthorizationData{ID: claims.ID, Login: claims.Login, IsAdmin: claims.IsAdmin}
	return data, nil
}

func VerifyClaims(token string, tokenMaker *token.JWTMaker) (*token.UserClaims, error) {

	calims, err := tokenMaker.VerifyToken(token)
	if err != nil {
		return nil, err
	}
	return calims, nil
}
