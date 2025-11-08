package service

import (
	"context"
	"fmt"
	"livebets/parse_pinnacle_our/cmd/config"
	"livebets/parse_pinnacle_our/internal/api"
	"livebets/parse_pinnacle_our/internal/entity"
	"livebets/parse_pinnacle_our/internal/parse"
	"livebets/shared"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

type Service struct {
	api            *api.API
	sendChan       chan<- *shared.GameData
	tennisData     map[int64]*entity.ResponseGame
	sportData      map[int64]*entity.ResponseGame
	sportDataMutex sync.RWMutex
	logger         *zerolog.Logger
}

func New(
	api *api.API,
	sendChan chan<- *shared.GameData,
	logger *zerolog.Logger,
) *Service {
	sportData := make(map[int64]*entity.ResponseGame, 4096)
	tennisData := make(map[int64]*entity.ResponseGame)
	return &Service{
		api:        api,
		sendChan:   sendChan,
		sportData:  sportData,
		tennisData: tennisData,
		logger:     logger,
	}
}

const (
	LIVE_MODE     = "1"
	PREMATCH_MODE = "0"
)

func (s *Service) Run(ctx context.Context, cfg config.APIConfig, wg *sync.WaitGroup) {
	defer wg.Done()

	if cfg.SportConfig.Football {
		wg.Add(1)
		go s.runSport(ctx, cfg, entity.FootballID, wg)
	}
	if cfg.SportConfig.Tennis {
		wg.Add(1)
		go s.runTennis(ctx, cfg, entity.TennisID, wg)
	}
	if cfg.SportConfig.Basketball {
		wg.Add(1)
		go s.runSport(ctx, cfg, entity.BasketballID, wg)
	}
}

func (s *Service) runSport(ctx context.Context, cfg config.APIConfig, sportID entity.SportId, wg *sync.WaitGroup) {
	defer wg.Done()

	eventsInterval := time.Duration(cfg.Live.EventsInterval) * time.Second
	oddsInterval := time.Duration(cfg.Live.OddsInterval) * time.Second
	isLive := LIVE_MODE
	if !cfg.ParseLive {
		eventsInterval = time.Duration(cfg.Prematch.EventsInterval) * time.Second
		oddsInterval = time.Duration(cfg.Prematch.OddsInterval) * time.Second
		isLive = PREMATCH_MODE
	}

	eventsTicker := time.NewTicker(eventsInterval)
	defer eventsTicker.Stop()

	oddsTicker := time.NewTicker(oddsInterval)
	defer oddsTicker.Stop()

	// User login
	_, _ = s.api.GetEvents(sportID)

	for {
		select {
		case <-eventsTicker.C:
			start := time.Now()

			events, err := s.api.GetEvents(sportID)
			if err != nil {
				s.logger.Error().Err(err).Msgf("[Service.Run] error get events. sportID - %d", sportID)
				continue
			}

			elapsed := time.Since(start)
			s.logger.Info().Msgf("SportID: %2d. Время получения данных для %d матчей: %s", sportID, len(events), elapsed)

			s.sportDataMutex.Lock()
			for _, event := range events {
				if event.Restriction == "forbidden" {
					continue
				}
				if event.Units == "Corners" {
					continue
				}
				gameData := &entity.ResponseGame{}
				gameData.Pid = event.Id
				gameData.LeagueName = event.League.Name
				gameData.MatchId = fmt.Sprintf("%d", event.Id)
				gameData.ParentId = event.ParentId

				for _, team := range event.Teams {
					switch team.Alignment {
					case "home":
						gameData.HomeName = team.Name
						gameData.HomeScore = team.State.Score
					case "away":
						gameData.AwayName = team.Name
						gameData.AwayScore = team.State.Score
					}
				}
				s.sportData[event.Id] = gameData

				if event.ParentId == 0 {
					// This is parent event
					s.sportData[event.Id].ParentId = event.Id
					continue
				}

				// Add parent event and normalize team names
				if _, ok := s.tennisData[event.ParentId]; !ok {
					gameData = &entity.ResponseGame{}
					gameData.Pid = event.ParentId
					gameData.LeagueName = event.League.Name
					gameData.MatchId = fmt.Sprintf("%d", event.ParentId)
					gameData.ParentId = 0

					for _, team := range event.Teams {
						switch team.Alignment {
						case "home":
							gameData.HomeName = team.Name
							gameData.HomeScore = team.State.Score
						case "away":
							gameData.AwayName = team.Name
							gameData.AwayScore = team.State.Score
						}
					}
					s.sportData[event.ParentId] = gameData
				}
				// fmt.Printf("%.0f:%.0f %s vs %s. League: %s. Status: %s\n", gameData.HomeScore, gameData.AwayScore, gameData.HomeName, gameData.AwayName, gameData.LeagueName, event.Restriction)
			}
			s.sportDataMutex.Unlock()

		case <-oddsTicker.C:
			start := time.Now()

			oddsData, err := s.api.GetOdds(sportID, isLive)
			if err != nil {
				s.logger.Error().Err(err).Msgf("[Service.Run] error get odds. sportID - %d", sportID)
				continue
			}

			// Clear previous odds
			for _, gameData := range s.sportData {
				gameData.Periods = nil
			}

			// Parse
			for _, odd := range oddsData {
				gameData, ok := s.sportData[odd.EventId]
				if !ok {
					continue
				}

				switch sportID {
				case entity.FootballID:
					parse.Football(gameData, odd)
				case entity.BasketballID:
					parse.Basketball(gameData, odd)
				}
			}

			results := make(map[int64]*shared.GameData, 0)

			for _, event := range s.sportData {
				children, ok := s.sportData[event.Pid]
				if !ok {
					continue
				}
				parent, ok := s.sportData[children.ParentId]
				if !ok {
					continue
				}
				if _, ok = results[children.ParentId]; !ok {
					results[children.ParentId] = &shared.GameData{
						Pid:        parent.Pid,
						LeagueName: parse.NormalizeFootballLeague(parent.LeagueName),
						HomeName:   parse.NormalizeFootballTeam(parent.HomeName),
						AwayName:   parse.NormalizeFootballTeam(parent.AwayName),
						MatchId:    parent.MatchId,
						HomeScore:  children.HomeScore,
						AwayScore:  children.AwayScore,
						SportName:  shared.SOCCER,
						Periods:    children.Periods,
					}
				}
			}

			// Send
			eventCounter := 0
			for _, gameData := range results {
				if len(gameData.Periods) == 0 {
					continue
				}
				gameData.IsLive = cfg.ParseLive

				s.sendChan <- gameData
				// printEvent(gameData)
				eventCounter++

				//fmt.Printf("%.0f:%.0f %s vs %s. League: %s\n", gameData.HomeScore, gameData.AwayScore, gameData.HomeName, gameData.AwayName, gameData.LeagueName)
			}

			s.logger.Info().Msgf("SportID: %2d. В анализатор отправлено %d матчей за %s", sportID, eventCounter, time.Since(start))

		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) runTennis(ctx context.Context, cfg config.APIConfig, sportID entity.SportId, wg *sync.WaitGroup) {
	defer wg.Done()

	eventsInterval := time.Duration(cfg.Live.EventsInterval) * time.Second
	oddsInterval := time.Duration(cfg.Live.OddsInterval) * time.Second
	isLive := LIVE_MODE
	if !cfg.ParseLive {
		eventsInterval = time.Duration(cfg.Prematch.EventsInterval) * time.Second
		oddsInterval = time.Duration(cfg.Prematch.OddsInterval) * time.Second
		isLive = PREMATCH_MODE
	}

	eventsTicker := time.NewTicker(eventsInterval)
	defer eventsTicker.Stop()

	oddsTicker := time.NewTicker(oddsInterval)
	defer oddsTicker.Stop()

	for {
		select {
		case <-eventsTicker.C:
			start := time.Now()

			events, err := s.api.GetEvents(sportID)
			if err != nil {
				s.logger.Error().Err(err).Msgf("[Service.Run] error get events. sportID - %d", sportID)
				continue
			}

			elapsed := time.Since(start)
			s.logger.Info().Msgf("SportID: %2d. Время получения данных для %d матчей: %s", sportID, len(events), elapsed)

			for _, event := range events {
				gameData := &entity.ResponseGame{}
				gameData.Pid = event.Id
				gameData.LeagueName = event.League.Name
				gameData.MatchId = fmt.Sprintf("%d", event.Id)
				gameData.ParentId = event.ParentId

				for _, team := range event.Teams {
					switch team.Alignment {
					case "home":
						gameData.HomeName = team.Name
						gameData.HomeScore = team.State.Score
					case "away":
						gameData.AwayName = team.Name
						gameData.AwayScore = team.State.Score
					}
				}

				s.tennisData[event.Id] = gameData

				if event.ParentId == 0 {
					// This is parent event
					s.tennisData[event.Id].ParentId = event.Id
					continue
				}

				// Add parent event and normalize team names
				if _, ok := s.tennisData[event.ParentId]; !ok {
					gameData = &entity.ResponseGame{}
					gameData.Pid = event.ParentId
					gameData.LeagueName = event.League.Name
					gameData.MatchId = fmt.Sprintf("%d", event.Id)
					gameData.ParentId = 0

					for _, team := range event.Teams {
						switch team.Alignment {
						case "home":
							gameData.HomeName = team.Name
							gameData.HomeScore = team.State.Score
						case "away":
							gameData.AwayName = team.Name
							gameData.AwayScore = team.State.Score
						}
					}
					s.tennisData[event.ParentId] = gameData
				}
			}

		case <-oddsTicker.C:
			oddsData, err := s.api.GetOdds(sportID, isLive)
			if err != nil {
				s.logger.Error().Err(err).Msgf("[Service.Run] error get odds. sportID - %d", sportID)
				continue
			}

			if oddsData == nil {
				continue
			}

			eventCounter := 0

			//results := parse.Tennis(s.tennisData, oddsData.Leagues)
			//
			//for _, responseGame := range results {
			//	responseGame.IsLive = cfg.ParseLive
			//
			//	s.sendChan <- *responseGame
			//
			//	eventCounter++
			//}

			s.logger.Info().Msgf("SportID: %2d. В анализатор отправлено %d матчей.", sportID, eventCounter)

		case <-ctx.Done():
			return
		}
	}
}

func printEvent(gameData *shared.GameData) {
	if gameData == nil {
		return
	}
	if gameData.HomeName != "inter miami ii" {
		return
	}
	fmt.Printf("Id=%d %.0f:%.0f %s vs %s. League: %s\n", gameData.Pid, gameData.HomeScore, gameData.AwayScore, gameData.HomeName, gameData.AwayName, gameData.LeagueName)
	//i := 0
	//period := match.Periods[i]
	for i, period := range gameData.Periods {
		fmt.Printf("Period %d. Win1x2: %.3f x %.3f x %f\n", i, period.Win1x2.Win1.Value, period.Win1x2.WinNone.Value, period.Win1x2.Win2.Value)
		//for key, val := range period.Totals {
		//	fmt.Printf(" T %s: >%.3f, <%.3f\n", key, val.WinMore.Value, val.WinLess.Value)
		//}
		//for key, val := range period.FirstTeamTotals {
		//	fmt.Printf(" T1 %s: >%.3f, <%.3f\n", key, val.WinMore.Value, val.WinLess.Value)
		//}
		//for key, val := range period.SecondTeamTotals {
		//	fmt.Printf(" T2 %s: >%.3f, <%.3f\n", key, val.WinMore.Value, val.WinLess.Value)
		//}
		for key, val := range period.Handicap {
			fmt.Printf(" H %s: %.3f, %.3f\n", key, val.Win1.Value, val.Win2.Value)
		}
	}
	fmt.Println()
}
