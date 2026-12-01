package v1

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/juhokoskela/pipedrive-go/v2/pipedrive"
)

type Deal struct {
	ID         DealID          `json:"id,omitempty"`
	Title      string          `json:"title,omitempty"`
	Status     string          `json:"status,omitempty"`
	Value      float64         `json:"value,omitempty"`
	Currency   string          `json:"currency,omitempty"`
	OwnerID    *UserID         `json:"user_id,omitempty"`
	PersonID   *PersonID       `json:"person_id,omitempty"`
	OrgID      *OrganizationID `json:"org_id,omitempty"`
	StageID    *StageID        `json:"stage_id,omitempty"`
	PipelineID *PipelineID     `json:"pipeline_id,omitempty"`
	AddTime    *DateTime       `json:"add_time,omitempty"`
	UpdateTime *DateTime       `json:"update_time,omitempty"`
}

func (d *Deal) UnmarshalJSON(data []byte) error {
	type dealAlias Deal
	var wire struct {
		dealAlias
		OwnerID  json.RawMessage `json:"user_id"`
		PersonID json.RawMessage `json:"person_id"`
		OrgID    json.RawMessage `json:"org_id"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	var err error
	wire.dealAlias.OwnerID, _, err = decodeRelatedRef[UserID](wire.OwnerID)
	if err != nil {
		return fmt.Errorf("decode deal user_id: %w", err)
	}
	wire.dealAlias.PersonID, _, err = decodeRelatedRef[PersonID](wire.PersonID)
	if err != nil {
		return fmt.Errorf("decode deal person_id: %w", err)
	}
	wire.dealAlias.OrgID, _, err = decodeRelatedRef[OrganizationID](wire.OrgID)
	if err != nil {
		return fmt.Errorf("decode deal org_id: %w", err)
	}
	*d = Deal(wire.dealAlias)
	return nil
}

func decodeRelatedRef[T ~int64](data json.RawMessage) (*T, string, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, "", nil
	}
	if trimmed[0] == '{' {
		var related struct {
			Value *T     `json:"value"`
			ID    *T     `json:"id"`
			Name  string `json:"name"`
		}
		if err := json.Unmarshal(trimmed, &related); err != nil {
			return nil, "", err
		}
		id := related.Value
		if id == nil || *id <= 0 {
			id = related.ID
		}
		if id != nil && *id <= 0 {
			id = nil
		}
		return id, strings.TrimSpace(related.Name), nil
	}
	var id *T
	if err := json.Unmarshal(trimmed, &id); err != nil {
		return nil, "", err
	}
	if id != nil && *id <= 0 {
		id = nil
	}
	return id, "", nil
}

func isEmptyJSONArray(trimmed []byte) bool {
	return len(trimmed) >= 2 && trimmed[0] == '[' && trimmed[len(trimmed)-1] == ']' &&
		len(bytes.TrimSpace(trimmed[1:len(trimmed)-1])) == 0
}

type phpMap[V any] map[string]V

func (m *phpMap[V]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*m = nil
		return nil
	}
	if trimmed[0] == '[' {
		if isEmptyJSONArray(trimmed) {
			*m = nil
			return nil
		}
		return fmt.Errorf("expected object or empty array")
	}
	var decoded map[string]V
	if err := json.Unmarshal(trimmed, &decoded); err != nil {
		return err
	}
	if len(decoded) == 0 {
		*m = nil
		return nil
	}
	*m = decoded
	return nil
}

type DealsSummaryValues struct {
	Count                   int      `json:"count"`
	Value                   float64  `json:"value"`
	ValueConverted          *float64 `json:"value_converted,omitempty"`
	ValueConvertedFormatted string   `json:"value_converted_formatted,omitempty"`
	ValueFormatted          string   `json:"value_formatted,omitempty"`
}

type DealsSummaryWeightedValues struct {
	Count          int     `json:"count"`
	Value          float64 `json:"value"`
	ValueFormatted string  `json:"value_formatted,omitempty"`
}

type DealsSummary struct {
	TotalCount                                   int                                   `json:"total_count"`
	TotalCurrencyConvertedValue                  float64                               `json:"total_currency_converted_value"`
	TotalCurrencyConvertedValueFormatted         string                                `json:"total_currency_converted_value_formatted,omitempty"`
	TotalWeightedCurrencyConvertedValue          float64                               `json:"total_weighted_currency_converted_value"`
	TotalWeightedCurrencyConvertedValueFormatted string                                `json:"total_weighted_currency_converted_value_formatted,omitempty"`
	ValuesTotal                                  map[string]DealsSummaryValues         `json:"values_total,omitempty"`
	WeightedValuesTotal                          map[string]DealsSummaryWeightedValues `json:"weighted_values_total,omitempty"`
}

func (s *DealsSummary) UnmarshalJSON(data []byte) error {
	type summaryAlias DealsSummary
	var wire struct {
		summaryAlias
		ValuesTotal         phpMap[DealsSummaryValues]         `json:"values_total"`
		WeightedValuesTotal phpMap[DealsSummaryWeightedValues] `json:"weighted_values_total"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	wire.summaryAlias.ValuesTotal = map[string]DealsSummaryValues(wire.ValuesTotal)
	wire.summaryAlias.WeightedValuesTotal = map[string]DealsSummaryWeightedValues(wire.WeightedValuesTotal)
	*s = DealsSummary(wire.summaryAlias)
	return nil
}

type DealsTimelineTotals struct {
	Count              int                        `json:"count"`
	Values             map[string]json.RawMessage `json:"values,omitempty"`
	WeightedValues     map[string]json.RawMessage `json:"weighted_values,omitempty"`
	OpenCount          int                        `json:"open_count"`
	OpenValues         map[string]json.RawMessage `json:"open_values,omitempty"`
	WeightedOpenValues map[string]json.RawMessage `json:"weighted_open_values,omitempty"`
	WonCount           int                        `json:"won_count"`
	WonValues          map[string]json.RawMessage `json:"won_values,omitempty"`
}

func (t *DealsTimelineTotals) UnmarshalJSON(data []byte) error {
	type totalsAlias DealsTimelineTotals
	var wire struct {
		totalsAlias
		Values             phpMap[json.RawMessage] `json:"values"`
		WeightedValues     phpMap[json.RawMessage] `json:"weighted_values"`
		OpenValues         phpMap[json.RawMessage] `json:"open_values"`
		WeightedOpenValues phpMap[json.RawMessage] `json:"weighted_open_values"`
		WonValues          phpMap[json.RawMessage] `json:"won_values"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	wire.totalsAlias.Values = map[string]json.RawMessage(wire.Values)
	wire.totalsAlias.WeightedValues = map[string]json.RawMessage(wire.WeightedValues)
	wire.totalsAlias.OpenValues = map[string]json.RawMessage(wire.OpenValues)
	wire.totalsAlias.WeightedOpenValues = map[string]json.RawMessage(wire.WeightedOpenValues)
	wire.totalsAlias.WonValues = map[string]json.RawMessage(wire.WonValues)
	*t = DealsTimelineTotals(wire.totalsAlias)
	return nil
}

type DealsTimelineDeal struct {
	ID                DealID          `json:"id"`
	Title             string          `json:"title,omitempty"`
	Value             *float64        `json:"value,omitempty"`
	Currency          string          `json:"currency,omitempty"`
	Status            string          `json:"status,omitempty"`
	OwnerID           *UserID         `json:"user_id,omitempty"`
	OwnerName         string          `json:"owner_name,omitempty"`
	PersonID          *PersonID       `json:"person_id,omitempty"`
	PersonName        string          `json:"person_name,omitempty"`
	OrgID             *OrganizationID `json:"org_id,omitempty"`
	OrgName           string          `json:"org_name,omitempty"`
	PipelineID        *PipelineID     `json:"pipeline_id,omitempty"`
	StageID           *StageID        `json:"stage_id,omitempty"`
	Probability       *float64        `json:"probability,omitempty"`
	AddTime           string          `json:"add_time,omitempty"`
	UpdateTime        string          `json:"update_time,omitempty"`
	StageChangeTime   string          `json:"stage_change_time,omitempty"`
	WonTime           string          `json:"won_time,omitempty"`
	FirstWonTime      string          `json:"first_won_time,omitempty"`
	CloseTime         string          `json:"close_time,omitempty"`
	ExpectedCloseDate string          `json:"expected_close_date,omitempty"`
	Raw               json.RawMessage `json:"-"`
}

func (d *DealsTimelineDeal) UnmarshalJSON(data []byte) error {
	type dealAlias DealsTimelineDeal
	var wire struct {
		dealAlias
		OwnerID  json.RawMessage `json:"user_id"`
		PersonID json.RawMessage `json:"person_id"`
		OrgID    json.RawMessage `json:"org_id"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	var err error
	var name string
	wire.dealAlias.OwnerID, name, err = decodeRelatedRef[UserID](wire.OwnerID)
	if err != nil {
		return fmt.Errorf("decode timeline deal user_id: %w", err)
	}
	wire.OwnerName = cmp.Or(strings.TrimSpace(wire.OwnerName), name)
	wire.dealAlias.PersonID, name, err = decodeRelatedRef[PersonID](wire.PersonID)
	if err != nil {
		return fmt.Errorf("decode timeline deal person_id: %w", err)
	}
	wire.PersonName = cmp.Or(strings.TrimSpace(wire.PersonName), name)
	wire.dealAlias.OrgID, name, err = decodeRelatedRef[OrganizationID](wire.OrgID)
	if err != nil {
		return fmt.Errorf("decode timeline deal org_id: %w", err)
	}
	wire.OrgName = cmp.Or(strings.TrimSpace(wire.OrgName), name)
	wire.Raw = bytes.Clone(bytes.TrimSpace(data))
	*d = DealsTimelineDeal(wire.dealAlias)
	return nil
}

type DealsTimelinePeriod struct {
	PeriodStart     string                     `json:"period_start"`
	PeriodEnd       string                     `json:"period_end"`
	Totals          *DealsTimelineTotals       `json:"totals,omitempty"`
	TotalsConverted map[string]json.RawMessage `json:"totals_converted,omitempty"`
	Deals           []DealsTimelineDeal        `json:"deals,omitzero"`
}

func (p *DealsTimelinePeriod) UnmarshalJSON(data []byte) error {
	type periodAlias DealsTimelinePeriod
	var wire struct {
		periodAlias
		Totals          json.RawMessage         `json:"totals"`
		TotalsConverted phpMap[json.RawMessage] `json:"totals_converted"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	trimmedTotals := bytes.TrimSpace(wire.Totals)
	if len(trimmedTotals) > 0 && !bytes.Equal(trimmedTotals, []byte("null")) {
		if trimmedTotals[0] == '[' {
			if !isEmptyJSONArray(trimmedTotals) {
				return fmt.Errorf("decode timeline period totals: expected object or empty array")
			}
		} else {
			var totals DealsTimelineTotals
			if err := json.Unmarshal(trimmedTotals, &totals); err != nil {
				return fmt.Errorf("decode timeline period totals: %w", err)
			}
			wire.periodAlias.Totals = &totals
		}
	}
	wire.periodAlias.TotalsConverted = map[string]json.RawMessage(wire.TotalsConverted)
	*p = DealsTimelinePeriod(wire.periodAlias)
	return nil
}

type DealsTimeline []DealsTimelinePeriod

func (t *DealsTimeline) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*t = nil
		return nil
	}
	switch trimmed[0] {
	case '[':
		var rawPeriods []*DealsTimelinePeriod
		if err := json.Unmarshal(trimmed, &rawPeriods); err != nil {
			return err
		}
		periods := make(DealsTimeline, 0, len(rawPeriods))
		for _, p := range rawPeriods {
			if p == nil {
				return fmt.Errorf("decode deals timeline: null period entry")
			}
			periods = append(periods, *p)
		}
		*t = periods
		return nil
	case '{':
		var single DealsTimelinePeriod
		if err := json.Unmarshal(trimmed, &single); err != nil {
			return err
		}
		*t = DealsTimeline{single}
		return nil
	default:
		return fmt.Errorf("decode deals timeline: unexpected data type")
	}
}

type DealsService struct {
	client *Client
}

type DealsOption interface {
	applyDeals(*dealsOptions)
}

type dealsOptions struct {
	query          url.Values
	requestOptions []pipedrive.RequestOption
}

type dealsOptionFunc func(*dealsOptions)

func (f dealsOptionFunc) applyDeals(cfg *dealsOptions) {
	f(cfg)
}

func WithDealsQuery(values url.Values) DealsOption {
	return dealsOptionFunc(func(cfg *dealsOptions) {
		cfg.query = mergeQueryValues(cfg.query, values)
	})
}

func WithDealsRequestOptions(opts ...pipedrive.RequestOption) DealsOption {
	return dealsOptionFunc(func(cfg *dealsOptions) {
		cfg.requestOptions = append(cfg.requestOptions, opts...)
	})
}

func WithDealsMailMessagesIncludeBody(enabled bool) DealsOption {
	return dealsOptionFunc(func(cfg *dealsOptions) {
		value := "0"
		if enabled {
			value = "1"
		}
		cfg.query = mergeQueryValues(cfg.query, url.Values{"include_body": {value}})
	})
}

func newDealsOptions(opts []DealsOption) dealsOptions {
	var cfg dealsOptions
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt.applyDeals(&cfg)
	}
	return cfg
}

func (s *DealsService) Summary(ctx context.Context, opts ...DealsOption) (*DealsSummary, error) {
	cfg := newDealsOptions(opts)

	var payload struct {
		Data *DealsSummary `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, "/deals/summary", cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, fmt.Errorf("missing deals summary data in response")
	}
	return payload.Data, nil
}

func (s *DealsService) ArchivedSummary(ctx context.Context, opts ...DealsOption) (*DealsSummary, error) {
	cfg := newDealsOptions(opts)

	var payload struct {
		Data *DealsSummary `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, "/deals/summary/archived", cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, fmt.Errorf("missing archived deals summary data in response")
	}
	return payload.Data, nil
}

func (s *DealsService) Timeline(ctx context.Context, opts ...DealsOption) (DealsTimeline, error) {
	cfg := newDealsOptions(opts)

	var payload struct {
		Data DealsTimeline `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, "/deals/timeline", cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	return payload.Data, nil
}

func (s *DealsService) ArchivedTimeline(ctx context.Context, opts ...DealsOption) (DealsTimeline, error) {
	cfg := newDealsOptions(opts)

	var payload struct {
		Data DealsTimeline `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, "/deals/timeline/archived", cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	return payload.Data, nil
}

func (s *DealsService) Changelog(ctx context.Context, id DealID, opts ...DealsOption) ([]map[string]any, *CollectionPagination, error) {
	if err := validateID(id, "deal id"); err != nil {
		return nil, nil, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/changelog", id)

	var payload struct {
		Data           []map[string]any      `json:"data"`
		AdditionalData *CollectionPagination `json:"additional_data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, path, cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, nil, err
	}
	return payload.Data, payload.AdditionalData, nil
}

func (s *DealsService) ListFiles(ctx context.Context, id DealID, opts ...DealsOption) ([]File, *Pagination, error) {
	if err := validateID(id, "deal id"); err != nil {
		return nil, nil, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/files", id)

	var payload struct {
		Data           []File `json:"data"`
		AdditionalData *struct {
			Pagination *Pagination `json:"pagination"`
		} `json:"additional_data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, path, cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, nil, err
	}
	var page *Pagination
	if payload.AdditionalData != nil {
		page = payload.AdditionalData.Pagination
	}
	return payload.Data, page, nil
}

func (s *DealsService) ListMailMessages(ctx context.Context, id DealID, opts ...DealsOption) ([]MailMessage, *Pagination, error) {
	if err := validateID(id, "deal id"); err != nil {
		return nil, nil, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/mailMessages", id)

	var payload struct {
		Data           []MailMessage `json:"data"`
		AdditionalData *struct {
			Pagination *Pagination `json:"pagination"`
		} `json:"additional_data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, path, cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, nil, err
	}
	var page *Pagination
	if payload.AdditionalData != nil {
		page = payload.AdditionalData.Pagination
	}
	return payload.Data, page, nil
}

func (s *DealsService) ListParticipants(ctx context.Context, id DealID, opts ...DealsOption) ([]Person, *Pagination, error) {
	if err := validateID(id, "deal id"); err != nil {
		return nil, nil, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/participants", id)

	var payload struct {
		Data           []Person `json:"data"`
		AdditionalData *struct {
			Pagination *Pagination `json:"pagination"`
		} `json:"additional_data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, path, cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, nil, err
	}
	var page *Pagination
	if payload.AdditionalData != nil {
		page = payload.AdditionalData.Pagination
	}
	return payload.Data, page, nil
}

func (s *DealsService) AddParticipant(ctx context.Context, id DealID, personID PersonID, opts ...DealsOption) (*Person, error) {
	if err := validateID(id, "deal id"); err != nil {
		return nil, err
	}
	if err := validateID(personID, "person id"); err != nil {
		return nil, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/participants", id)

	body := map[string]any{"person_id": int(personID)}
	var payload struct {
		Data *Person `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodPost, path, cfg.query, body, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, fmt.Errorf("missing deal participant data in response")
	}
	return payload.Data, nil
}

func (s *DealsService) DeleteParticipant(ctx context.Context, id DealID, participantID DealParticipantID, opts ...DealsOption) (bool, error) {
	if err := validateID(id, "deal id"); err != nil {
		return false, err
	}
	if err := validateID(participantID, "deal participant id"); err != nil {
		return false, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/participants/%d", id, participantID)

	var payload struct {
		Success *bool `json:"success"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodDelete, path, cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return false, err
	}
	if payload.Success == nil {
		return false, fmt.Errorf("missing deal participant delete success in response")
	}
	return *payload.Success, nil
}

func (s *DealsService) ParticipantsChangelog(ctx context.Context, id DealID, opts ...DealsOption) ([]map[string]any, *CollectionPagination, error) {
	if err := validateID(id, "deal id"); err != nil {
		return nil, nil, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/participantsChangelog", id)

	var payload struct {
		Data           []map[string]any      `json:"data"`
		AdditionalData *CollectionPagination `json:"additional_data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, path, cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, nil, err
	}
	return payload.Data, payload.AdditionalData, nil
}

func (s *DealsService) ListUpdates(ctx context.Context, id DealID, opts ...DealsOption) ([]map[string]any, *Pagination, error) {
	if err := validateID(id, "deal id"); err != nil {
		return nil, nil, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/flow", id)

	var payload struct {
		Data           []map[string]any `json:"data"`
		AdditionalData *struct {
			Pagination *Pagination `json:"pagination"`
		} `json:"additional_data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, path, cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, nil, err
	}
	var page *Pagination
	if payload.AdditionalData != nil {
		page = payload.AdditionalData.Pagination
	}
	return payload.Data, page, nil
}

func (s *DealsService) ListUsers(ctx context.Context, id DealID, opts ...DealsOption) ([]User, error) {
	if err := validateID(id, "deal id"); err != nil {
		return nil, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/permittedUsers", id)

	var payload struct {
		Data userList `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodGet, path, cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	return payload.Data, nil
}

func (s *DealsService) Merge(ctx context.Context, id DealID, mergeWithID DealID, opts ...DealsOption) (*Deal, error) {
	if err := validateID(id, "deal id"); err != nil {
		return nil, err
	}
	if err := validateID(mergeWithID, "merge target deal id"); err != nil {
		return nil, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/merge", id)

	body := map[string]any{"merge_with_id": int(mergeWithID)}
	var payload struct {
		Data *Deal `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodPut, path, cfg.query, body, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, fmt.Errorf("missing merged deal data in response")
	}
	return payload.Data, nil
}

func (s *DealsService) Duplicate(ctx context.Context, id DealID, opts ...DealsOption) (*Deal, error) {
	if err := validateID(id, "deal id"); err != nil {
		return nil, err
	}
	cfg := newDealsOptions(opts)
	path := fmt.Sprintf("/deals/%d/duplicate", id)

	var payload struct {
		Data *Deal `json:"data"`
	}
	if err := s.client.Raw.Do(ctx, http.MethodPost, path, cfg.query, nil, &payload, cfg.requestOptions...); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, fmt.Errorf("missing duplicated deal data in response")
	}
	return payload.Data, nil
}
