package main

import (
	"fmt"
	"log"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/storage"
)

func main() {
	// 1. Charger les bougies depuis le CSV
	candles, err := storage.LoadCSV("testdata/sample.csv")
	if err != nil {
		log.Fatalf("Erreur chargement CSV : %v", err)
	}

	// 2. Ouvrir le cache SQLite local (gobacktest.db est ignoré par .gitignore)
	store, err := storage.NewSQLiteStore("gobacktest.db")
	if err != nil {
		log.Fatalf("Erreur ouverture SQLite : %v", err)
	}
	defer store.Close()

	// 3. Sauvegarder les bougies dans SQLite
	if err := store.SaveCandles("SPY", candles); err != nil {
		log.Fatalf("Erreur sauvegarde SQLite : %v", err)
	}

	// 4. Relire depuis SQLite sur toute l'année 2025
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)

	loaded, err := store.GetCandles("SPY", from, to)
	if err != nil {
		log.Fatalf("Erreur lecture SQLite : %v", err)
	}
	if len(loaded) == 0 {
		log.Fatal("Aucune bougie trouvée dans SQLite")
	}

	fmt.Printf(
		"Cache SQLite OK | %d bougies SPY chargées (du %s au %s, dernier Close: %.2f)\n",
		len(loaded),
		loaded[0].Date.Format("2006-01-02"),
		loaded[len(loaded)-1].Date.Format("2006-01-02"),
		loaded[len(loaded)-1].Close,
	)
}