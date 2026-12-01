package v1_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/juhokoskela/pipedrive-go/v2/pipedrive"
	v1 "github.com/juhokoskela/pipedrive-go/v2/pipedrive/v1"
)

var (
	// These are valid external positional literals from the v2.0.0 release.
	_ = v1.DealsSummaryValues{1, 2, 3, "", ""}
	_ = v1.DealsSummaryWeightedValues{1, 2, ""}
	_ = v1.DealsSummary{1, 2, "", 3, "", nil, nil}
	_ = v1.Filter{1, "", "", nil, 0, false, nil, nil, 0, false, nil}

	_ *v1.DealsSummaryValues         = v1.DealsSummary{}.ValuesTotal
	_ *v1.DealsSummaryWeightedValues = v1.DealsSummary{}.WeightedValuesTotal
	_ float64                        = v1.DealsSummaryValues{}.ValueConverted
	_                                = map[v1.DealsSummary]bool{}
	_                                = map[v1.DealsSummaryValues]bool{}
	_                                = map[v1.DealsSummaryWeightedValues]bool{}
	_                                = v1.DealsTimeline{"periods": []any{}}
)

func TestReportingResponseCompatibility(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	c, err := v1.NewClient(pipedrive.Config{BaseURL: srv.URL, HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	for _, get := range []func(context.Context, ...v1.DealsOption) (v1.DealsTimeline, error){c.Deals.Timeline, c.Deals.ArchivedTimeline} {
		for _, periods := range []string{"[]", `[{"count":1}]`} {
			body = `{"success":true,"data":{"periods":` + periods + `}}`
			got, err := get(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			b, err := json.Marshal(got["periods"])
			if err != nil || string(b) != periods {
				t.Fatalf("periods = %s, %v", b, err)
			}
		}
		body = `{"success":true,"data":[{"period_start":"2026-01","totals":{"value":9007199254740993}}]}`
		got, err := get(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(got["periods"])
		if string(b) != `[{"period_start":"2026-01","totals":{"value":9007199254740993}}]` {
			t.Fatalf("periods = %s", b)
		}
		for _, malformed := range []string{`"bad"`, `[1]`, `[null]`} {
			body = `{"success":true,"data":` + malformed + `}`
			_, err = get(t.Context())
			var typeErr *json.UnmarshalTypeError
			if !errors.As(err, &typeErr) {
				t.Fatalf("%s: error = %v", malformed, err)
			}
		}
	}
	for _, get := range []func(context.Context, ...v1.DealsOption) (*v1.DealsSummary, error){c.Deals.Summary, c.Deals.ArchivedSummary} {
		body = `{"success":true,"data":{"total_count":1,"values_total":{"count":2,"value":10},"weighted_values_total":{"count":2,"value":5}}}`
		got, err := get(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got.ValuesTotal.Value != 10 || got.WeightedValuesTotal.Value != 5 {
			t.Fatalf("flat summary = %+v", got)
		}
		body = `{"success":true,"data":{"values_total":[1]}}`
		_, err = get(t.Context())
		var typeErr *json.UnmarshalTypeError
		if !errors.As(err, &typeErr) {
			t.Fatalf("error = %v", err)
		}
	}
}

func TestSummaryPresenceAndReuse(t *testing.T) {
	var s v1.DealsSummaryReport
	for _, tc := range []struct{ input, want string }{
		{`{"total_count":0,"total_currency_converted_value":42}`, `{"total_count":0,"total_currency_converted_value":42}`},
		{`{"total_count":1}`, `{"total_count":1,"total_currency_converted_value":42}`},
		{`null`, `{"total_count":1,"total_currency_converted_value":42}`},
		{`{"total_weighted_currency_converted_value":0}`, `{"total_count":1,"total_currency_converted_value":42,"total_weighted_currency_converted_value":0}`},
	} {
		if err := json.Unmarshal([]byte(tc.input), &s); err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		var got, want map[string]float64
		if err = json.Unmarshal(b, &got); err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal([]byte(tc.want), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("after %s: got %s, want %s", tc.input, b, tc.want)
		}
	}
}

func TestWrappedTimelinePeriodCount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"periods":[{"count":1}]}}`))
	}))
	defer srv.Close()
	c, err := v1.NewClient(pipedrive.Config{BaseURL: srv.URL, HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	periods, err := c.Deals.TimelinePeriods(t.Context())
	if err != nil || len(periods) != 1 {
		t.Fatalf("periods = %#v, %v", periods, err)
	}
	if periods[0].Count == nil || *periods[0].Count != 1 {
		t.Fatalf("count = %v", periods[0].Count)
	}
}

func TestReleasedSummaryReuse(t *testing.T) {
	s := v1.DealsSummary{TotalCount: 7, TotalCurrencyConvertedValue: 42}
	if err := json.Unmarshal([]byte("null"), &s); err != nil || s.TotalCount != 7 || s.TotalCurrencyConvertedValue != 42 {
		t.Fatalf("null: %+v, %v", s, err)
	}
	if err := json.Unmarshal([]byte(`{"total_count":1}`), &s); err != nil || s.TotalCount != 1 || s.TotalCurrencyConvertedValue != 42 {
		t.Fatalf("partial: %+v, %v", s, err)
	}
}

func TestEmptyPeriodTotalsRoundTrip(t *testing.T) {
	var p v1.DealsTimelinePeriod
	if err := json.Unmarshal([]byte(`{"totals":[]}`), &p); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var copy v1.DealsTimelinePeriod
	if err := json.Unmarshal(b, &copy); err != nil {
		t.Fatalf("round trip via %s: %v", b, err)
	}
	if string(b) != `{"totals":{}}` || !reflect.DeepEqual(p, copy) {
		t.Fatalf("empty totals: %s, %+v", b, copy)
	}
}
