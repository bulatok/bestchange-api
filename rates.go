package bcapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Pair identifies a direction. Leave CityID zero to omit the city filter.
type Pair struct{ From, To, CityID int }

func (p Pair) String() string {
	if p.CityID != 0 {
		return fmt.Sprintf("%d-%d-%d", p.From, p.To, p.CityID)
	}
	return fmt.Sprintf("%d-%d", p.From, p.To)
}

// Rate preserves decimal precision and any provider-specific fee data.
type Rate struct {
	Changer  int             `json:"changer"`
	Rate     json.Number     `json:"rate"`     // Source units per destination unit.
	RankRate json.Number     `json:"rankrate"` // Includes fees for a reference amount.
	Reserve  json.Number     `json:"reserve"`  // Destination units.
	InMin    json.Number     `json:"inmin"`    // Source units.
	InMax    json.Number     `json:"inmax"`
	Marks    []string        `json:"marks"`
	Extra    json.RawMessage `json:"extra,omitempty"`
}

// Rates fetches up to 500 directions in one request. Lookup by Pair.String().
func (c *Client) Rates(ctx context.Context, pairs ...Pair) (map[string][]Rate, error) {
	if len(pairs) == 0 || len(pairs) > 500 {
		return nil, errors.New("bestchange: expected 1 to 500 pairs")
	}
	keys := make([]string, len(pairs))
	for i, p := range pairs {
		if p.From <= 0 || p.To <= 0 || p.CityID < 0 {
			return nil, errors.New("bestchange: invalid pair")
		}
		keys[i] = p.String()
	}
	var result struct {
		Rates map[string][]Rate `json:"rates"`
	}
	if err := c.get(ctx, "rates/"+strings.Join(keys, "+"), &result); err != nil {
		return nil, err
	}
	if result.Rates == nil {
		return nil, ErrResponse
	}
	for _, offers := range result.Rates {
		for _, r := range offers {
			price, err := r.Rate.Float64()
			if err != nil || price <= 0 || r.Changer <= 0 {
				return nil, ErrResponse
			}
		}
	}
	return result.Rates, nil
}

// Presence summarizes offers for one direction.
type Presence struct {
	Pair  string      `json:"pair"`
	Best  json.Number `json:"best"`
	Count int         `json:"count"`
}

// Presences discovers directions. Set From or To to zero for a wildcard.
// CityID optionally restricts the search to one city.
func (c *Client) Presences(ctx context.Context, p Pair) ([]Presence, error) {
	if p.From < 0 || p.To < 0 || p.CityID < 0 || (p.From == 0 && p.To == 0) {
		return nil, errors.New("bestchange: expected at least one currency ID and no negative IDs")
	}
	return list[Presence](ctx, c, "presences", "presences/"+p.String())
}

// Fee preserves the provider's fee type and decimal value.
type Fee struct {
	Value json.Number `json:"value"`
	Type  string      `json:"type"`
}

// Fees distinguishes missing input and output fees from explicit zeroes.
type Fees struct {
	FromFee *Fee `json:"fromfee,omitempty"`
	ToFee   *Fee `json:"tofee,omitempty"`
}

// Fees decodes known fees without discarding other fields in Rate.Extra.
// BestChange also sends an empty array when there are no fees.
func (r Rate) Fees() (Fees, error) {
	var fees Fees
	data := bytes.TrimSpace(r.Extra)
	if len(data) == 0 {
		return fees, nil
	}
	if data[0] == '[' {
		var items []json.RawMessage
		if json.Unmarshal(data, &items) != nil || len(items) != 0 {
			return Fees{}, ErrResponse
		}
		return fees, nil
	}
	if err := json.Unmarshal(data, &fees); err != nil {
		return Fees{}, ErrResponse
	}
	return fees, nil
}
