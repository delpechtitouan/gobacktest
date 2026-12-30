package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/engine"
	"github.com/delpechtitouan/gobacktest/internal/metrics"
	"github.com/delpechtitouan/gobacktest/internal/model"
)

func TestGenerateHTML(t *testing.T) {
	curve := []model.EquityPoint{
		{Date: time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC), Equity: 10000},
		{Date: time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC), Equity: 10500},
		{Date: time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC), Equity: 9975},
	}

	stratRes := engine.Result{
		StrategyName:   "SMA Crossover (2/5)",
		InitialCapital: 10000,
		FinalEquity:    9975,
		EquityCurve:    curve,
		Trades: []model.Trade{
			{Date: curve[1].Date, Side: model.SideBuy, Quantity: 10, Price: 100, Fee: 1},
		},
	}
	benchRes := engine.Result{
		StrategyName:   "Buy & Hold",
		InitialCapital: 10000,
		FinalEquity:    9975,
		EquityCurve:    curve,
	}

	// t.TempDir() crée un dossier temporaire nettoyé automatiquement à la fin du test.
	outPath := filepath.Join(t.TempDir(), "report.html")

	err := GenerateHTML(outPath, Input{
		Symbol:          "SPY",
		StrategyResult:  stratRes,
		StrategyReport:  metrics.Calculate(stratRes, 0.02),
		BenchmarkResult: benchRes,
		BenchmarkReport: metrics.Calculate(benchRes, 0.02),
		FeeRate:         0.001,
		Slippage:        0.0005,
	})
	if err != nil {
		t.Fatalf("GenerateHTML a échoué : %v", err)
	}

	contentBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("lecture du rapport généré impossible : %v", err)
	}
	content := string(contentBytes)

	for _, expected := range []string{"<!DOCTYPE html>", "SPY", "SMA Crossover (2/5)", "Buy & Hold", "new Chart("} {
		if !strings.Contains(content, expected) {
			t.Errorf("le rapport HTML généré devrait contenir %q", expected)
		}
	}
}