package service

import "context"

type Currency struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ConverterService interface {
	ListCurrencies(ctx context.Context) ([]Currency, error)
	Convert(ctx context.Context, from, to, amount string) (rate float64, result float64, date string, err error)
}
