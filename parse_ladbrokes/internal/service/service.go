package service

import (
	"context"
	"github.com/rs/zerolog"
	"livebets/parse_ladbrokes/cmd/config"
	"livebets/parse_ladbrokes/internal/api"
	"livebets/parse_ladbrokes/internal/entity"
	"livebets/parse_ladbrokes/internal/parse"
	"livebets/parse_ladbrokes/internal/sender"
	"livebets/shared"
	"sync"
	"time"
)

type GeneralService struct {
	api    *api.API
	sender *sender.Sender
	logger *zerolog.Logger
}

func New(
	api *api.API,
	sender *sender.Sender,
	logger *zerolog.Logger,
) *GeneralService {
	return &GeneralService{
		api:    api,
		sender: sender,
		logger: logger,
	}
}

func (s *GeneralService) RunLive(ctx context.Context, cfg config.APIConfig, wg *sync.WaitGroup) {
	defer wg.Done()

	eventsTicker := time.NewTicker(time.Duration(cfg.Live.EventsInterval) * time.Second)
	defer eventsTicker.Stop()

	oddsTicker := time.NewTicker(time.Duration(cfg.Live.OddsInterval) * time.Second)
	defer oddsTicker.Stop()

	events := make([]*entity.Event, 0, 32)
	eventsMutex := sync.RWMutex{}

	for {
		select {
		case <-eventsTicker.C:

			sportEvents, err := s.api.GetAllLiveEvents()
			if err != nil {
				s.logger.Error().Err(err).Msg("[Service.RunLive] error get all live events.")
				continue
			}

			eventsMutex.Lock()
			events = make([]*entity.Event, 0, 32)

			for _, sportItem := range sportEvents {
				// Фильтруем виды спорта в зависимости от SportConfig
				if (cfg.SportConfig.Football && sportItem.SportId == 1) ||
					(cfg.SportConfig.Tennis && sportItem.SportId == 3) {
				} else {
					continue
				}

				for _, event := range sportItem.EventList {
					// Оставляем только матчи с коэффициентами
					if len(event.BetGroupList) == 0 {
						continue
					}
					events = append(events, event)
				}
			}
			eventsMutex.Unlock()

		case <-oddsTicker.C:

			eventsMutex.RLock()
			for _, event := range events {

				go func(matchEvent *entity.Event) {
					match, err := s.api.GetLiveOneEvent(matchEvent)
					if err != nil {
						s.logger.Error().Err(err).Msg("[Service.RunLive] error get event: " + event.BreadCrumbInfo.FullUrl)
						return
					}

					if match == nil {
						return
					}

					responseGame := parse.LadbrokesToResponseGame(*match)
					responseGame.IsLive = true

					err = s.sender.SendMessage(*responseGame)

					if err != nil {
						s.logger.Error().Err(err).Msgf("[Service.RunLive] error send message.")
					}
				}(event)
			}
			eventsMutex.RUnlock()

		case <-ctx.Done():
			return
		}
	}
}

const eventsBatchSize = 1500

func (s *GeneralService) RunPreMatch(ctx context.Context, cfg config.APIConfig, wg *sync.WaitGroup) {
	defer wg.Done()

	eventsTicker := time.NewTicker(time.Duration(cfg.Prematch.EventsInterval) * time.Second)
	defer eventsTicker.Stop()

	oddsTicker := time.NewTicker(time.Duration(cfg.Prematch.OddsInterval) * time.Second)
	defer oddsTicker.Stop()

	var allEvents []*entity.Event
	allEventsIsEmpty := true
	allEventsMutex := sync.Mutex{}

	getEventsFunc := func(sportName shared.SportName) {

		sportEvents, err := s.api.GetPreMatchEvents(sportName)
		if err != nil {
			s.logger.Error().Err(err).Msg("[Service.RunPreMatch] error get " + string(sportName) + " preMatch events.")
			return
		}

		allEventsMutex.Lock()
		if allEventsIsEmpty {
			allEvents = *sportEvents
			allEventsIsEmpty = false
		} else {
			allEvents = append(allEvents, *sportEvents...)
		}
		allEventsMutex.Unlock()
	}

	for {
		select {
		case <-eventsTicker.C:

			allEventsIsEmpty = true

			if cfg.Football {
				go getEventsFunc(shared.SOCCER)
			}

			if cfg.Tennis {
				go getEventsFunc(shared.TENNIS)
			}

		case <-oddsTicker.C:

			for i := 0; i <= len(allEvents)/eventsBatchSize; i++ {
				startNumber := i * eventsBatchSize
				endNumber := startNumber + eventsBatchSize
				if endNumber > len(allEvents) {
					endNumber = len(allEvents)
				}

				go s.matchesBatch(allEvents[startNumber:endNumber], i)
			}

		case <-ctx.Done():
			return
		}
	}
}

func (s *GeneralService) matchesBatch(events []*entity.Event, batchNumber int) {
	<-time.After(time.Duration(batchNumber) * time.Second) // Wait 1 second for every batch

	for _, event := range events {
		go s.getOnePreMatchEvent(event)
	}
}

func (s *GeneralService) getOnePreMatchEvent(preMatchEvent *entity.Event) {
	if preMatchEvent == nil {
		return
	}

	match, err := s.api.GetPreMatchOneEvent(preMatchEvent)
	if err != nil {
		s.logger.Error().Err(err).Msg("[Service.getOnePreMatchEvent] error get event: " + preMatchEvent.BreadCrumbInfo.FullUrl)
		return
	}

	if match == nil {
		return
	}

	responseGame := parse.LadbrokesToResponseGame(*match)

	responseGame.IsLive = false

	err = s.sender.SendMessage(*responseGame)
	if err != nil {
		s.logger.Error().Err(err).Msgf("[Service.Run] error send message.")
	}
}
