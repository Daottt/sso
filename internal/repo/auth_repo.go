package repo

import (
	"context"
	"database/sql"

	"sso/internal/db/gen"
)

type AuthRepository interface {
	GetUserAuth(ctx context.Context, login string) (db.UsersAuth, error)
	Register(ctx context.Context, user db.CreateUserAuthParams) (db.User, error)
	GetSessionByID(ctx context.Context, id string) (db.Session, error)
	CreateSession(ctx context.Context, session db.CreateSessionParams) (db.Session, error)
	RevokeSession(ctx context.Context, accessToken string) error
	RevokeAllSessions(ctx context.Context, login string) error
	RenewSession(ctx context.Context, id string, accessToken string) error
}

type authRepository struct {
	db      *sql.DB
	queries *db.Queries
}

func NewAuthRepository(db *sql.DB, queries *db.Queries) AuthRepository {
	return &authRepository{db: db, queries: queries}
}

func (r *authRepository) GetUserAuth(ctx context.Context, login string) (db.UsersAuth, error) {
	user, err := r.queries.GetUserAuth(ctx, login)
	if err != nil {
		if err == sql.ErrNoRows {
			return db.UsersAuth{}, ErrNotFound
		}
		return db.UsersAuth{}, err
	}
	return user, nil
}

func (r *authRepository) GetSessionByID(ctx context.Context, id string) (db.Session, error) {
	session, err := r.queries.GetSession(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return db.Session{}, ErrNotFound
		}
		return db.Session{}, err
	}
	return session, nil
}

func (r *authRepository) CreateSession(ctx context.Context, session db.CreateSessionParams) (db.Session, error) {
	createdSession, err := r.queries.CreateSession(ctx, session)
	if err != nil {
		return db.Session{}, err
	}
	return createdSession, nil
}

func (r *authRepository) RenewSession(ctx context.Context, id string, accessToken string) error {
	return r.queries.RenewSession(ctx, db.RenewSessionParams{ID: id, AccessToken: accessToken})
}

func (r *authRepository) RevokeSession(ctx context.Context, accessToken string) error {
	return r.queries.RevokeSession(ctx, accessToken)
}

func (r *authRepository) RevokeAllSessions(ctx context.Context, login string) error {
	return r.queries.RevokeSessionsByLogin(ctx, login)
}

func (r *authRepository) Register(ctx context.Context, user db.CreateUserAuthParams) (db.User, error) {
	exists, err := r.queries.CheckLoginExists(ctx, user.Login)
	if err != nil {
		return db.User{}, err
	}
	if exists {
		return db.User{}, ErrLoginTaken
	}

	tx, err := r.db.Begin()
	if err != nil {
		return db.User{}, err
	}
	defer tx.Rollback()
	qtx := r.queries.WithTx(tx)

	createdUser, err := qtx.CreateUser(ctx, db.CreateUserParams{Name: user.Login})
	if err != nil {
		return db.User{}, err
	}

	user.UserID = createdUser.ID
	err = qtx.CreateUserAuth(ctx, user)
	if err != nil {
		return db.User{}, err
	}

	return createdUser, tx.Commit()
}
