package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
)

func isEmptyJSONArray(trimmed []byte) bool {
	return len(trimmed) >= 2 && trimmed[0] == '[' && trimmed[len(trimmed)-1] == ']' &&
		len(bytes.TrimSpace(trimmed[1:len(trimmed)-1])) == 0
}

type timelineTotals map[string]json.RawMessage

func (m *timelineTotals) UnmarshalJSON(data []byte) error {
	if isEmptyJSONArray(data) {
		*m = timelineTotals{}
		return nil
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	for key, value := range values {
		if isEmptyJSONArray(value) {
			delete(values, key)
		}
	}
	*m = values
	return nil
}

// DealsTimelinePeriod is a single reporting interval. Count can be supplied in wrapped periods.
type DealsTimelinePeriod struct {
	PeriodStart     string                     `json:"period_start,omitempty"`
	PeriodEnd       string                     `json:"period_end,omitempty"`
	Count           *int                       `json:"count,omitempty"`
	Totals          map[string]json.RawMessage `json:"totals,omitzero"`
	TotalsConverted map[string]json.RawMessage `json:"totals_converted,omitzero"`
	Deals           []json.RawMessage          `json:"deals,omitzero"`
}

type periodFields DealsTimelinePeriod
type periodWire struct {
	periodFields
	Totals          timelineTotals `json:"totals"`
	TotalsConverted timelineTotals `json:"totals_converted"`
}

func (w periodWire) period() (DealsTimelinePeriod, error) {
	if w.PeriodStart == "" && w.PeriodEnd == "" && w.Count == nil && w.Deals == nil && w.Totals == nil && w.TotalsConverted == nil {
		return DealsTimelinePeriod{}, fmt.Errorf("decode deals timeline: unrecognized period object")
	}
	p := DealsTimelinePeriod(w.periodFields)
	p.Totals = w.Totals
	p.TotalsConverted = w.TotalsConverted
	return p, nil
}

func (p *DealsTimelinePeriod) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		return nil
	}
	var w periodWire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	period, err := w.period()
	if err != nil {
		return err
	}
	*p = period
	return nil
}

// DealsTimeline retains the object returned by the v1 API. Array responses
// are available under the "periods" key.
type DealsTimeline map[string]any

type timelineData DealsTimeline

func (t *timelineData) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '[' {
		var objects []map[string]any
		d := json.NewDecoder(bytes.NewReader(data))
		d.UseNumber()
		if err := d.Decode(&objects); err != nil {
			return err
		}
		periods := make([]any, len(objects))
		for i, object := range objects {
			if object == nil {
				return nullPeriodError(i)
			}
			periods[i] = object
		}
		*t = timelineData{"periods": periods}
		return nil
	}
	return json.Unmarshal(data, (*map[string]any)(t))
}

func nullPeriodError(index int) error {
	return fmt.Errorf("period %d: %w", index, &json.UnmarshalTypeError{Value: "null", Type: reflect.TypeFor[DealsTimelinePeriod]()})
}

type timelinePeriods []DealsTimelinePeriod

func (t *timelinePeriods) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '{' {
		var object struct {
			periodWire
			Periods json.RawMessage `json:"periods"`
		}
		if err := json.Unmarshal(data, &object); err != nil {
			return err
		}
		if object.Periods != nil {
			return t.decodeArray(object.Periods)
		}
		p, err := object.period()
		if err != nil {
			return err
		}
		*t = timelinePeriods{p}
		return nil
	}
	return t.decodeArray(data)
}

func (t *timelinePeriods) decodeArray(data []byte) error {
	var entries []*periodWire
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}
	if entries == nil {
		*t = nil
		return nil
	}
	periods := make(timelinePeriods, len(entries))
	for i, p := range entries {
		if p == nil {
			return nullPeriodError(i)
		}
		period, err := p.period()
		if err != nil {
			return fmt.Errorf("period %d: %w", i, err)
		}
		periods[i] = period
	}
	*t = periods
	return nil
}

// TimelinePeriods returns the reporting periods with deal and total values kept as raw JSON.
func (s *DealsService) TimelinePeriods(ctx context.Context, opts ...DealsOption) ([]DealsTimelinePeriod, error) {
	cfg := newDealsOptions(opts)
	var payload struct {
		Data timelinePeriods `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, "/deals/timeline", cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	return payload.Data, nil
}

// ArchivedTimelinePeriods returns reporting periods for archived deals.
func (s *DealsService) ArchivedTimelinePeriods(ctx context.Context, opts ...DealsOption) ([]DealsTimelinePeriod, error) {
	cfg := newDealsOptions(opts)
	var payload struct {
		Data timelinePeriods `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, "/deals/timeline/archived", cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	return payload.Data, nil
}
