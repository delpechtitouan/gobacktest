package strategy

import (
	"fmt"

	"github.com/delpechtitouan/gobacktest/internal/model"
)

// DCA (Dollar-Cost Averaging) achète à intervalle régulier (en jours de bourse).
type DCA struct {
	intervalDays int
}

func NewDCA(intervalDays int) (*DCA, error) {
	if intervalDays <= 0 {
		return nil, fmt.Errorf("intervalDays doit être > 0 (reçu : %d)", intervalDays)
	}
	return &DCA{intervalDays: intervalDays}, nil
}

func (d *DCA) Name() string {
	return fmt.Sprintf("DCA (tous les %d jours)", d.intervalDays)
}

func (d *DCA) OnCandle(history []model.Candle, position float64) Signal {
	// Jour 0 (len=1), puis jour intervalDays, 2*intervalDays, etc.
	dayIndex := len(history) - 1
	if dayIndex%d.intervalDays == 0 {
		return Buy
	}
	return Hold
}