package v1

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type DealsSummaryValues struct {
	Count                   int     `json:"count,omitempty"`
	Value                   float64 `json:"value,omitempty"`
	ValueConverted          float64 `json:"value_converted,omitempty"`
	ValueConvertedFormatted string  `json:"value_converted_formatted,omitempty"`
	ValueFormatted          string  `json:"value_formatted,omitempty"`
}

type DealsSummaryWeightedValues struct {
	Count          int     `json:"count,omitempty"`
	Value          float64 `json:"value,omitempty"`
	ValueFormatted string  `json:"value_formatted,omitempty"`
}

type DealsSummary struct {
	TotalCount                                   int                         `json:"total_count,omitempty"`
	TotalCurrencyConvertedValue                  float64                     `json:"total_currency_converted_value,omitempty"`
	TotalCurrencyConvertedValueFormatted         string                      `json:"total_currency_converted_value_formatted,omitempty"`
	TotalWeightedCurrencyConvertedValue          float64                     `json:"total_weighted_currency_converted_value,omitempty"`
	TotalWeightedCurrencyConvertedValueFormatted string                      `json:"total_weighted_currency_converted_value_formatted,omitempty"`
	ValuesTotal                                  *DealsSummaryValues         `json:"values_total,omitempty"`
	WeightedValuesTotal                          *DealsSummaryWeightedValues `json:"weighted_values_total,omitempty"`
}

// The service accepts empty arrays for absent totals without changing how
// encoding/json decodes a caller's own struct embedding DealsSummary.
type summaryData DealsSummary

func (s *summaryData) UnmarshalJSON(data []byte) error {
	type summary DealsSummary
	wire := struct {
		*summary
		Values   json.RawMessage `json:"values_total"`
		Weighted json.RawMessage `json:"weighted_values_total"`
	}{summary: (*summary)(s)}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	if err := decodeTotals(wire.Values, &s.ValuesTotal); err != nil {
		return fmt.Errorf("decode values_total: %w", err)
	}
	return decodeTotals(wire.Weighted, &s.WeightedValuesTotal)
}

func decodeTotals[T any](raw json.RawMessage, dst **T) error {
	if raw == nil {
		return nil
	}
	if isEmptyJSONArray(raw) {
		*dst = nil
		return nil
	}
	return json.Unmarshal(raw, dst)
}

// DealsSummaryReport preserves currency breakdowns and distinguishes an absent amount from zero.
type DealsSummaryReport struct {
	TotalCount                                   *int              `json:"total_count,omitempty"`
	TotalCurrencyConvertedValue                  *float64          `json:"total_currency_converted_value,omitempty"`
	TotalCurrencyConvertedValueFormatted         string            `json:"total_currency_converted_value_formatted,omitempty"`
	TotalWeightedCurrencyConvertedValue          *float64          `json:"total_weighted_currency_converted_value,omitempty"`
	TotalWeightedCurrencyConvertedValueFormatted string            `json:"total_weighted_currency_converted_value_formatted,omitempty"`
	ValuesTotal                                  DealsReportTotals `json:"values_total,omitzero"`
	WeightedValuesTotal                          DealsReportTotals `json:"weighted_values_total,omitzero"`
}

// DealsReportTotals contains either a flat total or a breakdown by currency.
type DealsReportTotals struct {
	Flat       *DealsCurrencyValue
	ByCurrency map[string]DealsCurrencyValue
}

// DealsCurrencyValue contains the reported counts, amounts and formatted values for a total.
type DealsCurrencyValue struct {
	Count                   *int     `json:"count,omitempty"`
	Value                   *float64 `json:"value,omitempty"`
	ValueConverted          *float64 `json:"value_converted,omitempty"`
	ValueConvertedFormatted string   `json:"value_converted_formatted,omitempty"`
	ValueFormatted          string   `json:"value_formatted,omitempty"`
}

func (t *DealsReportTotals) UnmarshalJSON(data []byte) error {
	if isEmptyJSONArray(data) {
		*t = DealsReportTotals{}
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if len(fields) == 0 {
		*t = DealsReportTotals{}
		return nil
	}
	for key := range fields {
		switch strings.ToLower(key) {
		case "count", "value", "value_converted", "value_formatted", "value_converted_formatted":
			var flat DealsCurrencyValue
			if err := json.Unmarshal(data, &flat); err != nil {
				return err
			}
			*t = DealsReportTotals{Flat: &flat}
			return nil
		}
	}
	var currencies map[string]DealsCurrencyValue
	if err := json.Unmarshal(data, &currencies); err != nil {
		return err
	}
	*t = DealsReportTotals{ByCurrency: currencies}
	return nil
}

func (t DealsReportTotals) MarshalJSON() ([]byte, error) {
	if t.Flat != nil {
		if t.ByCurrency != nil {
			return nil, fmt.Errorf("deals report totals contain both flat and currency values")
		}
		return json.Marshal(t.Flat)
	}
	return json.Marshal(t.ByCurrency)
}

// SummaryReport returns the summary with currency breakdowns and optional amounts.
func (s *DealsService) SummaryReport(ctx context.Context, opts ...DealsOption) (*DealsSummaryReport, error) {
	return getDealsSummary[DealsSummaryReport](s, ctx, opts)
}

// ArchivedSummaryReport returns the same breakdown for archived deals.
func (s *DealsService) ArchivedSummaryReport(ctx context.Context, opts ...DealsOption) (*DealsSummaryReport, error) {
	return getArchivedDealsSummary[DealsSummaryReport](s, ctx, opts)
}

func getDealsSummary[T summaryData | DealsSummaryReport](s *DealsService, ctx context.Context, opts []DealsOption) (*T, error) {
	cfg := newDealsOptions(opts)
	var payload struct {
		Data *T `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, "/deals/summary", cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, fmt.Errorf("missing deals summary data in response")
	}
	return payload.Data, nil
}

func getArchivedDealsSummary[T summaryData | DealsSummaryReport](s *DealsService, ctx context.Context, opts []DealsOption) (*T, error) {
	cfg := newDealsOptions(opts)
	var payload struct {
		Data *T `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, "/deals/summary/archived", cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, fmt.Errorf("missing archived deals summary data in response")
	}
	return payload.Data, nil
}
