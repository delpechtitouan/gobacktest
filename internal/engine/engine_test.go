package engine

import (
	"math"
	"testing"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/model"
	"github.com/delpechtitouan/gobacktest/internal/strategy"
)

func makeCandle(day int, open, closePrice float64) model.Candle {
	return model.Candle{
		Date:   time.Date(2025, 1, day, 0, 0, 0, 0, time.UTC),
		Open:   open,
		High:   math.Max(open, closePrice),
		Low:    math.Min(open, closePrice),
		Close:  closePrice,
		Volume: 1000,
	}
}

// almostEqual compare deux float64 avec une tolérance pour éviter les pièges d'arrondi binaire.
func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func TestEngine_BuyAndHold(t *testing.T) {
	// Calcul papier :
	// Capital initial = 1010, Frais = 1% (0.01), Slippage = 0
	// Jour 1 soir : signal BUY (position = 0), Equity = 1010
	// Jour 2 matin : achat à Open = 100 -> 1000€ d'actions (10 parts) + 10€ de frais, Cash = 0
	// Jour 2 soir : Equity = 10 * 110 = 1100
	// Jour 3 soir : Equity = 10 * 120 = 1200
	// Jour 4 soir : Equity = 10 * 150 = 1500
	candles := []model.Candle{
		makeCandle(1, 90, 100),
		makeCandle(2, 100, 110),
		makeCandle(3, 110, 120),
		makeCandle(4, 120, 150),
	}

	eng, err := New(Config{
		InitialCapital: 1010,
		FeeRate:        0.01,
		Slippage:       0,
	})
	if err != nil {
		t.Fatalf("New a échoué : %v", err)
	}

	res, err := eng.Run(candles, strategy.NewBuyAndHold())
	if err != nil {
		t.Fatalf("Run a échoué : %v", err)
	}

	if len(res.Trades) != 1 {
		t.Fatalf("1 trade attendu, %d obtenus", len(res.Trades))
	}

	trade := res.Trades[0]
	if trade.Side != model.SideBuy {
		t.Errorf("Side attendu BUY, obtenu %s", trade.Side)
	}
	if trade.Date.Day() != 2 {
		t.Errorf("l'achat doit s'exécuter au jour 2 (anti look-ahead bias), obtenu jour %d", trade.Date.Day())
	}
	if !almostEqual(trade.Quantity, 10.0) {
		t.Errorf("Quantity attendue 10.0, obtenue %.6f", trade.Quantity)
	}
	if !almostEqual(trade.Fee, 10.0) {
		t.Errorf("Fee attendue 10.0, obtenue %.6f", trade.Fee)
	}

	expectedEquity := []float64{1010, 1100, 1200, 1500}
	if len(res.EquityCurve) != len(expectedEquity) {
		t.Fatalf("%d points d'équité attendus, %d obtenus", len(expectedEquity), len(res.EquityCurve))
	}
	for i, want := range expectedEquity {
		got := res.EquityCurve[i].Equity
		if !almostEqual(got, want) {
			t.Errorf("jour %d : Equity attendue %.2f, obtenue %.6f", i+1, want, got)
		}
	}
}

func TestEngine_SMACrossover(t *testing.T) {
	// SMA(2) vs SMA(3) sur 7 jours synthétiques :
	// Jour 3 : Close 80  -> SMA2=85,    SMA3=90     -> Hold
	// Jour 4 : Close 110 -> SMA2=95,    SMA3=93.33  -> BUY (exécuté Jour 5 Open=100 -> 10 parts, frais 10)
	// Jour 5 : Close 120 -> SMA2=115,   SMA3=103.33 -> Hold
	// Jour 6 : Close 70  -> SMA2=95,    SMA3=100    -> SELL (exécuté Jour 7 Open=120 -> 1200 - 12 frais = 1188)
	candles := []model.Candle{
		makeCandle(1, 100, 100),
		makeCandle(2, 100, 90),
		makeCandle(3, 90, 80),
		makeCandle(4, 80, 110),
		makeCandle(5, 100, 120),
		makeCandle(6, 120, 70),
		makeCandle(7, 120, 120),
	}

	eng, err := New(Config{
		InitialCapital: 1010,
		FeeRate:        0.01,
	})
	if err != nil {
		t.Fatalf("New a échoué : %v", err)
	}

	strat, err := strategy.NewSMACrossover(2, 3)
	if err != nil {
		t.Fatalf("NewSMACrossover a échoué : %v", err)
	}

	res, err := eng.Run(candles, strat)
	if err != nil {
		t.Fatalf("Run a échoué : %v", err)
	}

	if len(res.Trades) != 2 {
		t.Fatalf("2 trades attendus (1 BUY + 1 SELL), %d obtenus", len(res.Trades))
	}
	if res.Trades[0].Side != model.SideBuy || res.Trades[0].Date.Day() != 5 {
		t.Errorf("BUY attendu au jour 5, obtenu %+v", res.Trades[0])
	}
	if res.Trades[1].Side != model.SideSell || res.Trades[1].Date.Day() != 7 {
		t.Errorf("SELL attendu au jour 7, obtenu %+v", res.Trades[1])
	}
	if !almostEqual(res.FinalEquity, 1188.0) {
		t.Errorf("FinalEquity attendue 1188.00, obtenue %.6f", res.FinalEquity)
	}
}

func TestEngine_Slippage(t *testing.T) {
	// Capital = 1010, FeeRate = 0, Slippage = 1% (0.01)
	// Achat Jour 2 à Open=100 -> prix exécuté = 101 -> exactement 10 parts achetées
	// Jour 2 Close = 100 -> Equity = 10 * 100 = 1000 (on voit immédiatement le coût du slippage)
	candles := []model.Candle{
		makeCandle(1, 100, 100),
		makeCandle(2, 100, 100),
	}

	eng, err := New(Config{
		InitialCapital: 1010,
		FeeRate:        0,
		Slippage:       0.01,
	})
	if err != nil {
		t.Fatalf("New a échoué : %v", err)
	}

	res, err := eng.Run(candles, strategy.NewBuyAndHold())
	if err != nil {
		t.Fatalf("Run a échoué : %v", err)
	}

	if !almostEqual(res.Trades[0].Price, 101.0) {
		t.Errorf("prix exécuté attendu 101.00, obtenu %.6f", res.Trades[0].Price)
	}
	if !almostEqual(res.FinalEquity, 1000.0) {
		t.Errorf("FinalEquity attendue 1000.00, obtenue %.6f", res.FinalEquity)
	}
}