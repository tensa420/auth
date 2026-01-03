package app

import (
	"auth/internal/repository/repository"
	"auth/pkg/auth"
	"context"
	"log"
	"net"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type App struct {
	di       *DiContainer
	grpcServ *grpc.Server
	listener net.Listener
}

func New(ctx context.Context) (*App, error) {
	a := &App{}

	err := a.initDeps(ctx)
	if err != nil {
		return nil, err
	}

	return a, nil
}
func (a *App) initDeps(ctx context.Context) error {
	inits := []func(context.Context) error{
		a.initDI,
		a.initGRPCServer,
		a.initMigrator,
		a.InitListener,
	}

	for _, f := range inits {
		err := f(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
func (a *App) initDI(ctx context.Context) error {
	a.di = NewDiContainer()
	return nil
}
func (a *App) initGRPCServer(ctx context.Context) error {
	a.grpcServ = grpc.NewServer()
	auth.RegisterAuthServiceServer(a.grpcServ, a.di.NewServer(ctx))
	reflection.Register(a.grpcServ)

	return nil
}

func (a *App) InitListener(ctx context.Context) error {
	lis, err := net.Listen("tcp", "localhost:50065")
	if err != nil {
		return err
	}
	a.listener = lis
	return nil
}

func (a *App) RunGRPCServer(ctx context.Context) error {
	log.Printf("Starting gRPC server on localhost:50065")
	err := a.grpcServ.Serve(a.listener)
	if err != nil {
		return err
	}
	return nil
}
func (a *App) initMigrator(ctx context.Context) error {
	err := godotenv.Load(".env")
	if err != nil {
		return err
	}
	conn, err := pgx.Connect(ctx, os.Getenv("DB_URI"))
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	migrations := repository.NewMigrator(stdlib.OpenDB(*conn.Config().Copy()), "./migrations")
	err = migrations.Up()
	if err != nil {
		return err
	}
	return nil
}
