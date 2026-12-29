package bcapi

import (
	"context"
	"encoding/json"
	"testing"
)

func TestDirectories(t *testing.T) {
	ctx := context.Background()
	langs, err := mock(t, "langs", 200, `{"langs":["en","ru"]}`).Langs(ctx)
	if err != nil || len(langs) != 2 || langs[1] != "ru" {
		t.Fatal(langs, err)
	}
	groups, err := mock(t, "groups", 200, `{"groups":[{"id":0,"name":"Crypto"}]}`).Groups(ctx, "")
	if err != nil || len(groups) != 1 || groups[0] != (Group{0, "Crypto"}) {
		t.Fatal(groups, err)
	}
	countries, err := mock(t, "countries/en", 200, `{"countries":[{"id":1,"name":"Australia","code":"AU","rank":8}]}`).Countries(ctx, "en")
	if err != nil || len(countries) != 1 || countries[0] != (Country{1, "Australia", "AU", 8}) {
		t.Fatal(countries, err)
	}
	cities, err := mock(t, "cities/en", 200, `{"cities":[{"id":260,"name":"Adelaide","code":"ADLD","country":1,"rank":433}]}`).Cities(ctx, "en")
	if err != nil || len(cities) != 1 || cities[0] != (City{260, "Adelaide", "ADLD", 1, 433}) {
		t.Fatal(cities, err)
	}
}

func TestCatalogDetails(t *testing.T) {
	ctx := context.Background()
	currencies, err := mock(t, "currencies/en", 200, `{"currencies":[{"ps":74,"group":3,"defamt":0.00001,"bigamt":"10000","pos":20,"rank":1,"keywords":"tether"}]}`).Currencies(ctx, "en")
	if err != nil || len(currencies) != 1 {
		t.Fatal(err)
	}
	c := currencies[0]
	if c.PS != 74 || c.Group != 3 || c.DefaultAmount != "0.00001" || c.BigAmount != "10000" || c.Position != 20 || c.Rank != 1 || c.Keywords != "tether" {
		t.Fatal(c)
	}
	exchangers, err := mock(t, "changers/ru", 200, `{"changers":[{"langs":["ru"],"reserve":12345,"age":87,"listed":65,"reviews":{"claim":1,"closed":2,"neutral":3,"positive":4},"verify":true,"company":true,"rating":5,"country":112}]}`).Changers(ctx, "ru")
	if err != nil || len(exchangers) != 1 {
		t.Fatal(err)
	}
	x := exchangers[0]
	if len(x.Langs) != 1 || x.Langs[0] != "ru" || x.Reserve != "12345" || x.Age != 87 || x.Listed != 65 || x.Reviews != (Reviews{1, 2, 3, 4}) || !x.Verify || !x.Company || x.Rating != 5 || x.Country != 112 {
		t.Fatal(x)
	}
}

func TestPresences(t *testing.T) {
	ctx := context.Background()
	for path, p := range map[string]Pair{"10-0": {From: 10}, "0-93": {To: 93}, "10-93": {From: 10, To: 93}, "10-0-1": {From: 10, CityID: 1}} {
		got, err := mock(t, "presences/"+path, 200, `{"presences":[{"pair":"10-93","best":"123.45","count":20}]}`).Presences(ctx, p)
		if err != nil || len(got) != 1 || got[0] != (Presence{"10-93", "123.45", 20}) {
			t.Fatal(got, err)
		}
	}
	if _, err := mock(t, "", 200, "").Presences(ctx, Pair{}); err == nil {
		t.Fatal("empty pair accepted")
	}
}

func TestFees(t *testing.T) {
	for _, s := range []string{"", "[]", "[ ]", "null", "{}"} {
		fees, err := (Rate{Extra: json.RawMessage(s)}).Fees()
		if err != nil || fees != (Fees{}) {
			t.Fatal(s, fees, err)
		}
	}
	r := Rate{Extra: json.RawMessage(`{"fromfee":{"type":"absolute","value":"1.50"},"tofee":{"type":"absolute","value":0.03},"other":42}`)}
	fees, err := r.Fees()
	if err != nil || fees.FromFee == nil || *fees.FromFee != (Fee{"1.50", "absolute"}) || fees.ToFee == nil || *fees.ToFee != (Fee{"0.03", "absolute"}) {
		t.Fatal(fees, err)
	}
	if _, err := (Rate{Extra: json.RawMessage("[1]")}).Fees(); err != ErrResponse {
		t.Fatal(err)
	}
}

func TestCityRates(t *testing.T) {
	rates, err := mock(t, "rates/10-93-1", 200, `{"rates":{"10-93-1":[]}}`).Rates(context.Background(), Pair{10, 93, 1})
	if err != nil || rates["10-93-1"] == nil {
		t.Fatal(rates, err)
	}
}
