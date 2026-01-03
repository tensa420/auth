package main

import (
	app2 "auth/internal/app"
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	app, err := app2.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	err = app.RunGRPCServer(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
