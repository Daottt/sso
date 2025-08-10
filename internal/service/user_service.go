package service

import (
	"context"
	"database/sql"

	db "sso/internal/db/gen"
	"sso/internal/repo"
	"sso/pkg/token"
)

type UserService interface {
	GetByID(ctx context.Context, id int32) (User, error)
	Update(ctx context.Context, token string, id int32, name string, description string) error
	Delete(ctx context.Context, token string, id int32) error
}

type userService struct {
	repo       repo.UserRepository
	tokenMaker *token.JWTMaker
}

func NewUserService(repository repo.UserRepository, tokenMaker *token.JWTMaker) UserService {
	return &userService{repo: repository, tokenMaker: tokenMaker}
}

func (s *userService) GetByID(ctx context.Context, id int32) (User, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		if err == repo.ErrNotFound {
			return User{}, ErrNotFound
		} else {
			return User{}, err
		}
	}
	return User{ID: user.ID, Name: user.Name, Description: user.Description.String}, nil
}

func (s *userService) Update(ctx context.Context, token string, id int32, name string, description string) error {
	claims, err := VerifyClaims(token, s.tokenMaker)
	if err != nil {
		return ErrInvalidToken
	}
	if !claims.IsAdmin && claims.ID != id {
		return ErrNotOwner
	}

	err = s.repo.UpdateUser(ctx, db.UpdateUserParams{
		ID:          id,
		Name:        name,
		Description: sql.NullString{String: description, Valid: description != ""},
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *userService) Delete(ctx context.Context, token string, id int32) error {
	claims, err := VerifyClaims(token, s.tokenMaker)
	if err != nil {
		return ErrInvalidToken
	}
	if !claims.IsAdmin && claims.ID != id {
		return ErrNotOwner
	}

	err = s.repo.DeleteUser(ctx, id)
	if err != nil {
		if err == repo.ErrNotFound {
			return ErrNotFound
		}
		return err
	}

	return nil
}
