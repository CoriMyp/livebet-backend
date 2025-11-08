package outcomeStorage

import (
	"context"
	"livebets/auto_unibet/cmd/config"
	"livebets/auto_unibet/internal/entity"
	"sync"
	"time"
)

type OutcomeStorage struct {
	cfg config.OutcomeStorage
	sync.RWMutex
	outcomes map[string]entity.OutcomeObserve
}

func NewOutcomeStorage(cfg config.OutcomeStorage) *OutcomeStorage {
	return &OutcomeStorage{
		cfg:      cfg,
		outcomes: make(map[string]entity.OutcomeObserve),
	}
}

// Write data and get bet (>20s AND ROI>3%)
func (o *OutcomeStorage) Write(key string, outcome entity.Outcome) bool {
	o.Lock()
	defer o.Unlock()

	isPositive := false
	postivedAt := time.Now()
	if outcome.ROI > float64(o.cfg.RoiPositive) {
		isPositive = true
	}

	oldOutcome, ok := o.outcomes[key]
	if !ok {
		o.outcomes[key] = entity.OutcomeObserve{
			Outcome:     outcome,
			IsPositive:  isPositive,
			PositivedAt: postivedAt,
			CreatedAt:   time.Now(),
		}
		return false
	}

	if oldOutcome.IsPositive && isPositive {
		postivedAt = oldOutcome.PositivedAt
	}

	o.outcomes[key] = entity.OutcomeObserve{
		Outcome:     outcome,
		IsPositive:  isPositive,
		PositivedAt: postivedAt,
		CreatedAt:   oldOutcome.CreatedAt,
	}

	if oldOutcome.IsPositive && isPositive && time.Since(postivedAt) > (time.Duration(o.cfg.PositiveDelay)*time.Second) {
		return true
	}

	return false
}

func (o *OutcomeStorage) CleanByTimeout(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	cleanInterval := time.Duration(time.Duration(o.cfg.ClearInterval) * time.Second)
	cleanTicker := time.NewTicker(cleanInterval)

	for {
		select {
		case <-cleanTicker.C:
			o.Lock()

			for outcomeK, outcomeV := range o.outcomes {
				if time.Since(outcomeV.CreatedAt) > (time.Duration(o.cfg.DataTimeout) * time.Second) {
					delete(o.outcomes, outcomeK)
				}
			}

			o.Unlock()
		case <-ctx.Done():
			cleanTicker.Stop()
			return
		}
	}
}
