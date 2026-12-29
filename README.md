# BestChange API v2 for Go

Go 1.26+ client for [BestChange API v2](https://bestchange.app/?lang=ru).
Uses the standard library only. Get a key from the [partner program](https://www.bestchange.ru/partner/).

## Run the live example from this checkout

In Bash, enter the key at the hidden prompt. Skip the first line if the variable is already exported.

```bash
read -rsp 'BestChange API key: ' BESTCHANGE_API_KEY && echo
BESTCHANGE_API_KEY="$BESTCHANGE_API_KEY" go run ./examples/rates
unset BESTCHANGE_API_KEY
```

The [example](examples/rates/main.go) calls all eight resources and shows USDT TRC20 → BTC offers with reviews and fees.
It prints counts and up to three offers. Results vary over time.
The key is part of the API URL. Avoid logging request URLs in custom transports.
The client rejects redirects and omits response bodies and URLs from errors.

## Install after release

```bash
go get github.com/bulatok/bestchange-api/v2@v2.0.0
```

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    bcapi "github.com/bulatok/bestchange-api/v2"
)

func main() {
    client, err := bcapi.NewClient(os.Getenv("BESTCHANGE_API_KEY"), nil)
    if err != nil {
        log.Fatal(err)
    }
    pair := bcapi.Pair{From: 10, To: 93}
    rates, err := client.Rates(context.Background(), pair)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(pair, len(rates[pair.String()]), "offers")
}
```

## API coverage

All methods accept a context as the first argument. For localized catalogs pass
a code returned by `Langs`, or an empty string for the server default.

| Call | Result |
| --- | --- |
| `client.Langs(ctx)` | Supported language codes |
| `client.Groups(ctx, "en")` | Currency categories, including ID 0 |
| `client.Countries(ctx, "en")` | Countries with codes and ranks |
| `client.Cities(ctx, "en")` | Cities with country IDs, codes and ranks |
| `client.Currencies(ctx, "en")` | Payment methods, group, amounts, position, rank and keywords |
| `client.Changers(ctx, "en")` | Exchange services, links, reviews, rating, reserve, country and status flags |
| `client.Presences(ctx, pair)` | Direction, best rate and number of offers, optionally filtered by city |
| `client.Rates(ctx, pairs...)` | Offers for one or more directions with optional city IDs |

For discovery set one currency ID to zero. Both currency IDs are required for rates.
City IDs come from Cities. The following calls use the client from the example above.

```go
ctx := context.Background()
directions, err := client.Presences(ctx, bcapi.Pair{From: 10})
if err != nil {
    log.Fatal(err)
}
fmt.Println(len(directions), "outgoing directions")

cash := bcapi.Pair{From: 305, To: 89, CityID: 1}
batch, err := client.Rates(ctx, pair, cash)
if err != nil {
    log.Fatal(err)
}
for _, offer := range batch[cash.String()] {
    fees, err := offer.Fees()
    if err != nil {
        log.Fatal(err)
    }
    if fees.ToFee != nil {
        fmt.Println(fees.ToFee.Type, fees.ToFee.Value)
    }
}
```

`Rate.Extra` preserves the raw JSON. `Rate.Fees()` reads `fromfee` and `tofee`.
An absent fee has a nil pointer. An empty array, null or missing extra means
no reported fees. Check the fee type before applying the value.
`Changer.Reserve` is the total USD reserve across currencies.
`Rate.Reserve` is the reserve for a particular offer in destination units.

## Migrating from v0.2.5

- Change the import path to include /v2. Replace NewBestchange with NewClient(key, httpClient). Construction performs no I/O. A nil client selects a 15-second timeout.
- Replace Coins and Markets with Currencies(ctx, "ru") and Changers(ctx, "ru"). Resolve numeric IDs from these catalogs. Match Rate.Changer to Changer.ID.
- Replace GetRatesFromTo and UpdateRates with Rates(ctx, pairs...). Each call fetches fresh data for 1–500 directions. Set Pair.CityID for a city filter. Results use keys such as 10-93 or 10-93-1. The client preserves API ordering.
- ZIP parsing, local snapshots, sorting and link helpers are removed. Changer.URLs and Changer.Pages contain localized links.
- Rate.Rate is the source amount per destination unit before additional fees. InMin and InMax are source amounts. Reserve is in destination units. RankRate uses a $300 reference amount. Inspect Extra for additional charges. Decimal fields use json.Number.
- Use errors.As with *bcapi.HTTPError to inspect HTTP status codes. See the [OpenAPI specification](https://bestchange.app/ru/openapi.yaml) for rate limits and response fields.

Run offline tests with `go test ./...`. No key is required.
