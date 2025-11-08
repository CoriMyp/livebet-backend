package main

import (
	"context"
	"livebets/parse_betcenter/cmd/config"
	"livebets/parse_betcenter/internal/api"
	"livebets/parse_betcenter/internal/sender"
	"livebets/parse_betcenter/internal/service"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/rs/zerolog"
)

func main() {
	ctx, cancelFunc := context.WithCancel(context.Background())

	// Init config
	logger := zerolog.New(os.Stderr).With().Timestamp().Logger()
	appConfig, err := config.ProvideAppMPConfig()
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to load app configuration")
	}

	// Режим healthcheck для docker-compose (запуск: /application --healthcheck)
	if len(os.Args) > 1 && os.Args[1] == "--healthcheck" {
		healthCheck(appConfig.Port, &logger)
		return
	}

	logger.Info().Msg(">> Starting Parse_Betcenter")

	api := api.New(appConfig.APIConfig)

	sender := sender.New(appConfig.SenderConfig)

	service := service.New(api, sender, &logger)

	wg := &sync.WaitGroup{}
	wg.Add(1)
	go service.Run(ctx, appConfig.APIConfig, wg)

	http.HandleFunc("/health", HealthCheckHandler)
	if err := http.ListenAndServe(":"+appConfig.Port, nil); err != nil {
		logger.Fatal().Err(err).Msg("failed to start server")
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	cancelFunc()
	wg.Wait()

	logger.Info().Msg(">> Stopping Parse_Betcenter")
}

func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

func healthCheck(port string, logger *zerolog.Logger) {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://:" + port + "/health")
	if err != nil {
		logger.Fatal().Err(err).Msg("health check failed")
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		logger.Info().Msg("health check passed")
	} else {
		logger.Fatal().Msgf("health check failed. Status code: %d ", resp.StatusCode)
	}
}
