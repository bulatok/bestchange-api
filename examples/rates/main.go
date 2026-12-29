package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/bulatok/bestchange-api/v2"
)

func main() {
	client, err := bcapi.NewClient(os.Getenv("BESTCHANGE_API_KEY"), nil)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	langs := must(client.Langs(ctx))
	groups := must(client.Groups(ctx, "ru"))
	countries := must(client.Countries(ctx, "ru"))
	cities := must(client.Cities(ctx, "ru"))
	directions := must(client.Presences(ctx, bcapi.Pair{From: 10}))
	fmt.Printf("Languages %v, %d groups, %d countries, %d cities, %d directions from currency 10\n", langs, len(groups), len(countries), len(cities), len(directions))
	currencies := must(client.Currencies(ctx, "ru"))
	changers := must(client.Changers(ctx, "ru"))
	byID := map[int]bcapi.Changer{}
	for _, c := range changers {
		byID[c.ID] = c
	}
	codes := map[int]string{}
	for _, c := range currencies {
		codes[c.ID] = c.Code
	}
	pair := bcapi.Pair{From: 10, To: 93}
	rates := must(client.Rates(ctx, pair))
	offers, ok := rates[pair.String()]
	if !ok || codes[pair.From] == "" || codes[pair.To] == "" {
		log.Fatal("missing example direction")
	}
	fmt.Printf("%d currencies, %d changers, %s -> %s: %d offers\n", len(currencies), len(changers), codes[pair.From], codes[pair.To], len(offers))
	for i, r := range offers {
		if i == 3 {
			break
		}
		changer := byID[r.Changer]
		fees := must(r.Fees())
		fmt.Printf("%s (%d positive reviews): %s %s per %s, input %s–%s\n", changer.Name, changer.Reviews.Positive, r.Rate, codes[pair.From], codes[pair.To], r.InMin, r.InMax)
		if fees.FromFee != nil {
			fmt.Printf("  Input fee: %s (%s)\n", fees.FromFee.Value, fees.FromFee.Type)
		}
		if fees.ToFee != nil {
			fmt.Printf("  Output fee: %s (%s)\n", fees.ToFee.Value, fees.ToFee.Type)
		}
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}
