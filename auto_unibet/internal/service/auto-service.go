package service

import (
	"context"
	"encoding/json"
	"fmt"
	"livebets/auto_unibet/internal/api"
	"livebets/auto_unibet/internal/entity"
	outcomeStorage "livebets/auto_unibet/internal/pair-storage"
	"livebets/auto_unibet/internal/tglogs"
	redis_client "livebets/auto_unibet/pkg/redis"
	"livebets/auto_unibet/pkg/utils"
	"livebets/shared"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

type AutoService struct {
	stake          int64
	redisClient    *redis_client.Redis
	outcomeStorage *outcomeStorage.OutcomeStorage
	api            *api.ApiUnibet
	logger         *zerolog.Logger
}

func NewAutoService(
	stake int64,
	redisClient *redis_client.Redis,
	outcomeStorage *outcomeStorage.OutcomeStorage,
	api *api.ApiUnibet,
	logger *zerolog.Logger,
) *AutoService {
	return &AutoService{
		stake:          stake,
		redisClient:    redisClient,
		outcomeStorage: outcomeStorage,
		api:            api,
		logger:         logger,
	}
}

func (a *AutoService) Run(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	pattern := shared.GetRKeyPairs(true, string(shared.PINNACLE), string(shared.UNIBET))
	redisChan := a.redisClient.PSubscribe(ctx, pattern)

	a.logger.Info().Msgf("[AutoService.Run] listen pattern - %s", pattern)

	for {
		select {
		case msg := <-redisChan.Channel():

			var pair entity.ResponsePair
			err := json.Unmarshal([]byte(msg.Payload), &pair)
			if err != nil {
				a.logger.Error().Err(err).Msg("[AutoService.Run] pairs unmarhall error")
				continue
			}

			for _, outcome := range pair.Outcome {

				fullKey := utils.GenerateFullMatchKey(pair.First.Bookmaker, pair.Second.Bookmaker, pair.First.MatchID, pair.Second.MatchID, pair.SportName, outcome.Outcome)
				isPositive := a.outcomeStorage.Write(fullKey, outcome)

				if isPositive {
					pairOutcome := entity.PairOutcome{
						First:     pair.First,
						Second:    pair.Second,
						Outcome:   outcome,
						SportName: pair.SportName,
						IsLive:    pair.IsLive,
						CreatedAt: pair.CreatedAt,
					}

					calculatedbet, err := a.api.CalcBet(pairOutcome)
					if err != nil {
						a.logger.Error().Err(err).Msg("[AutoService.Run] error calculating bet")
						continue
					}

					// check adjustedAmount of stake and round
					stake := a.stake

					if float64(stake) > calculatedbet.CalcBet.AdjustedAmount {
						stake = int64(calculatedbet.CalcBet.AdjustedAmount)
						stake = (stake - (stake % 5))

						if stake < 20 {
							continue
						}
					}

					// forming request to place bet
					eventId, _ := strconv.ParseInt(pair.Second.MatchID, 10, 64)
					var paths []entity.Path
					for _, path := range pair.Second.Raw.(map[string]interface{})["path"].([]interface{}) {
						paths = append(paths, entity.Path{
							ID:          int64(path.(map[string]interface{})["id"].(float64)),
							Name:        path.(map[string]interface{})["name"].(string),
							EnglishName: path.(map[string]interface{})["englishName"].(string),
							TermKey:     path.(map[string]interface{})["termKey"].(string),
						})
					}

					criterionMap := outcome.Score2.Raw.(map[string]interface{})["criterion"].(map[string]interface{})
					var order []int
					for _, o := range criterionMap["order"].([]interface{}) {
						order = append(order, int(o.(float64)))
					}
					criterion := entity.Criterion{
						Id:             int64(criterionMap["id"].(float64)),
						Label:          criterionMap["label"].(string),
						EnglishLabel:   criterionMap["englishLabel"].(string),
						Order:          order,
						OccurrenceType: criterionMap["occurrenceType"].(string),
						Lifetime:       criterionMap["lifetime"].(string),
					}

					request := entity.ApiRequest{
						Stake:      stake,
						Path:       paths,
						EventID:    eventId,
						Odds:       outcome.Score2.Value,
						OutcomeID:  int64(outcome.Score2.Raw.(map[string]interface{})["id"].(float64)),
						BetOfferID: int64(outcome.Score2.Raw.(map[string]interface{})["betOfferId"].(float64)),
						Criterion:  criterion,
						IsLive:     pair.IsLive,
					}

					// placing bet
					if time.Since(pair.First.CreatedAt) > 4*time.Second ||
						time.Since(pair.Second.CreatedAt) > 4*time.Second {
						a.logger.Info().Msgf("[TIME] Bk1: %s | Bk2: %s\n", time.Since(pair.First.CreatedAt), time.Since(pair.Second.CreatedAt))
						continue
					}

					err = a.api.PlaceBet(request)
					logText := fmt.Sprintf(
						"Sport: %s\nLeague: %s\nMatch: %s-%s\nOutcome: %s\nOdds: %f\nROI: %f\nStake: %d",
						pair.SportName,
						pair.Second.LeagueName,
						pair.Second.HomeName,
						pair.Second.AwayName,
						outcome.Outcome,
						request.Odds,
						outcome.ROI,
						request.Stake,
					)

					if err != nil {
						if !strings.Contains(err.Error(), "bet already placed") && !strings.Contains(err.Error(), "matches blocked") {
							tglogs.LogToTG(fmt.Sprintf("[AutoService.Run] Error placing bet: \n\n%s\n\n%s", logText, err.Error()))

							if strings.Contains(err.Error(), "FATAL") {
								a.logger.Fatal().Err(err).Msgf("[AutoService.Run] error placing bet in match %d: %v", eventId, err)
							}

							a.logger.Error().Err(err).Msgf("[AutoService.Run] error placing bet in match %d: %v", eventId, err)
						}

					} else {
						tglogs.LogToTG(fmt.Sprintf("[AutoService.Run] Bet placed (and sleep 60s): %s\n%s", fmt.Sprintf("%d", eventId), logText))
						a.logger.Info().Msgf("[AutoService.Run] bet placed in match: %d", eventId)

						err = a.api.LogBetAccept(pairOutcome, calculatedbet, float64(stake), request.Odds, time.Now().Format("04:05"))
						if err != nil {
							tglogs.LogToTG("[AutoService.Run] Error logging bet: " + err.Error())
							a.logger.Error().Err(err).Msgf("[AutoService.Run] error logging bet in match %d: %v", eventId, err)
						}

						time.Sleep(60 * time.Second)
					}
				}
			}

		case <-ctx.Done():
			redisChan.PUnsubscribe(ctx, pattern)
			return
		}
	}
}
