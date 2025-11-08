package refreshToken

import (
	"context"
	"livebets/auto_unibet/cmd/config"
	"livebets/auto_unibet/internal/api"
	"livebets/auto_unibet/internal/tglogs"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

type RefreshService struct {
	logger *zerolog.Logger
	api    *api.ApiUnibet
	cfg    config.TokenRefreshConfig
}

func NewService(
	cfg config.TokenRefreshConfig,
	api *api.ApiUnibet,
	logger *zerolog.Logger,
) *RefreshService {
	return &RefreshService{
		api:    api,
		logger: logger,
		cfg:    cfg,
	}
}

func (r *RefreshService) Run(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	r.logger.Info().Msgf("[RefreshTokenService] Begin process of refreshing token")

	refreshCookiesTicker := time.NewTicker(time.Duration(r.cfg.CookiesInterval) * time.Minute)
	defer refreshCookiesTicker.Stop()

	refreshTokenTicker := time.NewTicker(time.Duration(r.cfg.TokenInterval) * time.Minute)
	defer refreshTokenTicker.Stop()

	// refreshing token on startup
	err := r.api.RefreshCookies()
	if err != nil {
		tglogs.LogToTG("[RefreshTokenService] error refreshing cookies: " + err.Error())
		r.logger.Fatal().Msgf("[RefreshTokenService] error refreshing cookies: %v", err)
	} else {
		loginData, err := r.api.RefreshAuthToken()
		if err != nil {
			tglogs.LogToTG("[RefreshTokenService] error refreshing auth token: " + err.Error())
			r.logger.Fatal().Msgf("[RefreshTokenService] error refreshing auth token: %v", err)
		} else {
			err = r.api.RefreshToken(loginData)
			if err != nil {
				tglogs.LogToTG("[RefreshTokenService] error refreshing token: " + err.Error())
				r.logger.Fatal().Msgf("[RefreshTokenService] error refreshing token: %v", err)
			} else {
				r.logger.Info().Msg("[RefreshTokenService] Token refreshed successfully")
			}
		}
	}

	// then refteshing tokens on intervals
	for {
		select {
		case <-refreshCookiesTicker.C:
			err := r.api.RefreshCookies()
			if err != nil {
				tglogs.LogToTG("[RefreshTokenService] error refreshing cookies: " + err.Error())
				r.logger.Error().Msgf("[RefreshTokenService] error refreshing cookies: %v", err)
			} else {
				r.logger.Info().Msg("[RefreshTokenService] Cookies refreshed successfully")
			}

		case <-refreshTokenTicker.C:
			loginData, err := r.api.RefreshAuthToken()
			if err != nil {
				tglogs.LogToTG("[RefreshTokenService] error refreshing auth token: " + err.Error())
				r.logger.Fatal().Msgf("[RefreshTokenService] error refreshing auth token: %v", err)

			} else if loginData != nil {
				err = r.api.RefreshToken(loginData)

				if err != nil {
					tglogs.LogToTG("[RefreshTokenService] error refreshing token: " + err.Error())
					r.logger.Fatal().Msgf("[RefreshTokenService] error refreshing token: %v", err)
				} else {
					r.logger.Info().Msg("[RefreshTokenService] Token refreshed successfully")
				}
			}

		case <-ctx.Done():
			refreshCookiesTicker.Stop()
			refreshTokenTicker.Stop()
			r.logger.Info().Msgf("[RefreshTokenService] Process of refreshing token stopped")
			return
		}
	}
}
