package service

import (
	"context"
	"github.com/rs/zerolog"
	"livebets/parse_betcenter/cmd/config"
	"livebets/parse_betcenter/internal/api"
	"livebets/parse_betcenter/internal/entity"
	"livebets/parse_betcenter/internal/parse"
	"livebets/parse_betcenter/internal/sender"
	"sync"
	"time"
)

type GeneralService struct {
	api    *api.API
	sender *sender.Sender
	data   map[int64]*entity.ResponseGame
	logger *zerolog.Logger
}

func New(
	api *api.API,
	sender *sender.Sender,
	logger *zerolog.Logger,
) *GeneralService {
	data := make(map[int64]*entity.ResponseGame)
	return &GeneralService{
		api:    api,
		sender: sender,
		data:   data,
		logger: logger,
	}
}

func (s *GeneralService) Run(ctx context.Context, cfg config.APIConfig, wg *sync.WaitGroup) {
	defer wg.Done()

	ticker := time.NewTicker(time.Duration(cfg.Interval) * time.Second)
	defer ticker.Stop()

	sportFilter := makeSportFilter(cfg.SportConfig)

	for {
		select {
		case <-ticker.C:
			matches, err := s.api.GetAllMatches()
			if err != nil {
				s.logger.Error().Err(err).Msg("[Service.Run] error get all matches.")
			}

			for _, match := range matches {

				if _, ok := sportFilter[match.Sport]; !ok {
					continue
				}

				responseGame := parse.BetcenterToResponseGame(match)

				err := s.sender.SendMessage(ctx, *responseGame)
				if err != nil {
					s.logger.Error().Err(err).Msgf("[Service.Run] error send message.")
				}
			}

		case <-ctx.Done():
			return
		}
	}
}

func makeSportFilter(sportConfig config.SportConfig) map[int64]entity.SportName {
	filter := make(map[int64]entity.SportName)

	if sportConfig.Football {
		filter[1] = entity.SportSoccer
	}

	if sportConfig.Tennis {
		filter[2] = entity.SportTennis
	}

	if sportConfig.Basketball {
		filter[12] = entity.SportBasketball
	}

	/*
		if sportConfig.Volleyball {
			filter[23] = entity.SportVolleyball
		}

		if sportConfig.Hockey {
			filter[10] = entity.SportHockey
		}
	*/

	return filter
}
