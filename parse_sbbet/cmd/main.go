package main

import (
	"bufio"
	"context"
	"fmt"
	"github.com/rs/zerolog"
	"livebets/parse_sbbet/cmd/config"
	"livebets/parse_sbbet/internal/api"
	"livebets/parse_sbbet/internal/sender"
	"livebets/parse_sbbet/internal/service"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
)

func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

// Основная функция
func main() {
	ctx, cancelFunc := context.WithCancel(context.Background())

	// Init config
	logger := zerolog.New(os.Stderr).With().Timestamp().Logger()
	logger.Info().Msg(">> Starting Parse_Sbbet")
	appConfig, err := config.ProvideAppMPConfig()
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to load app configuration")
	}

	api := api.New(appConfig.APIConfig)

	sender := sender.New(appConfig.SenderConfig)

	service := service.New(api, sender, &logger)

	if appConfig.APIConfig.AskHomeTeamName {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Enter home team name: ")
		homeTeamName, err := reader.ReadString('\n')
		if err != nil {
			logger.Fatal().Err(err).Msg("failed to read home team name")
		}
		fmt.Println("Home team name:", homeTeamName)
		service.HomeTeamName = strings.Trim(homeTeamName, "\n")
	}

	service.PrintParsedData = appConfig.APIConfig.PrintParsedData
	service.PrintUnparsedData = appConfig.APIConfig.PrintUnparsedData

	wg := &sync.WaitGroup{}

	if appConfig.ParseLive {
		logger.Info().Msg("Start parsing: Live")
		wg.Add(1)
		go service.RunLive(ctx, appConfig.APIConfig, wg)
	} else {
		logger.Info().Msg("Start parsing: Prematch")
		wg.Add(1)
		go service.RunPreMatch(ctx, appConfig.APIConfig, wg)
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

	cancelFunc()

	wg.Wait()

	if err = server.Shutdown(context.Background()); err != nil {
		logger.Fatal().Err(err).Msg("failed to stop server")
	}

	logger.Info().Msg(">> Stopping Parse_Sbbet")
}
