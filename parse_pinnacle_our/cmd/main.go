package main

import (
	"context"
	"github.com/rs/zerolog"
	"livebets/parse_pinnacle_our/cmd/config"
	"livebets/parse_pinnacle_our/internal/api"
	"livebets/parse_pinnacle_our/internal/sender"
	"livebets/parse_pinnacle_our/internal/service"
	"livebets/parse_pinnacle_our/internal/user"
	"livebets/shared"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	ctx, cancelFunc := context.WithCancel(context.Background())

	// Init config
	logger := zerolog.New(os.Stderr).With().Timestamp().Logger()
	logger.Info().Msg(">> Starting Parse_Pinnacle_Our")
	appConfig, err := config.ProvideAppMPConfig()
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to load app configuration")
	}

	client := api.NewClient(appConfig.APIConfig)
	user := user.New(appConfig.UserConfig, client, &logger)
	api := api.New(appConfig.APIConfig, client, user)

	sendChan := make(chan *shared.GameData, 150)
	defer close(sendChan)

	sender := sender.New(appConfig.SenderConfig, sendChan)

	service := service.New(api, sendChan, &logger)

	wg := &sync.WaitGroup{}

	wg.Add(1)
	go sender.SendingToAnalyzer(ctx, wg)

	if appConfig.APIConfig.ParseLive {
		logger.Info().Msg("Start parse: Live")
	} else {
		logger.Info().Msg("Start parse: PreMatch")
	}

	wg.Add(1)
	go service.Run(ctx, appConfig.APIConfig, wg)

	http.HandleFunc("/health", HealthCheckHandler)
	http.HandleFunc("/output", sender.HandleClientConn)

	server := &http.Server{Addr: ":" + appConfig.Port}

	go func() {
		if err = server.ListenAndServe(); err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	cancelFunc()
	wg.Wait()

	if err = server.Shutdown(context.Background()); err != nil {
		logger.Fatal().Err(err).Msg("failed to stop server")
	}

	logger.Info().Msg(">> Stopping Parse_Pinnacle_Our")
}

func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}
