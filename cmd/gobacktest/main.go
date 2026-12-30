package main

import (
	"fmt"
	"log"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/engine"
	"github.com/delpechtitouan/gobacktest/internal/storage"
	"github.com/delpechtitouan/gobacktest/internal/strategy"
)

func main() {
	// 1. Importer le CSV dans le cache SQLite
	candles, err := storage.LoadCSV("testdata/sample.csv")
	if err != nil {
		log.Fatalf("Erreur chargement CSV : %v", err)
	}

	store, err := storage.NewSQLiteStore("gobacktest.db")
	if err != nil {
		log.Fatalf("Erreur ouverture SQLite : %v", err)
	}
	defer store.Close()

	if err := store.SaveCandles("SPY", candles); err != nil {
		log.Fatalf("Erreur sauvegarde SQLite : %v", err)
	}

	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	loaded, err := store.GetCandles("SPY", from, to)
	if err != nil {
		log.Fatalf("Erreur lecture SQLite : %v", err)
	}

	// 2. Préparer les stratégies à comparer
	sma, err := strategy.NewSMACrossover(2, 5)
	if err != nil {
		log.Fatalf("Erreur création SMA : %v", err)
	}
	dca, err := strategy.NewDCA(5)
	if err != nil {
		log.Fatalf("Erreur création DCA : %v", err)
	}

	type runCase struct {
		strat       strategy.Strategy
		orderAmount float64
	}

	cases := []runCase{
		{strat: strategy.NewBuyAndHold(), orderAmount: 0},
		{strat: sma, orderAmount: 0},
		{strat: dca, orderAmount: 3500},
	}

	// 3. Exécuter chaque simulation
	fmt.Printf("Backtest SPY (%d bougies | Capital initial : 10000.00 | Frais : 0.10%% | Slippage : 0.05%%)\n\n", len(loaded))

	for _, tc := range cases {
		eng, err := engine.New(engine.Config{
			InitialCapital: 10000,
			FeeRate:        0.001,
			Slippage:       0.0005,
			OrderAmount:    tc.orderAmount,
		})
		if err != nil {
			log.Fatalf("Erreur création moteur : %v", err)
		}

		res, err := eng.Run(loaded, tc.strat)
		if err != nil {
			log.Fatalf("Erreur simulation %s : %v", tc.strat.Name(), err)
		}

		returnPct := ((res.FinalEquity - res.InitialCapital) / res.InitialCapital) * 100
		fmt.Printf(
			"%-25s | Final : %9.2f | Perf : %+6.2f%% | Trades : %d\n",
			res.StrategyName,
			res.FinalEquity,
			returnPct,
			len(res.Trades),
		)
	}
}