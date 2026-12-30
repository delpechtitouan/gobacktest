package strategy

import (
	"fmt"

	"github.com/delpechtitouan/gobacktest/internal/model"
)

// SMACrossover achète quand la moyenne mobile courte dépasse la longue, et vend dans le cas inverse.
type SMACrossover struct {
	shortPeriod int
	longPeriod  int
}

func NewSMACrossover(shortPeriod, longPeriod int) (*SMACrossover, error) {
	if shortPeriod <= 0 {
		return nil, fmt.Errorf("shortPeriod doit être > 0 (reçu : %d)", shortPeriod)
	}
	if longPeriod <= shortPeriod {
		return nil, fmt.Errorf("longPeriod (%d) doit être strictement supérieur à shortPeriod (%d)", longPeriod, shortPeriod)
	}

	return &SMACrossover{
		shortPeriod: shortPeriod,
		longPeriod:  longPeriod,
	}, nil
}

func (s *SMACrossover) Name() string {
	return fmt.Sprintf("SMA Crossover (%d/%d)", s.shortPeriod, s.longPeriod)
}

func (s *SMACrossover) OnCandle(history []model.Candle, position float64) Signal {
	// Tant qu'on n'a pas assez d'historique pour calculer la moyenne longue, on attend.
	if len(history) < s.longPeriod {
		return Hold
	}

	shortSMA := simpleMovingAverage(history, s.shortPeriod)
	longSMA := simpleMovingAverage(history, s.longPeriod)

	if shortSMA > longSMA && position == 0 {
		return Buy
	}
	if shortSMA < longSMA && position > 0 {
		return Sell
	}
	return Hold
}

func simpleMovingAverage(candles []model.Candle, period int) float64 {
	start := len(candles) - period
	var sum float64
	for i := start; i < len(candles); i++ {
		sum += candles[i].Close
	}
	return sum / float64(period)
}