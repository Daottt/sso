package repo

import (
	"context"
	"database/sql"

	"sso/internal/db/gen"
)

type UserRepository interface {
	GetUserByID(ctx context.Context, id int32) (db.User, error)
	UpdateUser(ctx context.Context, user db.UpdateUserParams) error
	DeleteUser(ctx context.Context, id int32) error
}

type userRepository struct {
	db      *sql.DB
	queries *db.Queries
}

func NewUserRepository(db *sql.DB, queries *db.Queries) UserRepository {
	return &userRepository{db: db, queries: queries}
}

func (r *userRepository) GetUserByID(ctx context.Context, id int32) (db.User, error) {
	user, err := r.queries.GetUser(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return db.User{}, ErrNotFound
		}
		return db.User{}, err
	}
	return user, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, user db.UpdateUserParams) error {
	return r.queries.UpdateUser(ctx, user)
}

func (r *userRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.queries.DeletUser(ctx, id)
}
