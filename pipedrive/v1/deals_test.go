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

	t.Run("decodes currency-keyed maps and preserves explicit zeros", func(t *testing.T) {
		t.Parallel()

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Fatalf("unexpected method: %s", r.Method)
			}
			if r.URL.Path != "/deals/summary" {
				t.Fatalf("unexpected path: %s", r.URL.Path)
			}
			if got := r.URL.Query().Get("status"); got != "open" {
				t.Fatalf("unexpected status: %q", got)
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"success": true,
				"data": {
					"total_count": 3,
					"total_currency_converted_value": 123.5,
					"total_weighted_currency_converted_value": 60,
					"values_total": {
						"EUR": {"value": 100.5, "count": 2, "value_converted": 100.5, "value_formatted": "€100.50", "value_converted_formatted": "€100.50"},
						"USD": {"value": 0, "count": 1, "value_converted": 0},
						"GBP": {"value": 23, "count": 1}
					},
					"weighted_values_total": {
						"EUR": {"value": 60, "count": 2, "value_formatted": "€60"}
					}
				}
			}`))
		})

		query := url.Values{}
		query.Set("status", "open")
		summary, err := client.Deals.Summary(context.Background(), WithDealsQuery(query))
		if err != nil {
			t.Fatalf("Summary error: %v", err)
		}
		if summary.TotalCount != 3 || summary.TotalCurrencyConvertedValue != 123.5 || summary.TotalWeightedCurrencyConvertedValue != 60 {
			t.Fatalf("unexpected summary totals: %#v", summary)
		}
		eur, ok := summary.ValuesTotal["EUR"]
		if !ok || eur.Count != 2 || eur.Value != 100.5 || eur.ValueConverted == nil || *eur.ValueConverted != 100.5 {
			t.Fatalf("unexpected EUR bucket: %#v", eur)
		}
		usd, ok := summary.ValuesTotal["USD"]
		if !ok || usd.Value != 0 || usd.ValueConverted == nil || *usd.ValueConverted != 0 {
			t.Fatalf("expected explicit zero value_converted on USD: %#v", usd)
		}
		gbp, ok := summary.ValuesTotal["GBP"]
		if !ok || gbp.ValueConverted != nil {
			t.Fatalf("expected nil value_converted on GBP: %#v", gbp)
		}
		if wEur := summary.WeightedValuesTotal["EUR"]; wEur.Value != 60 || wEur.Count != 2 {
			t.Fatalf("unexpected weighted EUR bucket: %#v", wEur)
		}
	})

	t.Run("tolerates PHP empty arrays and preserves zero totals on marshal", func(t *testing.T) {
		t.Parallel()

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":{"total_count":0,"total_currency_converted_value":0,"total_weighted_currency_converted_value":0,"values_total":[ ],"weighted_values_total":[]}}`))
		})

		summary, err := client.Deals.Summary(context.Background())
		if err != nil {
			t.Fatalf("Summary error: %v", err)
		}
		if summary.ValuesTotal != nil || summary.WeightedValuesTotal != nil {
			t.Fatalf("expected nil empty currency maps: %#v", summary)
		}
		encoded, err := json.Marshal(summary)
		if err != nil {
			t.Fatalf("marshal summary: %v", err)
		}
		for _, want := range []string{`"total_count":0`, `"total_currency_converted_value":0`, `"total_weighted_currency_converted_value":0`} {
			if !strings.Contains(string(encoded), want) {
				t.Fatalf("expected %s in %s", want, encoded)
			}
		}
	})

	t.Run("rejects non-empty array in currency map", func(t *testing.T) {
		t.Parallel()

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":{"values_total":[1]}}`))
		})

		if _, err := client.Deals.Summary(context.Background()); err == nil {
			t.Fatalf("expected error for non-empty values_total array")
		}
	})
}

func TestDealsService_ArchivedSummary(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/summary/archived" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"total_count":1,"values_total":[]}}`))
	})

	summary, err := client.Deals.ArchivedSummary(context.Background())
	if err != nil {
		t.Fatalf("ArchivedSummary error: %v", err)
	}
	if summary.TotalCount != 1 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
}

func TestDealsService_Timeline(t *testing.T) {
	t.Parallel()

	t.Run("decodes period array, PHP empty totals maps, expanded refs, and raw deal JSON", func(t *testing.T) {
		t.Parallel()

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Fatalf("unexpected method: %s", r.Method)
			}
			if r.URL.Path != "/deals/timeline" {
				t.Fatalf("unexpected path: %s", r.URL.Path)
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"success": true,
				"data": [
					{
						"period_start": "2026-11-01 00:00:00",
						"period_end": "2026-11-30 23:59:59",
						"totals": {
							"count": 2,
							"values": {"EUR": 5000, "USD": "1000.00"},
							"open_count": 0,
							"open_values": [ ],
							"won_count": 2,
							"won_values": {"EUR": 5000}
						},
						"totals_converted": {"values": 5000, "won_values": 9007199254740993},
						"deals": [
							{
								"id": 101,
								"title": "Acme Won",
								"value": 5000,
								"currency": "EUR",
								"status": "won",
								"user_id": 7,
								"owner_name": "Ada",
								"person_id": {"value": 88, "name": "Matti"},
								"org_id": {"id": 12, "name": "Acme Oy"},
								"pipeline_id": 1,
								"stage_id": 5,
								"probability": 100,
								"won_time": "2026-11-10 14:30:00",
								"d4de1c1518b4531717c676029a45911c340390a6": 9007199254740993
							},
							{
								"id": 102,
								"title": "Zero Deal",
								"value": 0,
								"status": "won",
								"user_id": {"value": 8, "name": "Linus"}
							}
						]
					},
					{
						"period_start": "2026-12-01 00:00:00",
						"period_end": "2026-12-31 23:59:59",
						"totals": [],
						"totals_converted": [],
						"deals": []
					}
				]
			}`))
		})

		timeline, err := client.Deals.Timeline(context.Background())
		if err != nil {
			t.Fatalf("Timeline error: %v", err)
		}
		if len(timeline) != 2 {
			t.Fatalf("expected 2 periods, got %d: %#v", len(timeline), timeline)
		}
		p0 := timeline[0]
		if p0.PeriodStart != "2026-11-01 00:00:00" || p0.Totals == nil || p0.Totals.Count != 2 || p0.Totals.WonCount != 2 || p0.Totals.OpenValues != nil {
			t.Fatalf("unexpected period 0 totals: %#v", p0.Totals)
		}
		if string(p0.TotalsConverted["won_values"]) != "9007199254740993" {
			t.Fatalf("expected 64-bit int preserved in totals_converted: %#v", p0.TotalsConverted)
		}
		if len(p0.Deals) != 2 {
			t.Fatalf("expected 2 deals, got %d", len(p0.Deals))
		}
		d0, d1 := p0.Deals[0], p0.Deals[1]
		if d0.ID != 101 || d0.OwnerID == nil || *d0.OwnerID != 7 || d0.OwnerName != "Ada" ||
			d0.PersonID == nil || *d0.PersonID != 88 || d0.PersonName != "Matti" ||
			d0.OrgID == nil || *d0.OrgID != 12 || d0.OrgName != "Acme Oy" ||
			d0.WonTime != "2026-11-10 14:30:00" {
			t.Fatalf("unexpected deal 0: %#v", d0)
		}
		if !strings.Contains(string(d0.Raw), "9007199254740993") {
			t.Fatalf("expected raw deal JSON to preserve custom field: %s", d0.Raw)
		}
		if d1.ID != 102 || d1.Value == nil || *d1.Value != 0 || d1.OwnerID == nil || *d1.OwnerID != 8 || d1.OwnerName != "Linus" {
			t.Fatalf("unexpected deal 1: %#v", d1)
		}
		if timeline[1].Totals != nil || timeline[1].TotalsConverted != nil || timeline[1].Deals == nil || len(timeline[1].Deals) != 0 {
			t.Fatalf("unexpected period 1: %#v", timeline[1])
		}
	})

	t.Run("accepts single-object and null data and preserves omitted deals", func(t *testing.T) {
		t.Parallel()

		singleClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":{"period_start":"2026-11-01","period_end":"2026-11-30","totals":{"count":1,"open_count":0,"won_count":1}}}`))
		})
		timeline, err := singleClient.Deals.Timeline(context.Background())
		if err != nil || len(timeline) != 1 || timeline[0].PeriodStart != "2026-11-01" || timeline[0].Deals != nil {
			t.Fatalf("unexpected single-object timeline: err=%v timeline=%#v", err, timeline)
		}

		nullClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":null}`))
		})
		empty, err := nullClient.Deals.Timeline(context.Background())
		if err != nil || len(empty) != 0 {
			t.Fatalf("expected empty timeline for null data: err=%v timeline=%#v", err, empty)
		}
	})

	t.Run("rejects invalid timeline shapes", func(t *testing.T) {
		t.Parallel()

		for _, body := range []string{
			`{"success":true,"data":"bad"}`,
			`{"success":true,"data":[null]}`,
			`{"success":true,"data":[{"period_start":"2026-11-01","period_end":"2026-11-30","totals":[1]}]}`,
		} {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(body))
			})
			if _, err := client.Deals.Timeline(context.Background()); err == nil {
				t.Fatalf("expected error for body %s", body)
			}
		}
	})
}

func TestDealsService_ArchivedTimeline(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/deals/timeline/archived" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"period_start":"2026-11-01","period_end":"2026-11-30","deals":[]}]}`))
	})

	timeline, err := client.Deals.ArchivedTimeline(context.Background())
	if err != nil {
		t.Fatalf("ArchivedTimeline error: %v", err)
	}
	if len(timeline) != 1 || timeline[0].PeriodStart != "2026-11-01" {
		t.Fatalf("unexpected archived timeline: %#v", timeline)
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
