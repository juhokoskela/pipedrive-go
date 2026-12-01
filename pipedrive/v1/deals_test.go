package v1

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestDealsService_Summary(t *testing.T) {
	t.Parallel()

	t.Run("decodes currency-keyed maps and explicit zeros", func(t *testing.T) {
		t.Parallel()

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/deals/summary" || r.URL.Query().Get("status") != "open" {
				t.Fatalf("unexpected request: %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":{"total_count":3,"total_currency_converted_value":123.5,"total_weighted_currency_converted_value":60,"values_total":{"EUR":{"value":100.5,"count":2,"value_converted":100.5},"USD":{"value":0,"count":1,"value_converted":0},"GBP":{"value":23,"count":1}},"weighted_values_total":{"EUR":{"value":60,"count":2}}}}`))
		})

		summary, err := client.Deals.SummaryReport(context.Background(), WithDealsQuery(url.Values{"status": {"open"}}))
		if err != nil {
			t.Fatalf("Summary error: %v", err)
		}
		if summary.TotalCount == nil || *summary.TotalCount != 3 || summary.TotalCurrencyConvertedValue == nil || *summary.TotalCurrencyConvertedValue != 123.5 {
			t.Fatalf("unexpected overall totals: %+v", summary)
		}
		eur, usd, gbp := summary.ValuesTotal.ByCurrency["EUR"], summary.ValuesTotal.ByCurrency["USD"], summary.ValuesTotal.ByCurrency["GBP"]
		if eur.Count == nil || *eur.Count != 2 || eur.ValueConverted == nil || *eur.ValueConverted != 100.5 {
			t.Fatalf("EUR totals = %+v", eur)
		}
		if usd.ValueConverted == nil || *usd.ValueConverted != 0 || gbp.ValueConverted != nil {
			t.Fatalf("converted amounts: USD %v, GBP %v", usd.ValueConverted, gbp.ValueConverted)
		}
		if weighted := summary.WeightedValuesTotal.ByCurrency["EUR"].Value; weighted == nil || *weighted != 60 {
			t.Fatalf("weighted EUR = %v", weighted)
		}
	})

	t.Run("tolerates PHP empty arrays, preserves zero totals on marshal, and rejects non-empty arrays", func(t *testing.T) {
		t.Parallel()

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":{"total_count":0,"total_currency_converted_value":0,"total_weighted_currency_converted_value":0,"values_total":[ ],"weighted_values_total":[]}}`))
		})
		summary, err := client.Deals.SummaryReport(context.Background())
		if err != nil || summary.ValuesTotal.ByCurrency != nil || summary.WeightedValuesTotal.ByCurrency != nil {
			t.Fatalf("err=%v summary=%#v", err, summary)
		}
		if encoded, err := json.Marshal(summary); err != nil || !strings.Contains(string(encoded), `"total_count":0`) || !strings.Contains(string(encoded), `"total_currency_converted_value":0`) {
			t.Fatalf("expected zero totals preserved: err=%v json=%s", err, encoded)
		}

		badClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":{"values_total":[1]}}`))
		})
		if _, err := badClient.Deals.Summary(context.Background()); err == nil {
			t.Fatalf("expected error for non-empty values_total array")
		}
	})
}

func TestDealsService_ArchivedSummary(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/deals/summary/archived" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"total_count":1,"values_total":[]}}`))
	})

	summary, err := client.Deals.ArchivedSummary(context.Background())
	if err != nil || summary.TotalCount != 1 {
		t.Fatalf("err=%v summary=%#v", err, summary)
	}
}

func TestDealsService_Timeline(t *testing.T) {
	t.Parallel()

	t.Run("decodes period array, PHP empty totals, raw deals, and preserves empty vs omitted deals", func(t *testing.T) {
		t.Parallel()

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/deals/timeline" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":[{"period_start":"2026-11-01 00:00:00","period_end":"2026-11-30 23:59:59","totals":{"count":1,"open_values":[ ],"won_values":{"EUR":5000}},"totals_converted":{"won_values":9007199254740993},"deals":[{"id":101,"won_time":"2026-11-10","cf":9007199254740993}]},{"period_start":"2026-12-01 00:00:00","period_end":"2026-12-31 23:59:59","totals":[],"totals_converted":[],"deals":[]}]}`))
		})

		timeline, err := client.Deals.TimelinePeriods(context.Background())
		if err != nil || len(timeline) != 2 {
			t.Fatalf("err=%v timeline=%#v", err, timeline)
		}
		p0, p1 := timeline[0], timeline[1]
		if p0.PeriodStart != "2026-11-01 00:00:00" || string(p0.Totals["count"]) != "1" || p0.Totals["open_values"] != nil || string(p0.TotalsConverted["won_values"]) != "9007199254740993" || len(p0.Deals) != 1 || !strings.Contains(string(p0.Deals[0]), "9007199254740993") {
			t.Fatalf("unexpected period 0: %#v", p0)
		}
		if p1.Totals == nil || len(p1.Totals) != 0 || p1.TotalsConverted == nil || len(p1.TotalsConverted) != 0 || p1.Deals == nil || len(p1.Deals) != 0 {
			t.Fatalf("unexpected period 1: %#v", p1)
		}
		if encoded, err := json.Marshal(p1); err != nil || !strings.Contains(string(encoded), `"deals":[]`) {
			t.Fatalf("expected empty deals preserved on marshal: err=%v json=%s", err, encoded)
		}
	})

	t.Run("accepts single-object and null data and rejects invalid shapes", func(t *testing.T) {
		t.Parallel()

		for _, tc := range []struct {
			body    string
			wantLen int
			wantErr bool
		}{
			{`{"success":true,"data":{"period_start":"2026-11-01","period_end":"2026-11-30","totals":{"count":1}}}`, 1, false},
			{`{"success":true,"data":null}`, 0, false},
			{`{"success":true,"data":{"periods":[]}}`, 0, false},
			{`{"success":true,"data":{"unexpected":"shape"}}`, 0, true},
			{`{"success":true,"data":[{"totals":[]}]}`, 1, false},
			{`{"success":true,"data":"bad"}`, 0, true},
			{`{"success":true,"data":[null]}`, 0, true},
			{`{"success":true,"data":[{"period_start":"2026-11-01","period_end":"2026-11-30","totals":[1]}]}`, 0, true},
		} {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			})
			timeline, err := client.Deals.TimelinePeriods(context.Background())
			if tc.wantErr {
				if err == nil {
					t.Fatalf("body=%s: expected error", tc.body)
				}
				continue
			}
			if err != nil || len(timeline) != tc.wantLen {
				t.Fatalf("body=%s: err=%v len=%d", tc.body, err, len(timeline))
			}
			if tc.wantLen == 1 {
				if encoded, _ := json.Marshal(timeline[0]); strings.Contains(string(encoded), `"deals"`) {
					t.Fatalf("expected nil deals omitted on marshal: %s", encoded)
				}
			}
		}
	})
}

func TestDealsService_ArchivedTimeline(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/deals/timeline/archived" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"period_start":"2026-11-01","period_end":"2026-11-30","deals":[]}]}`))
	})

	timeline, err := client.Deals.ArchivedTimelinePeriods(context.Background())
	if err != nil || len(timeline) != 1 || timeline[0].PeriodStart != "2026-11-01" {
		t.Fatalf("err=%v timeline=%#v", err, timeline)
	}
}

func TestDealsService_Changelog(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/9/changelog" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"field_key":"title"}],"additional_data":{"next_cursor":"c2"}}`))
	})

	changes, page, err := client.Deals.Changelog(context.Background(), DealID(9))
	if err != nil {
		t.Fatalf("Changelog error: %v", err)
	}
	if len(changes) != 1 || changes[0]["field_key"] != "title" {
		t.Fatalf("unexpected changes: %#v", changes)
	}
	if page == nil || page.NextCursor == nil || *page.NextCursor != "c2" {
		t.Fatalf("unexpected page: %#v", page)
	}
}

func TestDealsService_ListFiles(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/5/files" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":11,"name":"file.txt"}],"additional_data":{"pagination":{"start":0,"limit":1,"more_items_in_collection":false}}}`))
	})

	files, page, err := client.Deals.ListFiles(context.Background(), DealID(5))
	if err != nil {
		t.Fatalf("ListFiles error: %v", err)
	}
	if len(files) != 1 || files[0].ID != 11 {
		t.Fatalf("unexpected files: %#v", files)
	}
	if page == nil || page.Limit != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
}

func TestDealsService_ListMailMessages(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/6/mailMessages" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("include_body"); got != "1" {
			t.Fatalf("unexpected include_body: %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":21,"subject":"Hello"}],"additional_data":{"pagination":{"start":0,"limit":1,"more_items_in_collection":false}}}`))
	})

	messages, page, err := client.Deals.ListMailMessages(
		context.Background(),
		DealID(6),
		WithDealsMailMessagesIncludeBody(true),
	)
	if err != nil {
		t.Fatalf("ListMailMessages error: %v", err)
	}
	if len(messages) != 1 || messages[0].ID != 21 {
		t.Fatalf("unexpected messages: %#v", messages)
	}
	if page == nil || page.Limit != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
}

func TestDealsService_ListParticipants(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/8/participants" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":13,"name":"Person"}],"additional_data":{"pagination":{"start":0,"limit":1,"more_items_in_collection":false}}}`))
	})

	participants, page, err := client.Deals.ListParticipants(context.Background(), DealID(8))
	if err != nil {
		t.Fatalf("ListParticipants error: %v", err)
	}
	if len(participants) != 1 || participants[0].ID != 13 {
		t.Fatalf("unexpected participants: %#v", participants)
	}
	if page == nil || page.Limit != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
}

func TestDealsService_AddParticipant(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/10/participants" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if payload["person_id"] != float64(44) {
			t.Fatalf("unexpected person_id: %#v", payload["person_id"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":44,"name":"Participant"}}`))
	})

	person, err := client.Deals.AddParticipant(context.Background(), DealID(10), PersonID(44))
	if err != nil {
		t.Fatalf("AddParticipant error: %v", err)
	}
	if person.ID != 44 {
		t.Fatalf("unexpected person: %#v", person)
	}
}

func TestDealsService_DeleteParticipant(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/10/participants/55" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	})

	ok, err := client.Deals.DeleteParticipant(context.Background(), DealID(10), DealParticipantID(55))
	if err != nil {
		t.Fatalf("DeleteParticipant error: %v", err)
	}
	if !ok {
		t.Fatalf("expected delete success")
	}
}

func TestDealsService_ParticipantsChangelog(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/12/participantsChangelog" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"action":"added"}],"additional_data":{"next_cursor":"n1"}}`))
	})

	changes, page, err := client.Deals.ParticipantsChangelog(context.Background(), DealID(12))
	if err != nil {
		t.Fatalf("ParticipantsChangelog error: %v", err)
	}
	if len(changes) != 1 || changes[0]["action"] != "added" {
		t.Fatalf("unexpected changes: %#v", changes)
	}
	if page == nil || page.NextCursor == nil || *page.NextCursor != "n1" {
		t.Fatalf("unexpected page: %#v", page)
	}
}

func TestDealsService_ListUpdates(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/17/flow" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"type":"note"}],"additional_data":{"pagination":{"start":0,"limit":1,"more_items_in_collection":false}}}`))
	})

	updates, page, err := client.Deals.ListUpdates(context.Background(), DealID(17))
	if err != nil {
		t.Fatalf("ListUpdates error: %v", err)
	}
	if len(updates) != 1 || updates[0]["type"] != "note" {
		t.Fatalf("unexpected updates: %#v", updates)
	}
	if page == nil || page.Limit != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
}

func TestDealsService_ListUsers(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/20/permittedUsers" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":9,"name":"User"}]}`))
	})

	users, err := client.Deals.ListUsers(context.Background(), DealID(20))
	if err != nil {
		t.Fatalf("ListUsers error: %v", err)
	}
	if len(users) != 1 || users[0].ID != 9 {
		t.Fatalf("unexpected users: %#v", users)
	}
}

func TestDealsService_Merge(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/22/merge" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if payload["merge_with_id"] != float64(23) {
			t.Fatalf("unexpected merge_with_id: %#v", payload["merge_with_id"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":22,"title":"Merged"}}`))
	})

	deal, err := client.Deals.Merge(context.Background(), DealID(22), DealID(23))
	if err != nil {
		t.Fatalf("Merge error: %v", err)
	}
	if deal.ID != 22 || deal.Title != "Merged" {
		t.Fatalf("unexpected deal: %#v", deal)
	}
}

func TestDealsService_Duplicate(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/24/duplicate" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":99,"title":"Duplicate"}}`))
	})

	deal, err := client.Deals.Duplicate(context.Background(), DealID(24))
	if err != nil {
		t.Fatalf("Duplicate error: %v", err)
	}
	if deal.ID != 99 {
		t.Fatalf("unexpected deal: %#v", deal)
	}
}

func TestDealsService_ArchivedSummaryReport(t *testing.T) {
	for _, tc := range []struct{ name, totals string }{
		{"flat", `{"value":0}`},
		{"currency", `{"EUR":{"value":0}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/deals/summary/archived" {
					t.Errorf("path = %s", r.URL.Path)
				}
				_, _ = w.Write([]byte(`{"data":{"values_total":` + tc.totals + `}}`))
			})
			got, err := client.Deals.ArchivedSummaryReport(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			b, err := json.Marshal(got)
			if err != nil || string(b) != `{"values_total":`+tc.totals+`}` {
				t.Fatalf("got %s, %v", b, err)
			}
		})
	}
}
