package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

//go:embed web/*
var staticFiles embed.FS

type Config struct {
	Addr      string
	APIBase   string
	APIToken  string
	DemoMode  bool
	HTTPDelay time.Duration
}

type Quote struct {
	Symbol    string    `json:"symbol"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	Change    float64   `json:"change"`
	ChangePct float64   `json:"changePct"`
	Currency  string    `json:"currency"`
	Time      time.Time `json:"time"`
}

type Server struct {
	cfg    Config
	client *http.Client
}

func main() {
	srv := NewServer(loadConfig())
	log.Printf("AStock listening on %s", srv.cfg.Addr)
	if err := http.ListenAndServe(srv.cfg.Addr, srv.routes()); err != nil {
		log.Fatal(err)
	}
}

func loadConfig() Config {
	cfg := Config{
		Addr:      env("ADDR", ":8080"),
		APIBase:   strings.TrimRight(os.Getenv("FT_MARKET_API_BASE"), "/"),
		APIToken:  os.Getenv("FT_MARKET_API_TOKEN"),
		DemoMode:  env("DEMO_MODE", "true") != "false",
		HTTPDelay: 8 * time.Second,
	}
	return cfg
}

func env(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func NewServer(cfg Config) *Server {
	return &Server{cfg: cfg, client: &http.Client{Timeout: cfg.HTTPDelay}}
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.index)
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/quotes", s.quotes)
	mux.Handle("GET /web/", http.FileServer(http.FS(staticFiles)))
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, staticFiles, "web/index.html")
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "demo": s.cfg.DemoMode || s.cfg.APIBase == ""})
}

func (s *Server) quotes(w http.ResponseWriter, r *http.Request) {
	symbols := parseSymbols(r.URL.Query().Get("symbols"))
	if len(symbols) == 0 {
		symbols = []string{"AAPL", "MSFT", "GOOGL", "TSLA"}
	}

	quotes, err := s.fetchQuotes(r.Context(), symbols)
	if err != nil {
		log.Printf("quote provider failed, using demo data: %v", err)
		quotes = demoQuotes(symbols)
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": quotes, "count": len(quotes)})
}

func parseSymbols(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ' ' || r == ';' })
	out := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		sym := strings.ToUpper(strings.TrimSpace(part))
		if sym == "" || seen[sym] {
			continue
		}
		seen[sym] = true
		out = append(out, sym)
	}
	return out
}

func (s *Server) fetchQuotes(ctx context.Context, symbols []string) ([]Quote, error) {
	if s.cfg.APIBase == "" || s.cfg.DemoMode {
		return nil, errors.New("live provider disabled")
	}
	endpoint, err := url.Parse(s.cfg.APIBase + "/quotes")
	if err != nil {
		return nil, err
	}
	q := endpoint.Query()
	q.Set("symbols", strings.Join(symbols, ","))
	endpoint.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if s.cfg.APIToken != "" {
		req.Header.Set("Authorization", "Bearer "+s.cfg.APIToken)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("provider status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var payload struct {
		Data []Quote `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if len(payload.Data) == 0 {
		return nil, errors.New("provider returned no quotes")
	}
	return payload.Data, nil
}

func demoQuotes(symbols []string) []Quote {
	names := map[string]string{"AAPL": "Apple Inc.", "MSFT": "Microsoft", "GOOGL": "Alphabet", "TSLA": "Tesla", "NVDA": "NVIDIA", "AMZN": "Amazon"}
	out := make([]Quote, 0, len(symbols))
	now := time.Now().UTC().Truncate(time.Second)
	for i, symbol := range symbols {
		seed := float64(len(symbol)*37 + i*19)
		change := float64((i%5)-2) * 0.83
		price := 80 + seed + float64(i)*12.4
		out = append(out, Quote{Symbol: symbol, Name: fallbackName(names[symbol], symbol), Price: price, Change: change, ChangePct: change / price * 100, Currency: "USD", Time: now})
	}
	return out
}

func fallbackName(name, symbol string) string {
	if name != "" {
		return name
	}
	return symbol + " Holdings"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
