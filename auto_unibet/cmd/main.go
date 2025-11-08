package main

import (
	"context"
	"livebets/auto_unibet/cmd/config"
	"livebets/auto_unibet/internal/api"
	outcomeStorage "livebets/auto_unibet/internal/pair-storage"
	refreshToken "livebets/auto_unibet/internal/refresh-token"
	"livebets/auto_unibet/internal/service"
	"livebets/auto_unibet/pkg/pgsql"
	redis_client "livebets/auto_unibet/pkg/redis"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/rs/zerolog"
)

// Главная функция
func main() {

	ctx, cancelFunc := context.WithCancel(context.Background())

	// Init config
	logger := zerolog.New(os.Stderr).With().Timestamp().Logger()
	logger.Info().Msg(">> Starting Auto Unibet")
	appConfig, err := config.ProvideAppMPConfig()
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to load app configuration")
	}

	// Connect to postgres
	postgres, err := pgsql.New(appConfig.PostgresConfig.ConnectionString())
	if err != nil {
		cancelFunc()
		logger.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	logger.Info().Msg("Connected to Postgres")
	defer postgres.Close()

	// Connect to redis
	redisClient, err := redis_client.NewRedis(ctx, appConfig.RedisConfig)
	if err != nil {
		cancelFunc()
		logger.Fatal().Err(err).Msg("failed to connect to redis")
	}
	logger.Info().Msg("Connected to Redis")
	defer redisClient.Close()

	api := api.NewApiUnibet(appConfig.ApiUnibetConfig)
	defer api.Close()

	refreshService := refreshToken.NewService(appConfig.TokenRefreshConfig, api, &logger)
	outcomeStorage := outcomeStorage.NewOutcomeStorage(appConfig.OutcomeStorage)
	autoService := service.NewAutoService(appConfig.Stake, redisClient, outcomeStorage, api, &logger)

	wg := &sync.WaitGroup{}

	wg.Add(1)
	go refreshService.Run(ctx, wg)
	wg.Add(1)
	go outcomeStorage.CleanByTimeout(ctx, wg)
	wg.Add(1)
	go autoService.Run(ctx, wg)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	cancelFunc()
	wg.Wait()

	logger.Info().Msg(">> Stopping Auto Unibet")
}
