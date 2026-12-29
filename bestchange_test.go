package bcapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func mock(t *testing.T, path string, status int, body string) *Client {
	t.Helper()
	client, err := NewClient("test-key", &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" || r.URL.String() != "https://bestchange.app/v2/test-key/"+path {
			t.Fatal("unexpected request")
		}
		if status == 0 {
			return nil, errors.New(r.URL.String())
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{"Location": {"https://example.com"}}}, nil
	})})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestCatalog(t *testing.T) {
	ctx := context.Background()
	currencies, err := mock(t, "currencies/ru", 200, `{"currencies":[{"id":10,"code":"USDTTRC20"}]}`).Currencies(ctx, "ru")
	if err != nil || len(currencies) != 1 || currencies[0].Code != "USDTTRC20" {
		t.Fatal(currencies, err)
	}
	changers, err := mock(t, "changers/en", 200, `{"changers":[{"id":1,"name":"Example"}]}`).Changers(ctx, "en")
	if err != nil || len(changers) != 1 || changers[0].Name != "Example" {
		t.Fatal(changers, err)
	}
}

func TestBatch(t *testing.T) {
	c := mock(t, "rates/10-93+10-209-1", 200, `{"rates":{"10-93":[{"changer":1,"rate":"50000.123456789123","inmin":100,"extra":{"fromfee":{"value":"1"}}}],"10-209-1":[{"changer":2,"rate":0.7,"extra":[]}]}}`)
	rates, err := c.Rates(context.Background(), Pair{10, 93, 0}, Pair{10, 209, 1})
	if err != nil || rates["10-93"][0].Rate != "50000.123456789123" || rates["10-93"][0].InMin != "100" || rates["10-209-1"][0].Rate != "0.7" {
		t.Fatal(rates, err)
	}
}

func TestErrors(t *testing.T) {
	for _, status := range []int{0, 302, 401, 429, 500, 200} {
		_, err := mock(t, "rates/10-93", status, `{"error":"test-key"}`).Rates(context.Background(), Pair{10, 93, 0})
		if err == nil || strings.Contains(err.Error(), "test-key") {
			t.Fatal("expected sanitized error")
		}
		var e *HTTPError
		if status >= 300 && (!errors.As(err, &e) || e.StatusCode != status) {
			t.Fatal(err)
		}
		if status == 200 && !errors.Is(err, ErrResponse) {
			t.Fatal(err)
		}
	}
}

func TestValidation(t *testing.T) {
	if _, err := NewClient(" ", nil); err == nil {
		t.Fatal("accepted empty key")
	}
	c := mock(t, "", 200, "")
	for _, pairs := range [][]Pair{nil, {{-1, 93, 0}}, make([]Pair, 501)} {
		if _, err := c.Rates(context.Background(), pairs...); err == nil {
			t.Fatal("accepted invalid request")
		}
	}
}
