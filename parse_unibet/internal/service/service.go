package service

import (
	"context"
	"fmt"
	"livebets/parse_unibet/cmd/config"
	"livebets/parse_unibet/internal/api"
	"livebets/parse_unibet/internal/entity"
	"livebets/parse_unibet/internal/parse"
	"livebets/shared"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
)

type Service struct {
	api            *api.API
	sendChan       chan<- *shared.GameData
	footballData   map[int64]*shared.GameData
	tennisData     map[int64]*shared.GameData
	basketballData map[int64]*shared.GameData
	logger         *zerolog.Logger
}

func New(
	api *api.API,
	sendChan chan<- *shared.GameData,
	logger *zerolog.Logger,
) *Service {
	return &Service{
		api:            api,
		sendChan:       sendChan,
		footballData:   make(map[int64]*shared.GameData, 32),
		tennisData:     make(map[int64]*shared.GameData, 32),
		basketballData: make(map[int64]*shared.GameData, 32),
		logger:         logger,
	}
}

func (s *Service) RunFootball(ctx context.Context, cfg config.APIConfig, wg *sync.WaitGroup) {
	defer wg.Done()

	sportID := entity.FootballID

	matchInterval := time.Duration(cfg.IntervalMatch) * time.Second
	matchTicker := time.NewTicker(matchInterval)
	defer matchTicker.Stop()

	oddsInterval := time.Duration(cfg.IntervalODDS) * time.Second
	oddsTicker := time.NewTicker(oddsInterval)
	defer oddsTicker.Stop()

	for {
		select {
		case <-matchTicker.C:
			events := s.getAllEvents(sportID)

			for _, event := range events {
				s.footballData[event.EventInfo.ID] = eventToGameData(event)
			}

		case <-oddsTicker.C:
			start := time.Now()

			matchesWg := &sync.WaitGroup{}

			var matchCounter int32

			for _, fMatch := range s.footballData {
				matchesWg.Add(1)

				go func(match *shared.GameData) {
					defer matchesWg.Done()

					event, err := s.api.GetEventOdds(match.Pid)
					if err != nil {
						s.logger.Error().Err(err).Msgf("[Service.Run] error get match odds. sportID - %s", sportID)
						return
					}
					if len(event.BetOffers) == 0 {
						return
					}

					resGame, ok := s.footballData[event.EventId]
					if !ok {
						return
					}

					resGame = parse.Football(resGame, event)

					s.sendChan <- resGame

					atomic.AddInt32(&matchCounter, 1)
				}(fMatch)
			}

			matchesWg.Wait()
			elapsed := time.Since(start)

			s.logger.Info().Msgf("%s: В анализатор отправлено %d матчей за %s", sportID, matchCounter, elapsed)

		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) RunTennis(ctx context.Context, cfg config.APIConfig, wg *sync.WaitGroup) {
	defer wg.Done()

	sportID := entity.TennisID

	matchInterval := time.Duration(cfg.IntervalMatch) * time.Second
	matchTicker := time.NewTicker(matchInterval)
	defer matchTicker.Stop()

	oddsInterval := time.Duration(cfg.IntervalODDS) * time.Second
	oddsTicker := time.NewTicker(oddsInterval)
	defer oddsTicker.Stop()

	for {
		select {
		case <-matchTicker.C:
			events := s.getAllEvents(sportID)

			for _, event := range events {
				s.tennisData[event.EventInfo.ID] = eventToGameData(event)
			}

		case <-oddsTicker.C:
			start := time.Now()

			matchesWg := &sync.WaitGroup{}

			var matchCounter int32

			for _, fMatch := range s.tennisData {
				matchesWg.Add(1)

				go func(match *shared.GameData) {
					defer matchesWg.Done()

					event, err := s.api.GetEventOdds(match.Pid)
					if err != nil {
						s.logger.Error().Err(err).Msgf("[Service.Run] error get match odds. sportID - %s", sportID)
						return
					}
					if len(event.BetOffers) == 0 {
						return
					}

					resGame, ok := s.tennisData[event.EventId]
					if !ok {
						return
					}

					resGame = parse.Tennis(resGame, event)

					s.sendChan <- resGame

					atomic.AddInt32(&matchCounter, 1)
				}(fMatch)
			}

			matchesWg.Wait()
			elapsed := time.Since(start)

			s.logger.Info().Msgf("%s: В анализатор отправлено %d матчей за %s", sportID, matchCounter, elapsed)

		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) RunBasketball(ctx context.Context, cfg config.APIConfig, wg *sync.WaitGroup) {
	defer wg.Done()

	sportID := entity.BasketballID

	matchInterval := time.Duration(cfg.IntervalMatch) * time.Second
	matchTicker := time.NewTicker(matchInterval)
	defer matchTicker.Stop()

	oddsInterval := time.Duration(cfg.IntervalODDS) * time.Second
	oddsTicker := time.NewTicker(oddsInterval)
	defer oddsTicker.Stop()

	for {
		select {
		case <-matchTicker.C:
			events := s.getAllEvents(sportID)

			for _, event := range events {
				s.basketballData[event.EventInfo.ID] = eventToGameData(event)
			}

		case <-oddsTicker.C:
			start := time.Now()

			matchesWg := &sync.WaitGroup{}

			var matchCounter int32

			for _, fMatch := range s.basketballData {
				matchesWg.Add(1)

				go func(match *shared.GameData) {
					defer matchesWg.Done()

					event, err := s.api.GetEventOdds(match.Pid)
					if err != nil {
						s.logger.Error().Err(err).Msgf("[Service.Run] error get match odds. sportID - %s", sportID)
						return
					}
					if len(event.BetOffers) == 0 {
						return
					}

					resGame, ok := s.basketballData[event.EventId]
					if !ok {
						return
					}

					resGame = parse.Basketball(resGame, event)

					s.sendChan <- resGame

					atomic.AddInt32(&matchCounter, 1)
				}(fMatch)
			}

			matchesWg.Wait()
			elapsed := time.Since(start)

			s.logger.Info().Msgf("%s: В анализатор отправлено %d матчей за %s", sportID, matchCounter, elapsed)

		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) getAllEvents(sportID entity.SportId) []*entity.Event {
	start := time.Now()

	events, err := s.api.GetAllEvents(sportID)
	if err != nil {
		s.logger.Error().Err(err).Msgf("[Service.Run] error get all matches. sportID - %s", sportID)
		return nil
	}

	elapsed := time.Since(start)
	s.logger.Info().Msgf("%s: Время получения данных о всех матчах: %s", sportID, elapsed)

	return events
}

func eventToGameData(event *entity.Event) *shared.GameData {
	homeScore, _ := strconv.ParseFloat(event.LiveData.Score.Home, 64)
	awayScore, _ := strconv.ParseFloat(event.LiveData.Score.Away, 64)

	leagueName := event.EventInfo.LeagueName
	if len(event.EventInfo.Path) >= 3 {
		leagueName = event.EventInfo.Path[1].EnglishName + " " + event.EventInfo.Path[2].EnglishName
	}

	gameData := &shared.GameData{
		Pid:        event.EventInfo.ID,
		LeagueName: leagueName,
		HomeName:   event.EventInfo.HomeName,
		AwayName:   event.EventInfo.AwayName,
		MatchId:    fmt.Sprintf("%d", event.EventInfo.ID),

		HomeScore: homeScore,
		AwayScore: awayScore,

		Raw: entity.EventRaw{
			Path: event.EventInfo.Path,
		},
	}

	return gameData
}
