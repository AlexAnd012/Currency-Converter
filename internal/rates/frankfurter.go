package rates

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const frankBase = "https://api.frankfurter.app"

type frankLatest struct {
	Amount float64            `json:"amount"`
	Base   string             `json:"base"`
	Date   string             `json:"date"`
	Rates  map[string]float64 `json:"rates"`
}

type Frankfurter struct{ hc *http.Client }

func NewFrankfurter(hc *http.Client) *Frankfurter { return &Frankfurter{hc: hc} }

func (f *Frankfurter) Currencies(ctx context.Context) ([]Currency, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, frankBase+"/currencies", nil)
	res, err := f.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	var m map[string]string
	if err := json.NewDecoder(res.Body).Decode(&m); err != nil {
		return nil, err
	}

	if len(m) == 0 {
		return nil, fmt.Errorf("empty currencies payload from upstream")
	}

	out := make([]Currency, 0, len(m))
	for k, v := range m {
		out = append(out, Currency{Code: k, Name: v})
	}
	return out, nil
}

func (f *Frankfurter) Convert(ctx context.Context, from, to, amountStr string) (float64, float64, string, error) {
	url := fmt.Sprintf("%s/latest?amount=%s&from=%s&to=%s", frankBase, amountStr, from, to)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	res, err := f.hc.Do(req)
	if err != nil {
		return 0, 0, "", err
	}
	defer res.Body.Close()

	var fr frankLatest
	if err := json.NewDecoder(res.Body).Decode(&fr); err != nil {
		return 0, 0, "", err
	}
	if fr.Date == "" || fr.Rates == nil {
		return 0, 0, "", fmt.Errorf("invalid latest payload from upstream")
	}
	converted, ok := fr.Rates[to]
	if !ok {
		return 0, 0, "", fmt.Errorf("no rate for %s in payload", to)
	}

	perUnit := 0.0
	if fr.Amount != 0 {
		perUnit = converted / fr.Amount
	}
	return perUnit, converted, fr.Date, nil
}
