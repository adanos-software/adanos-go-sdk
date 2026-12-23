# Adanos Go SDK

Go client for the [Adanos Market Sentiment API](https://api.adanos.com/docs), generated from API **1.58.2**.
Version **1.2.0** covers all 55 operations and 117 schemas exposed by the API contract.
The SDK requires Go 1.26 or newer and uses only the Go standard library.

## Install

```sh
go get github.com/adanos-software/adanos-go-sdk@v1.2.0
```

## Get stock sentiment

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	adanos "github.com/adanos-software/adanos-go-sdk"
)

func main() {
	client, err := adanos.NewClient(adanos.Config{
		APIKey: os.Getenv("ADANOS_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stocks, err := client.Reddit().Trending(ctx, &adanos.TrendingOptions{Limit: new(3)})
	if err != nil {
		log.Fatal(err)
	}
	for _, stock := range stocks {
		fmt.Println(stock.Ticker, stock.BuzzScore, stock.SentimentScore)
	}
}
```

Get an API key from [Adanos](https://adanos.com). An empty key can call public health endpoints;
protected endpoints return the server's authentication error.

## Clients and operations

Each method accepts `context.Context` as its first argument. Object responses return a pointer;
list responses return a slice. A failed call returns a nil result and an error.

| Client | Operations |
| --- | --- |
| `client.Reddit()` | Trending, TrendingSectors, TrendingCountries, Stock, Mentions, Explain, Search, Compare, MarketSentiment, Stats, Health |
| `client.Crypto()` | Trending, Token, Mentions, Search, Compare, MarketSentiment, Stats, Health |
| `client.X()` | Trending, TrendingSectors, TrendingCountries, Stock, Mentions, Explain, Search, Compare, MarketSentiment, Stats, Health |
| `client.News()` | Trending, TrendingSectors, TrendingCountries, Stock, Mentions, Explain, Search, Compare, MarketSentiment, Stats, Health |
| `client.Polymarket()` | Trending, TrendingSectors, TrendingCountries, Stock, Mentions, Search, Compare, MarketSentiment, Stats, Health |
| `client.Sentiment()` | Analyze |
| `client.Health(ctx)` | Root health report |

`client.RedditCrypto()` is an alias for `client.Crypto()`.
The [package documentation](https://pkg.go.dev/github.com/adanos-software/adanos-go-sdk) lists all method signatures and response fields.

## Select a date window and filters

```go
news, err := client.News().Stock(ctx, "NU.V", &adanos.PeriodOptions{
	From: new("2026-10-01"),
	To:   new("2026-10-13"),
})

mentions, err := client.Crypto().Mentions(ctx, "BTC", &adanos.RedditMentionsOptions{
	Days:             new(7),
	Offset:           new(0),
	IncludeInherited: new(false),
})

trending, err := client.News().Trending(ctx, &adanos.NewsTrendingOptions{
	Source: new("Reuters"),
	Limit:  new(10),
})

comparison, err := client.X().Compare(ctx, []string{"AAPL", "MSFT"}, nil)
```

Nil options and nil fields omit query parameters. Pointers preserve explicit zero, false,
and empty strings. The server applies defaults and validates date windows and limits.
`Days` is the legacy parameter retained for compatibility with the other Adanos SDKs.
`Source` applies only to News trending endpoints. `IncludeInherited` applies only to
Reddit Stocks and Reddit Crypto mentions.

The SDK sends ticker and symbol spelling unchanged. News and Polymarket use Instrument Graph
keys: one company key for its stocks, ADRs and share classes, and separate keys for ETFs.
Documented venue suffixes such as `SAP.DE` remain valid. Use `BRK`, not `BRK.A` or `BRK-B`.
Polymarket keys changed from `BK` to `BNY` and `DAX` to `EWG`; use `Search` to find the current key.
Detail and mentions return `404` for keys absent from the Graph, `422` for invalid spelling
(including cashtags and share classes), and `503` when the Graph is unavailable.
Compare sends the supplied keys without alias rewriting; unknown keys keep a zero-activity row
without a company name. Comparison lists are sent as one comma-separated query value.
Unavailable `buzz_score` and raw `strike_price` values remain nil, distinct from zero.

## Analyze text

```go
analysis, err := client.Sentiment().Analyze(ctx,
	"Goldman Sachs cuts Apple price target",
	&adanos.SentimentAnalyzeOptions{Target: new("Apple")},
)
```

Pass nil options to omit the target. `Target: new("")` sends an explicit empty target.
Nullable component scores use pointers, so an unavailable model score differs from a score of zero.

## Inspect errors

```go
var apiErr *adanos.APIError
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.StatusCode, apiErr.Detail)
	fmt.Println(apiErr.Headers.Get("Retry-After"))
	fmt.Println(apiErr.Headers.Get("X-Request-ID"))
}
if errors.Is(err, context.DeadlineExceeded) {
	fmt.Println("request deadline exceeded")
}
```

`APIError` retains the original response bytes in `Payload` and copies the response headers.
It also unwraps a response-body read error when one occurs. Invalid successful JSON, transport
failures, and context cancellation remain ordinary wrapped errors. A non-successful root health
response returns `APIError`; its health payload remains available in `Payload`.
The SDK does not retry requests automatically.

## Configure HTTP

```go
client, err := adanos.NewClient(adanos.Config{
	APIKey:     os.Getenv("ADANOS_API_KEY"),
	BaseURL:    "https://api.adanos.org",
	Timeout:    10 * time.Second,
	HTTPClient: &http.Client{Transport: http.DefaultTransport},
})
```

The default base URL is `https://api.adanos.com`. Explicit `.org` URLs and custom mount paths
remain effective. URLs must use HTTP or HTTPS and must not contain credentials, a query, or a fragment.
The default operation timeout is 30 seconds. A caller's context or injected HTTP client's shorter
timeout takes precedence. The injected client is copied and remains unchanged.
Cross-origin redirects are blocked before sending credentials, including when an injected redirect
callback changes the destination. Same-origin redirects retain the supplied callback.

Reuse the client concurrently. Custom transports and callbacks must support concurrent use;
do not change options or their pointed-to values while a call uses them.

## Response representation

Integers are signed `int64`. Optional and nullable scalars use pointers.
Missing and JSON null share nil. Nil slices represent missing or null arrays;
JSON `[]` produces a nonnil empty slice. Dates and timestamps remain strings with their original precision.
Enums remain strings and accept future values.

The three mixed error unions use `json.RawMessage`. Dynamic values inside root health services
also use `json.RawMessage`, which preserves large integers. Successful responses accept unknown fields
for forward compatibility. The decoder checks JSON syntax and declared scalar types, without validating
every required field or business constraint.

## Reddit subreddit history

Each result represents one asset in one subreddit on one UTC day. Pass up to 25 comma-separated subreddit names. Use `limit` and `offset` to page through rows ordered by date, subreddit and asset. History before the first available UTC day returns HTTP 422.

```go
stocks, err := client.Reddit().TrendingSubredditTickers(ctx, &adanos.SubredditTrendingOptions{
    From: new("2026-12-05"), To: new("2026-12-05"), Subreddits: new("wallstreetbets"), Limit: new(10),
})
// Use client.Crypto().TrendingSubredditTokens with the same option type for crypto.
```

## API 1.58.2 compatibility

News and Polymarket accept country-qualified listing symbols such as `SAP.DE` on detail, compare, and search. Use the canonical key in the response's `ticker` field for follow-up requests. Stock detail also returns `type` (`stock` or `etf`). Find replacement keys for retired suffixes with search. See the [country suffix list](https://adanos.com/ticker-database/country-suffixes/).

## API 1.57.0 behavior

API 1.57.0 reports Buzz independently of sentiment. Compare Buzz within the same API version. Stored daily values can still use the earlier formula. Trending without qualifying rows returns an empty list. A null sentiment score or share means the API has no rating for that result. News can also return null scores and labels for individual mentions. Health counters can be null. X exposes `unique_authors` on trending, detail and compare. On Reddit Crypto `/market-sentiment`, read `active_symbols` for the number of active symbols. The deprecated `active_tickers` alias stays in the response with the same value.

Search accepts 1 to 100 characters and matches single characters against exact symbols only. The maximum pagination offset is 2,147,483,647. Raw mentions return HTTP 404 for unsupported Reddit or X assets. For temporary lookup failures, handle HTTP 503. News and Polymarket Compare return a zero-activity row for an invalid entry and accept cashtags.

## Develop and regenerate

```sh
go generate ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
git diff --exit-code -- models.gen.go
```

The generator reads the frozen `api/openapi.json` and verifies its hash against `api/source.json`.
It sorts schemas and fields and fails on unsupported shapes or naming collisions.
The snapshot replaces the concrete key example at `/components/securitySchemes/ApiKeyAuth/description`
with `ADANOS_API_KEY`. The metadata records the original `source_sha256`, the stored `sha256`,
and that transformation. All paths and response schemas remain identical to the source contract.
The Go search models keep pointer fields for `type` and `exchange` so clients can still decode older API responses.
Tests send every operation to an isolated HTTP server and audit every generated model property.
Set `ADANOS_TEST_ARTIFACT_DIR` to retain per-test JSON receipts. Without it, receipts go to
`adanos-go-sdk-tests` under the operating system's temporary directory.
CI runs Go 1.26 and 1.27, including race detection, model regeneration, and release-tag checks.

## License

[MIT](LICENSE).
