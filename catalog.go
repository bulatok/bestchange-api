package bcapi

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// Group is a currency category. Group ID zero is valid.
type Group struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Country is an entry in the country catalog.
type Country struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	Rank int    `json:"rank"`
}

// City identifies a location for cash exchanges.
type City struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Code    string `json:"code"`
	Country int    `json:"country"` // Country.ID
	Rank    int    `json:"rank"`
}

// Currency identifies a currency or payment method.
type Currency struct {
	PS            int         `json:"ps"`
	Group         int         `json:"group"` // Group.ID
	DefaultAmount json.Number `json:"defamt"`
	BigAmount     json.Number `json:"bigamt"`
	Position      int         `json:"pos"`
	Rank          int         `json:"rank"`
	Keywords      string      `json:"keywords"`
	ID            int         `json:"id"`
	Name          string      `json:"name"`
	Code          string      `json:"code"`
	URLName       string      `json:"urlname"`
	ViewName      string      `json:"viewname"`
	Crypto        bool        `json:"crypto"`
	Cash          bool        `json:"cash"`
}

// Reviews contains the four review counters published by BestChange.
type Reviews struct {
	Claim    int `json:"claim"`
	Closed   int `json:"closed"`
	Neutral  int `json:"neutral"`
	Positive int `json:"positive"`
}

// Changer is an exchange service. URLs and Pages are keyed by language.
type Changer struct {
	Langs   []string          `json:"langs"`
	Reserve json.Number       `json:"reserve"` // Total reserve in USD.
	Age     int               `json:"age"`
	Listed  int               `json:"listed"`
	Reviews Reviews           `json:"reviews"`
	Verify  bool              `json:"verify"`
	Company bool              `json:"company"`
	Rating  int               `json:"rating"`
	Country int               `json:"country"` // Country.ID
	ID      int               `json:"id"`
	Name    string            `json:"name"`
	Active  bool              `json:"active"`
	URLs    map[string]string `json:"urls"`
	Pages   map[string]string `json:"pages"`
}

func catalog[T any](ctx context.Context, c *Client, resource, lang string) ([]T, error) {
	path := resource
	if lang != "" {
		if len(lang) != 2 || strings.Trim(lang, "abcdefghijklmnopqrstuvwxyz") != "" {
			return nil, errors.New("bestchange: expected a two-letter language code")
		}
		path += "/" + lang
	}
	return list[T](ctx, c, resource, path)
}

func list[T any](ctx context.Context, c *Client, resource, path string) ([]T, error) {
	var result map[string]json.RawMessage
	if err := c.get(ctx, path, &result); err != nil {
		return nil, err
	}
	var items []T
	if json.Unmarshal(result[resource], &items) != nil || items == nil {
		return nil, ErrResponse
	}
	return items, nil
}

// Currencies lists payment methods and currencies for a language such as "ru".
func (c *Client) Currencies(ctx context.Context, lang string) ([]Currency, error) {
	return catalog[Currency](ctx, c, "currencies", lang)
}

// Changers lists exchange services and their localized links.
func (c *Client) Changers(ctx context.Context, lang string) ([]Changer, error) {
	return catalog[Changer](ctx, c, "changers", lang)
}

// Langs lists supported language codes.
func (c *Client) Langs(ctx context.Context) ([]string, error) {
	return list[string](ctx, c, "langs", "langs")
}

// Groups lists currency categories.
func (c *Client) Groups(ctx context.Context, lang string) ([]Group, error) {
	return catalog[Group](ctx, c, "groups", lang)
}

// Countries lists countries for cities and changers.
func (c *Client) Countries(ctx context.Context, lang string) ([]Country, error) {
	return catalog[Country](ctx, c, "countries", lang)
}

// Cities lists locations for cash exchanges.
func (c *Client) Cities(ctx context.Context, lang string) ([]City, error) {
	return catalog[City](ctx, c, "cities", lang)
}
