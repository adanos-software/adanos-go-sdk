# Changelog

## Unreleased

### Deprecated

- `Days`. Use `From` and `To` instead. `Days` works until API 2.0.0. Go tools now report its use.

## 1.2.1 - 2026-12-30

### Changed

- Update `APIVersion`, the bundled OpenAPI document and generated model comments to API 1.60.1. All 55 operations keep their existing Go signatures.
- Document X listing aliases alongside News and Polymarket. A comparison of `GOOG` and `GOOGL` can return one row with `Ticker` set to `GOOGL`. Match results by `Ticker`.
- Clarify how to read an unavailable `BuzzScore` (`nil`) and a measured zero. Temporary lookup failures surface as `*adanos.APIError` with status 503.

## 1.2.0 - 2026-12-22

- Regenerate models from API 1.58.2, including the News and Polymarket stock detail `Type` field.
- Cover country-qualified listings and canonical ticker responses on API 1.58.2.

## 1.1.0 - 2026-12-06

- Add daily subreddit history for Reddit Stocks and Reddit Crypto. Cover all 55 operations in API 1.57.0.
- Expose X `UniqueAuthors` and Reddit Crypto `ActiveSymbols`. The deprecated Crypto `ActiveTickers` alias stays available.
- Check newly nullable fields for `nil` before dereferencing them. For example, `TrendingStock.SentimentScore` and `NewsTopMention.SentimentLabel` now use pointers.

## 1.0.1 - 2026-11-16

- Refresh the frozen OpenAPI contract and generated model documentation for API 1.55.0.
- Document Polymarket Instrument Graph keys, ticker migration, and lookup errors.
- Verify Graph-key spelling, nullable metrics, and 404/422/503 errors through local HTTP tests.

## 1.0.0

Initial Go SDK release for Adanos API 1.54.0.

- Covers all 53 operations across Reddit Stocks, Reddit Crypto, X, News, Polymarket, direct sentiment analysis, and root health.
- Includes all 113 typed schemas, generated from a frozen OpenAPI contract.
- Preserves nullable scores, signed Crypto upvotes, News ticker suffixes, explicit query values, and legacy date windows.
- Supports context cancellation and inspectable HTTP errors. Blocks credential forwarding across origins.
- Uses the Go standard library. Requires Go 1.26 or newer.
