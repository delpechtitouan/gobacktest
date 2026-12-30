package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/engine"
	"github.com/delpechtitouan/gobacktest/internal/metrics"
	"github.com/delpechtitouan/gobacktest/internal/model"
	"github.com/delpechtitouan/gobacktest/internal/report"
	"github.com/delpechtitouan/gobacktest/internal/storage"
	"github.com/delpechtitouan/gobacktest/internal/strategy"
)

const dateLayout = "2006-01-02"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "import":
		err = runImport(os.Args[2:])
	case "run":
		err = runBacktest(os.Args[2:])
	case "-h", "--help", "help":
		printUsage()
		return
	default:
		fmt.Fprintf(os.Stderr, "Commande inconnue : %q\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur : %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`GoBacktest — Moteur de backtesting boursier en Go

Utilisation :
  gobacktest <commande> [options]

Commandes disponibles :
  import    Importer des bougies OHLCV (fichier CSV ou Stooq) dans le cache SQLite
  run       Exécuter un backtest et générer un rapport HTML interactif

Exemples :
  gobacktest import --symbol SPY --file testdata/sample.csv
  gobacktest import --symbol SPY --fetch
  gobacktest run --symbol SPY --strategy sma --short 50 --long 200 --out report.html`)
}

func runImport(args []string) error {
	fs := flag.NewFlagSet("import", flag.ExitOnError)
	symbol := fs.String("symbol", "", "Nom du symbole à enregistrer en base (ex: SPY)")
	filePath := fs.String("file", "", "Chemin vers un fichier CSV local")
	fetch := fs.Bool("fetch", false, "Télécharger l'historique journalier depuis Stooq")
	stooqTicker := fs.String("stooq", "", "Ticker Stooq personnalisé (par défaut : <symbol>.us)")
	dbPath := fs.String("db", "gobacktest.db", "Chemin de la base SQLite")

	if err := fs.Parse(args); err != nil {
		return err
	}

	cleanSymbol := strings.ToUpper(strings.TrimSpace(*symbol))
	if cleanSymbol == "" {
		return fmt.Errorf("le flag --symbol est obligatoire (ex: --symbol SPY)")
	}
	if *filePath == "" && !*fetch {
		return fmt.Errorf("spécifie soit --file <chemin.csv>, soit --fetch")
	}
	if *filePath != "" && *fetch {
		return fmt.Errorf("utilise soit --file, soit --fetch (pas les deux en même temps)")
	}

	var (
		candles []model.Candle
		err     error
	)

	if *fetch {
		ticker := *stooqTicker
		if ticker == "" {
			ticker = strings.ToLower(cleanSymbol) + ".us"
		}
		fmt.Printf("Téléchargement de %s depuis Stooq (%s)...\n", cleanSymbol, ticker)
		candles, err = storage.FetchStooq(ticker)
	} else {
		candles, err = storage.LoadCSV(*filePath)
	}
	if err != nil {
		return err
	}

	store, err := storage.NewSQLiteStore(*dbPath)
	if err != nil {
		return err
	}
	defer store.Close()

	if err := store.SaveCandles(cleanSymbol, candles); err != nil {
		return err
	}

	fmt.Printf(
		"Import OK : %d bougies enregistrées pour %s (%s -> %s) dans %s\n",
		len(candles),
		cleanSymbol,
		candles[0].Date.Format(dateLayout),
		candles[len(candles)-1].Date.Format(dateLayout),
		*dbPath,
	)
	return nil
}

func runBacktest(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	symbol := fs.String("symbol", "SPY", "Symbole à tester (présent dans le cache SQLite)")
	stratName := fs.String("strategy", "sma", "Stratégie : buyhold, sma, dca")
	shortPeriod := fs.Int("short", 50, "Période courte pour SMA")
	longPeriod := fs.Int("long", 200, "Période longue pour SMA")
	dcaInterval := fs.Int("interval", 20, "Intervalle en jours ouvrés pour DCA")
	orderAmount := fs.Float64("order-amount", 0, "Montant par ordre (0 = tout le cash disponible)")
	capital := fs.Float64("capital", 10000, "Capital initial")
	feeRate := fs.Float64("fee", 0.001, "Taux de frais par ordre (ex: 0.001 = 0,1%)")
	slippage := fs.Float64("slippage", 0.0005, "Slippage par ordre (ex: 0.0005 = 0,05%)")
	riskFree := fs.Float64("risk-free", 0.02, "Taux sans risque annuel (ex: 0.02 = 2%)")
	fromStr := fs.String("from", "2000-01-01", "Date de début (YYYY-MM-DD)")
	toStr := fs.String("to", "2099-12-31", "Date de fin (YYYY-MM-DD)")
	dbPath := fs.String("db", "gobacktest.db", "Chemin de la base SQLite")
	outPath := fs.String("out", "report.html", "Fichier HTML de sortie (laisser vide pour désactiver)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	fromDate, err := time.Parse(dateLayout, *fromStr)
	if err != nil {
		return fmt.Errorf("date --from invalide %q : %w", *fromStr, err)
	}
	toDate, err := time.Parse(dateLayout, *toStr)
	if err != nil {
		return fmt.Errorf("date --to invalide %q : %w", *toStr, err)
	}

	strat, err := buildStrategy(*stratName, *shortPeriod, *longPeriod, *dcaInterval)
	if err != nil {
		return err
	}

	store, err := storage.NewSQLiteStore(*dbPath)
	if err != nil {
		return err
	}
	defer store.Close()

	cleanSymbol := strings.ToUpper(strings.TrimSpace(*symbol))
	candles, err := store.GetCandles(cleanSymbol, fromDate, toDate)
	if err != nil {
		return err
	}
	if len(candles) < 2 {
		return fmt.Errorf("pas assez de données pour %s entre %s et %s (lance d'abord 'gobacktest import')", cleanSymbol, *fromStr, *toStr)
	}

	// 1. Simulation de la stratégie choisie
	stratEngine, err := engine.New(engine.Config{
		InitialCapital: *capital,
		FeeRate:        *feeRate,
		Slippage:       *slippage,
		OrderAmount:    *orderAmount,
	})
	if err != nil {
		return err
	}
	stratRes, err := stratEngine.Run(candles, strat)
	if err != nil {
		return err
	}
	stratReport := metrics.Calculate(stratRes, *riskFree)

	// 2. Simulation du benchmark Buy & Hold sur la même période (toujours all-in)
	benchEngine, err := engine.New(engine.Config{
		InitialCapital: *capital,
		FeeRate:        *feeRate,
		Slippage:       *slippage,
	})
	if err != nil {
		return err
	}
	benchRes, err := benchEngine.Run(candles, strategy.NewBuyAndHold())
	if err != nil {
		return err
	}
	benchReport := metrics.Calculate(benchRes, *riskFree)

	// 3. Affichage console
	fmt.Printf(
		"\nBacktest %s | %s -> %s (%d séances) | Capital : %.2f | Frais : %.2f%% | Slippage : %.2f%%\n\n",
		cleanSymbol,
		candles[0].Date.Format(dateLayout),
		candles[len(candles)-1].Date.Format(dateLayout),
		len(candles),
		*capital,
		*feeRate*100,
		*slippage*100,
	)
	printComparisonTable(stratReport, benchReport)

	// 4. Génération du rapport HTML interactif
	if *outPath != "" {
		err := report.GenerateHTML(*outPath, report.Input{
			Symbol:          cleanSymbol,
			StrategyResult:  stratRes,
			StrategyReport:  stratReport,
			BenchmarkResult: benchRes,
			BenchmarkReport: benchReport,
			FeeRate:         *feeRate,
			Slippage:        *slippage,
		})
		if err != nil {
			return err
		}
		fmt.Printf("\nRapport HTML généré : %s\n", *outPath)
	}

	return nil
}

func buildStrategy(name string, shortPeriod, longPeriod, dcaInterval int) (strategy.Strategy, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "buyhold", "buy_and_hold":
		return strategy.NewBuyAndHold(), nil
	case "sma":
		return strategy.NewSMACrossover(shortPeriod, longPeriod)
	case "dca":
		return strategy.NewDCA(dcaInterval)
	default:
		return nil, fmt.Errorf("stratégie inconnue %q (valeurs possibles : buyhold, sma, dca)", name)
	}
}

func printComparisonTable(reports ...metrics.Report) {
	fmt.Printf(
		"%-24s | %10s | %8s | %8s | %8s | %7s | %6s | %6s\n",
		"Stratégie", "Final", "Perf", "CAGR", "MaxDD", "Vol", "Sharpe", "Trades",
	)
	fmt.Println(strings.Repeat("-", 102))

	for _, r := range reports {
		fmt.Printf(
			"%-24s | %10.2f | %+7.2f%% | %+7.2f%% | %7.2f%% | %6.2f%% | %6.2f | %6d\n",
			r.StrategyName,
			r.FinalEquity,
			r.TotalReturnPct,
			r.CAGRPct,
			r.MaxDrawdownPct,
			r.VolatilityPct,
			r.SharpeRatio,
			r.TotalTrades,
		)
	}
}