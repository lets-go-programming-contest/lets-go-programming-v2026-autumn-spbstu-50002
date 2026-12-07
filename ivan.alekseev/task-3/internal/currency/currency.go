package currency

import (
	"fmt"
	"strconv"
	"strings"
)

type Rate float64

func (rate *Rate) UnmarshalText(text []byte) error {
	valueText := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	value, err := strconv.ParseFloat(valueText, 64)
	if err != nil {
		return fmt.Errorf("parse currency value: %w", err)
	}

	*rate = Rate(value)

	return nil
}

type Currency struct {
	NumCode  int    `xml:"NumCode" json:"num_code"`
	CharCode string `xml:"CharCode" json:"char_code"`
	Value    Rate   `xml:"Value" json:"value"`
}

type currencyRates struct {
	Currencies []Currency `xml:"Valute"`
}
