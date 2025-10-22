package service

import (
	"context"
	"math"
	"sort"

	"converter/internal/rates"
)

type converter struct {
	p rates.Provider
}

func NewConverter(p rates.Provider) ConverterService {
	return &converter{p: p}
}

func (c *converter) ListCurrencies(ctx context.Context) ([]Currency, error) {
	items, err := c.p.Currencies(ctx)
	if err != nil {
		return nil, NewUpstream("provider error")
	}
	out := make([]Currency, len(items))
	for i, it := range items {
		out[i] = Currency{Code: it.Code, Name: it.Name}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func (c *converter) Convert(ctx context.Context, from, to, amount string) (float64, float64, string, error) {
	if from == "" || to == "" || amount == "" {
		return 0, 0, "", NewInvalidArgs("empty arguments")
	}
	perUnit, converted, date, err := c.p.Convert(ctx, from, to, amount)
	if err != nil {
		return 0, 0, "", NewUpstream("conversion failed")
	}
	return round2(perUnit), round2(converted), date, nil
}
