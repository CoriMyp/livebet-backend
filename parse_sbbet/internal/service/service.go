package service

import (
	"context"
	"fmt"
	"github.com/rs/zerolog"
	"livebets/parse_sbbet/cmd/config"
	"livebets/parse_sbbet/internal/api"
	"livebets/parse_sbbet/internal/api/web_odds"
	"livebets/parse_sbbet/internal/entity"
	"livebets/parse_sbbet/internal/parse"
	"livebets/parse_sbbet/internal/sender"
	"livebets/shared"
	"strings"
	"sync"
	"time"
)

type Service struct {
	api               *api.API
	sender            *sender.Sender
	logger            *zerolog.Logger
	leagues           map[int32]*entity.LeagueInfo
	HomeTeamName      string
	PrintParsedData   bool
	PrintUnparsedData bool
}

func New(
	api *api.API,
	sender *sender.Sender,
	logger *zerolog.Logger,
) *Service {
	return &Service{
		api:     api,
		sender:  sender,
		logger:  logger,
		leagues: make(map[int32]*entity.LeagueInfo, 64),
	}
}

func (s *Service) RunLive(ctx context.Context, cfg config.APIConfig, wg *sync.WaitGroup) {
	defer wg.Done()

	liveInterval := time.Duration(cfg.Live.EventsInterval) * time.Second
	eventsTicker := time.NewTicker(liveInterval)
	defer eventsTicker.Stop()

	for {
		select {
		case <-eventsTicker.C:

			liveEvents, _, err := s.api.GetWebEvents()
			if err != nil {
				s.logger.Error().Err(err).Msg("[Service.RunLive] error get all events.")
				continue
			}

			for _, event := range liveEvents {
				s.parseLiveEvent(event)
			}

		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) parseLiveEvent(event *web_odds.Event) {
	leagueInfo := s.getLeagueInfo(event.LeagueId)
	event.LeagueName = leagueInfo.LeagueName

	resGame := parse.SbBetWebEventToResponseGame(event)
	resGame.IsLive = true

	err := s.sender.SendMessage(resGame)
	if err != nil {
		s.logger.Error().Err(err).Msg("send message error")
	}

	if true {
		s.printEvent(event, resGame)
	}
}

func (s *Service) RunPreMatch(ctx context.Context, cfg config.APIConfig, wg *sync.WaitGroup) {
	defer wg.Done()

	prematchInterval := time.Duration(cfg.Prematch.EventsInterval) * time.Second
	eventsTicker := time.NewTicker(prematchInterval)
	defer eventsTicker.Stop()

	for {
		select {
		case <-eventsTicker.C:

			_, preMatchEvents, err := s.api.GetWebEvents()
			if err != nil {
				s.logger.Error().Err(err).Msg("[Service.RunPrematch] error get all events.")
				continue
			}

			for _, event := range preMatchEvents {
				s.parsePreMatchEvent(event)
			}

		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) parsePreMatchEvent(event *web_odds.Event) {
	leagueInfo := s.getLeagueInfo(event.LeagueId)
	event.LeagueName = leagueInfo.LeagueName

	resGame := parse.SbBetWebEventToResponseGame(event)
	resGame.IsLive = false

	err := s.sender.SendMessage(resGame)
	if err != nil {
		s.logger.Error().Err(err).Msg("send message error")
	}

	if true {
		s.printEvent(event, resGame)
	}
}

func (s *Service) printEvent(event *web_odds.Event, resGame *shared.GameData) {
	if len(s.HomeTeamName) > 0 { // Home team name filter
		teams := strings.Split(event.EventName, " - ")
		if len(teams) != 2 {
			return
		}
		HomeTeamName := teams[0]

		if HomeTeamName != s.HomeTeamName {
			return
		}
	}

	if s.PrintParsedData || s.PrintUnparsedData {
		fmt.Printf("Odds: %2d. Sport: %d. Id: %5d. Score: %.0f-%.0f. Event: '%s'. League: '%s'\n", len(event.Odds), event.SportId, resGame.Pid, resGame.HomeScore, resGame.AwayScore, resGame.HomeName+" - "+resGame.AwayName, resGame.LeagueName)
	}

	if s.PrintParsedData {
		printResGameParsedData(resGame)
		fmt.Println()
	}

	if s.PrintUnparsedData {
		printUnparsedData(event)
		fmt.Println()
	}
}

func printResGameParsedData(resGame *shared.GameData) {
	for i, period := range resGame.Periods {
		if i == 0 {
			fmt.Println("Match:")
		} else {
			fmt.Printf("Period %d:\n", i)
		}

		if period.Win1x2.Win1.Value != 0 || period.Win1x2.WinNone.Value != 0 || period.Win1x2.Win2.Value != 0 {
			fmt.Printf("  Win1x2: %.2f x %.2f x %.2f\n", period.Win1x2.Win1.Value, period.Win1x2.WinNone.Value, period.Win1x2.Win2.Value)
		}
		for key, val := range period.Totals {
			fmt.Printf("  Totals: '%s' > %.2f, < %.2f\n", key, val.WinMore.Value, val.WinLess.Value)
		}
		for key, val := range period.FirstTeamTotals {
			fmt.Printf("  Totals Home: '%s' > %.2f, < %.2f\n", key, val.WinMore.Value, val.WinLess.Value)
		}
		for key, val := range period.SecondTeamTotals {
			fmt.Printf("  Totals Away: '%s' > %.2f, < %.2f\n", key, val.WinMore.Value, val.WinLess.Value)
		}
		for key, val := range period.Handicap {
			fmt.Printf("  Handicap '%s': %.2f, %.2f\n", key, val.Win1.Value, val.Win2.Value)
		}
	}
}

func printUnparsedData(event *web_odds.Event) {
	unparsedOdds := make([]*web_odds.Odd, 0, 100)
	for _, odd := range event.Odds {
		if odd.Value == 100 {
			continue
		}
		switch odd.BetId {

		// Football
		case 1, 2, 3: // Win1x2 match
		case 4, 5, 6: // Double chance match
		case 7, 8, 9: // Win1x2 first half
		case 16, 24: // Score 1-1, 2-2 (not used)
		case 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46: // Totals match 36..46
		case 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58: // Totals 1-2, 1-3, 1-4, 2-3, 2-4, 2-5 (not used)
		case 66, 67, 68, 69, 70, 71, 72, 73: // Totals first half 66..73 (66,70 = "0.5")
		case 90, 91: // BTTS match 90,91 (not used)
		case 92, 93: // BTTS & Total Goals match GG3+, GG4+  (not used)

		case 109, 110, 111: // Индивидуальные коэффициенты на "больше" FirstTeamTotals
		case 144, 145, 146: // Индивидуальные коэффициенты на "больше" SecondTeamTotals

		case 222, 223, 224: // Combo FT 1& 2+, 1& 3+, 1& 4+ (not used)
		case 238, 239, 240: // Combo FT 2 & 2+, 2 & 3+, 2 & 4+ (not used)
		case 334, 335: // Goals 1st + 2nd Half 1+I & 1+II, 1+I & 2+II

		case 429, 430, 431: // Rest of the match 429, 430, 431
		case 432, 433, 434: // Next Goal with Limit (not used)
		case 435, 436, 437: // Rest of the first half 435, 436, 437

		// case 438, 439, 440: // ??

		// Tennis
		case 881, 882: // Win1x2 match
		case 883, 884: // Win1x2 Set1
		case 885, 886: // Win1x2 Set2

		case 887, 888: // Handicap in sets (not used)
		case 893, 894: // Handicap

		case 895, 897, 899, 901, 903: // Totals: match(895), Set1(897), Set2(899), Set3(901), Set4(903)
		case 896, 898, 900, 902, 904: // Totals: match(896), Set1(898), Set2(900), Set3(902), Set4(904)
		case 909, 910: // Player 1/2 Wins a set 1+ (in sets) (not used)
		case 911, 912: // First team totals
		case 913, 914: // Second team totals

		case 925, 928: // 1st Set/Match Winner 1-1, 2-2 (not used)

		default:
			unparsedOdds = append(unparsedOdds, odd)
		}
	}

	fmt.Println("Unparsed odds:")
	rowCount := 0
	for _, odd := range unparsedOdds {
		fmt.Printf(" %.2f (%d R=%s L=%d U=%d) |", float32(odd.Value)/100., odd.BetId, odd.Result, odd.Line, odd.U)

		rowCount++
		if rowCount == 3 {
			fmt.Println()
			rowCount = 0
		}
	}
	fmt.Println()
}

func (s *Service) getLeagueInfo(leagueId int32) (leagueInfo *entity.LeagueInfo) {
	leagueInfo, ok := s.leagues[leagueId]
	if ok { // Cache have leagueId
		return
	}

	apiLeagueInfo, err := s.api.GetLeagueInfo(leagueId)
	if err != nil {
		s.logger.Error().Err(err).Msgf("get league info error. league ID: %d", leagueId)
	}
	if len(apiLeagueInfo.LeagueName) == 0 {
		apiLeagueInfo.LeagueName = "League name"
	}

	s.leagues[leagueId] = &apiLeagueInfo // Store to cache

	return &apiLeagueInfo
}
