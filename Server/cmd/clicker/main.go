package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_logger "github.com/ilez0660/Golangclicker/Server/internal/core/logger"
	core_postgres_pool "github.com/ilez0660/Golangclicker/Server/internal/core/repository/postgres/pool"
	core_redis_client "github.com/ilez0660/Golangclicker/Server/internal/core/repository/redis"
	core_http_middleware "github.com/ilez0660/Golangclicker/Server/internal/core/transport/http/middleware"
	core_http_server "github.com/ilez0660/Golangclicker/Server/internal/core/transport/http/server"

	counter_repository_postgres "github.com/ilez0660/Golangclicker/Server/internal/features/counter/repository/postgres"
	counter_service "github.com/ilez0660/Golangclicker/Server/internal/features/counter/servic"
	counter_transport_http "github.com/ilez0660/Golangclicker/Server/internal/features/counter/transport/http"

	users_repository_postgres "github.com/ilez0660/Golangclicker/Server/internal/features/users/repository/postgres"
	users_repository_redis "github.com/ilez0660/Golangclicker/Server/internal/features/users/repository/redis"
	users_service "github.com/ilez0660/Golangclicker/Server/internal/features/users/servic"
	users_transport_http "github.com/ilez0660/Golangclicker/Server/internal/features/users/transport/http"

	"go.uber.org/zap"
)

func main() {
	sessionTTL := 24 * time.Hour

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("initializing postgres connection pool")

	pool, err := core_postgres_pool.NewConnectionPool(
		ctx,
		core_postgres_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}
	defer pool.Close()

	config, err := core_redis_client.NewRedisClient(
		ctx,
		core_redis_client.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init redis client", zap.Error(err))
	}
	defer config.Close()

	logger.Debug("initializing feature", zap.String("feature", "users"))

	usersRepository := users_repository_postgres.NewUsersRepository(pool)
	sessionRepository := users_repository_redis.NewRedisRepository(config)

	userService := users_service.NewUsersService(
		usersRepository,
		sessionRepository,
		sessionTTL,
	)

	usersTransportHTTP := users_transport_http.NewUsersHTTPHandler(
		userService,
		sessionTTL,
	)

	logger.Debug("initializing feature", zap.String("feature", "counter"))

	counterRepository := counter_repository_postgres.NewCounterRepository(pool)

	counterService := counter_service.NewCounterService(
		counterRepository,
	)

	counterTransportHTTP := counter_transport_http.NewCounterHTTPHandler(
		counterService,
		userService,
	)

	logger.Debug("initializing HTTP server")

	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Panic(),
		core_http_middleware.Trace(),
	)

	apiVersionRouter := core_http_server.NewAPIVersionRouter(
		core_http_server.ApiVersion1,
	)

	apiVersionRouter.RegisterRoutes(usersTransportHTTP.Routes()...)
	apiVersionRouter.RegisterRoutes(counterTransportHTTP.Routes()...)

	httpServer.RegisterAPIRouters(apiVersionRouter)

	httpServer.RegisterWebUI("./Client/Project")

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}
