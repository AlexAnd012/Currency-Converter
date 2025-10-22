package rates

import "context"

type Currency struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Provider interface {
	Currencies(ctx context.Context) ([]Currency, error)
	Convert(ctx context.Context, from, to, amountStr string) (rate float64, converted float64, date string, err error)
}
