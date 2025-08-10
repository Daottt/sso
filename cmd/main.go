package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"sso/internal/configs"
	app "sso/internal/grpc"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)
	err := godotenv.Load(".env")
	if err != nil {
		slog.Debug(".env file not found")
	}

	config := configs.NewConfig()

	db, err := sql.Open("postgres", config.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		panic(err)
	}

	SchemaPath := config.SchemaPath
	schema, err := os.ReadFile(SchemaPath)
	if err != nil {
		panic(err)
	}
	_, err = db.Exec(string(schema))
	if err != nil {
		panic(err)
	}

	app := app.NewApp(config, db)
	go func() {
		lis, err := net.Listen("tcp", config.GRPC.Address)
		if err != nil {
			panic(err)
		}
		slog.Info(fmt.Sprintf("Server started on: http://%s", config.GRPC.Address))
		if err := app.Serve(lis); err != nil {
			panic(err)
		}
	}()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	<-signalChan

	app.GracefulStop()
	slog.Info("Shutting down")
}
