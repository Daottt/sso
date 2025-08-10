package grpc

import (
	"database/sql"

	"google.golang.org/grpc"

	"sso/internal/configs"
	"sso/internal/db/gen"
	"sso/internal/grpc/auth"
	_ "sso/internal/grpc/user"
	"sso/internal/repo"
	"sso/internal/service"
	"sso/pkg/token"
)

func NewApp(config configs.Config, dbCon *sql.DB) *grpc.Server {
	server := grpc.NewServer()

	querys := db.New(dbCon)

	authService := service.NewAuthService(repo.NewAuthRepository(dbCon, querys), token.NewJWTMaker(config.JWT.SecretKey), config.JWT)
	auth.Register(server, authService)

	//user register
	return server
}
