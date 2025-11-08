package main

import (
	"context"
	"livebets/parse_unibet/cmd/config"
	"livebets/parse_unibet/internal/api"
	"livebets/parse_unibet/internal/sender"
	"livebets/parse_unibet/internal/service"
	"livebets/shared"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/rs/zerolog"
)

func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

func main() {
	ctx, cancelFunc := context.WithCancel(context.Background())

	// Init config
	logger := zerolog.New(os.Stderr).With().Timestamp().Logger()
	logger.Info().Msg(">> Starting Parse_Unibet")

	appConfig, err := config.ProvideAppMPConfig()
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to load app configuration")
	}

	sendChan := make(chan *shared.GameData, 50)
	defer close(sendChan)

	api := api.New(appConfig.APIConfig)
	sender := sender.New(appConfig.SenderConfig, sendChan)
	service := service.New(api, sendChan, &logger)

	wg := &sync.WaitGroup{}

	wg.Add(1)
	go sender.SendingToAnalyzer(ctx, wg)

	if appConfig.SportConfig.Football {
		wg.Add(1)
		go service.RunFootball(ctx, appConfig.APIConfig, wg)
		logger.Info().Msg("Parse: Football")
	}
	if appConfig.SportConfig.Tennis {
		wg.Add(1)
		go service.RunTennis(ctx, appConfig.APIConfig, wg)
		logger.Info().Msg("Parse: Tennis")
	}
	if appConfig.SportConfig.Basketball {
		wg.Add(1)
		go service.RunBasketball(ctx, appConfig.APIConfig, wg)
		logger.Info().Msg("Parse: Basketball")
	}

	http.HandleFunc("/health", HealthCheckHandler)

	server := &http.Server{Addr: ":" + appConfig.Port}

	go func() {
		if err = server.ListenAndServe(); err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	logger.Info().Msg("Graceful shutdown . . .")

	cancelFunc()
	wg.Wait()

	if err = server.Shutdown(context.Background()); err != nil {
		logger.Fatal().Err(err).Msg("failed to stop server")
	}

	logger.Info().Msg(">> Stop Parse_Unibet")
}
