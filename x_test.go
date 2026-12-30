package adanos_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	adanos "github.com/adanos-software/adanos-go-sdk"
)

func TestXCompareListingAliases(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/x/stocks/v1/compare" || r.URL.Query().Get("tickers") != "GOOG,GOOGL,MS$F" {
			t.Errorf("unexpected request %s", r.URL)
		}
		io.WriteString(w, `{"period_days":1,"stocks":[{"ticker":"GOOGL","buzz_score":null},{"ticker":"MS$F","buzz_score":0}]}`)
	}))
	defer srv.Close()
	keys := []string{"GOOG", "GOOGL", "MS$F"}
	result, err := newTestClient(t, adanos.Config{BaseURL: srv.URL}).X().Compare(t.Context(), keys, nil)
	if err != nil || len(result.Stocks) != 2 {
		t.Fatalf("compare result %v error %v", result, err)
	}
	first, second := result.Stocks[0], result.Stocks[1]
	if first.Ticker != "GOOGL" || first.BuzzScore != nil || second.Ticker != "MS$F" || second.BuzzScore == nil || *second.BuzzScore != 0 {
		t.Fatalf("unexpected rows %+v", result.Stocks)
	}
	receipt(t, keys, result)
}

func TestXLookupFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/x/stocks/v1/search" || r.URL.Query().Get("q") != "$GOOG" {
			t.Errorf("unexpected request %s", r.URL)
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		io.WriteString(w, `{"detail":"X identity lookup unavailable"}`)
	}))
	defer srv.Close()
	result, err := newTestClient(t, adanos.Config{BaseURL: srv.URL}).X().Search(t.Context(), "$GOOG", nil)
	var apiErr *adanos.APIError
	if result != nil || !errors.As(err, &apiErr) || apiErr.StatusCode != 503 || apiErr.Detail != "X identity lookup unavailable" {
		t.Fatalf("search result %v error %v", result, err)
	}
	receipt(t, "$GOOG", apiErr.Detail)
}
