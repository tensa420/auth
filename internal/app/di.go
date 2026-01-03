package app

import (
	"auth/internal/cache"
	"auth/internal/cache/cache_repository"
	"auth/internal/repository"
	repository2 "auth/internal/repository/repository"
	"auth/internal/server/server"
	usecase2 "auth/internal/usecase"
	"auth/internal/usecase/usecase"
	"auth/pkg/auth"
	cache2 "auth/platform/cache"
	redis2 "auth/platform/cache/redis"
	"context"
	"log"
	"os"

	"github.com/gomodule/redigo/redis"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type DiContainer struct {
	cache   cache.AuthServiceCache
	repo    repository.AuthServiceRepository
	srv     auth.AuthServiceServer
	usecase usecase2.AuthServiceUsecase

	pool        *pgxpool.Pool
	redisPool   *redis.Pool
	redisClient cache2.RedisClient
}

func NewDiContainer() *DiContainer {
	return &DiContainer{}
}

func (d *DiContainer) NewServer(ctx context.Context) auth.AuthServiceServer {
	if d.srv == nil {
		d.srv = server.NewServer(d.NewUsecase(ctx))
	}
	return d.srv
}
func (d *DiContainer) NewUsecase(ctx context.Context) usecase2.AuthServiceUsecase {
	if d.usecase == nil {
		d.usecase = usecase.NewAuthServiceUsecase(d.NewCache(ctx), d.NewRepository(ctx))
	}
	return d.usecase
}

func (d *DiContainer) NewCache(ctx context.Context) cache.AuthServiceCache {
	if d.cache == nil {
		d.cache = cache_repository.NewAuthServiceCacheRepository(d.redisClient)
	}
	return d.cache
}
func (d *DiContainer) NewRedisClient(ctx context.Context) cache2.RedisClient {
	if d.redisClient == nil {
		d.redisClient = redis2.NewClient(d.RedisPool(ctx), 10)
	}
	return d.redisClient
}
func (d *DiContainer) NewRepository(ctx context.Context) repository.AuthServiceRepository {
	if d.repo == nil {
		d.repo = repository2.NewAuthServiceRepository(d.NewPgxPool(ctx))
	}
	return d.repo
}
func (d *DiContainer) NewPgxPool(ctx context.Context) *pgxpool.Pool {
	if d.pool == nil {
		err := godotenv.Load(".env")
		if err != nil {
			log.Fatal("Error loading .env file")
		}
		pool, err := pgxpool.New(ctx, os.Getenv("DB_URI"))
		if err != nil {
			log.Fatal(err)
		}
		d.pool = pool
	}
	return d.pool
}

func (d *DiContainer) RedisPool(ctx context.Context) *redis.Pool {
	if d.redisPool == nil {
		d.redisPool = &redis.Pool{
			MaxIdle:     10,
			IdleTimeout: 10,
			DialContext: func(ctx context.Context) (redis.Conn, error) {
				return redis.DialContext(ctx, "tcp", "6380:6380")
			},
		}
	}

	return d.redisPool
}
