package storage

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/model"
)

const dateLayout = "2006-01-02"

// lit un fichier OHLCV au format CSV et renvoie les bougies triées par date croissante
func LoadCSV(path string) ([]model.Candle, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("ouverture du fichier CSV %q : %w", path, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Lire et ignorer la ligne d'en-tête (Date,Open,High,Low,Close,Volume)
	_, err = reader.Read()

	// On vérifie s'il y a eu un problème pendant cette lecture
	if err != nil {
		return nil, fmt.Errorf("lecture de l'en-tête CSV : %w", err)
	}

	var candles []model.Candle
	lineNum := 1 // L'en tête est la ligne 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		lineNum++
		if err != nil {
			return nil, fmt.Errorf("lecture ligne %d : %w", lineNum, err)
		}
		if len(record) < 6 {
			return nil, fmt.Errorf("ligne %d : 6 colonnes attendues, %d trouvées", lineNum, len(record))
		}

		candle, err := parseCandleRecord(record)
		if err != nil {
			return nil, fmt.Errorf("ligne %d : %w", lineNum, err)
		}
		candles = append(candles, candle)
	}

	// Garantir l'ordre chronologique croissant
	slices.SortFunc(candles, compareByDate)

	return candles, nil
}
func compareByDate(a, b model.Candle) int {
	return a.Date.Compare(b.Date)
}

func parseCandleRecord(record []string) (model.Candle, error) {
	//supprime les espaces et tabumations
	date, err := time.Parse(dateLayout, strings.TrimSpace(record[0]))
	if err != nil {
		return model.Candle{}, fmt.Errorf("date invalide %q : %w", record[0], err)
	}

	open, err := strconv.ParseFloat(strings.TrimSpace(record[1]), 64)
	if err != nil {
		return model.Candle{}, fmt.Errorf("open invalide %q : %w", record[1], err)
	}

	high, err := strconv.ParseFloat(strings.TrimSpace(record[2]), 64)
	if err != nil {
		return model.Candle{}, fmt.Errorf("high invalide %q : %w", record[2], err)
	}

	low, err := strconv.ParseFloat(strings.TrimSpace(record[3]), 64)
	if err != nil {
		return model.Candle{}, fmt.Errorf("low invalide %q : %w", record[3], err)
	}

	closePrice, err := strconv.ParseFloat(strings.TrimSpace(record[4]), 64)
	if err != nil {
		return model.Candle{}, fmt.Errorf("close invalide %q : %w", record[4], err)
	}

	volume, err := strconv.ParseInt(strings.TrimSpace(record[5]), 10, 64)
	if err != nil {
		return model.Candle{}, fmt.Errorf("volume invalide %q : %w", record[5], err)
	}

	return model.Candle{
		Date:   date.UTC(),
		Open:   open,
		High:   high,
		Low:    low,
		Close:  closePrice,
		Volume: volume,
	}, nil
}