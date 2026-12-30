package strategy

import "github.com/delpechtitouan/gobacktest/internal/model"

// BuyAndHold achète dès que possible et conserve sa position jusqu'à la fin.
type BuyAndHold struct{}

func NewBuyAndHold() *BuyAndHold {
	return &BuyAndHold{}
}

func (b *BuyAndHold) Name() string {
	return "Buy & Hold"
}

func (b *BuyAndHold) OnCandle(history []model.Candle, position float64) Signal {
	if position == 0 {
		return Buy
	}
	return Hold
}