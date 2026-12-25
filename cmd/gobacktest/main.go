package main

import (
	"fmt"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/model"
)

func main() {
	sample := model.Candle{
		Date:   time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC),
		Open:   580.10,
		High:   584.50,
		Low:    578.90,
		Close:  583.25,
		Volume: 42500000,
	}

	fmt.Printf(
		"gobacktest pret | exemple de bougie : %s (Close: %.2f)\n",
		sample.Date.Format("2006-01-02"),
		sample.Close,
	)
}