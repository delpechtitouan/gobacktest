package storage

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLoadCSV(t *testing.T) {
	csvPath := filepath.Join("..", "..", "testdata", "sample.csv")

	candles, err := LoadCSV(csvPath)
	if err != nil {
		t.Fatalf("LoadCSV a échoué : %v", err)
	}

	if len(candles) != 15 {
		t.Fatalf("15 bougies attendues, %d obtenues", len(candles))
	}

	first := candles[0]
	if first.Date.Format(dateLayout) != "2025-01-02" {
		t.Errorf("première date attendue 2025-01-02, obtenue %s", first.Date.Format(dateLayout))
	}
	if first.Close != 583.25 {
		t.Errorf("premier Close attendu 583.25, obtenu %.2f", first.Close)
	}

	// Vérifier que toutes les bougies sont bien triées chronologiquement
	for i := 1; i < len(candles); i++ {
		if !candles[i-1].Date.Before(candles[i].Date) {
			t.Errorf("ordre chronologique cassé entre l'index %d (%s) et %d (%s)",
				i-1, candles[i-1].Date.Format(dateLayout),
				i, candles[i].Date.Format(dateLayout),
			)
		}
	}
}

func TestSQLiteStore_SaveAndGet(t *testing.T) {
	// ":memory:" crée une base SQLite 100 % en RAM, détruite à la fin du test
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore a échoué : %v", err)
	}
	defer store.Close()

	csvPath := filepath.Join("..", "..", "testdata", "sample.csv")
	candles, err := LoadCSV(csvPath)
	if err != nil {
		t.Fatalf("LoadCSV a échoué : %v", err)
	}

	// On sauvegarde deux fois avec des casses différentes ("spy" puis "SPY")
	// pour vérifier la normalisation et l'absence de doublons.
	if err := store.SaveCandles("spy", candles); err != nil {
		t.Fatalf("premier SaveCandles a échoué : %v", err)
	}
	if err := store.SaveCandles("SPY", candles); err != nil {
		t.Fatalf("deuxième SaveCandles a échoué : %v", err)
	}

	// Requête sur une sous-période (du 6 au 15 janvier 2025 inclus -> 7 jours ouvrés)
	from := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)

	got, err := store.GetCandles("SPY", from, to)
	if err != nil {
		t.Fatalf("GetCandles a échoué : %v", err)
	}

	if len(got) != 7 {
		t.Fatalf("7 bougies attendues sur la période, %d obtenues", len(got))
	}
	if got[0].Date.Format(dateLayout) != "2025-01-06" {
		t.Errorf("première date attendue 2025-01-06, obtenue %s", got[0].Date.Format(dateLayout))
	}
	if got[len(got)-1].Date.Format(dateLayout) != "2025-01-15" {
		t.Errorf("dernière date attendue 2025-01-15, obtenue %s", got[len(got)-1].Date.Format(dateLayout))
	}
}