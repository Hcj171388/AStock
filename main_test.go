package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseSymbolsDeduplicatesAndNormalizes(t *testing.T) {
	got := parseSymbols(" aapl, MSFT; aapl  nvda ")
	want := []string{"AAPL", "MSFT", "NVDA"}
	if len(got) != len(want) {
		t.Fatalf("parseSymbols length = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("parseSymbols[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestQuotesEndpointUsesDemoFallback(t *testing.T) {
	srv := NewServer(Config{DemoMode: true})
	req := httptest.NewRequest(http.MethodGet, "/api/quotes?symbols=aapl,msft", nil)
	rec := httptest.NewRecorder()

	srv.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var payload struct {
		Data  []Quote `json:"data"`
		Count int     `json:"count"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Count != 2 || len(payload.Data) != 2 {
		t.Fatalf("payload count = %d len = %d, want 2", payload.Count, len(payload.Data))
	}
	if payload.Data[0].Symbol != "AAPL" || payload.Data[1].Symbol != "MSFT" {
		t.Fatalf("unexpected symbols: %+v", payload.Data)
	}
}
