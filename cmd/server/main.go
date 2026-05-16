package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

func main() {
	key := os.Getenv("MIXPAY_SERVICE_KEY")
	if key == "" {
		key = "dev-exchange-bybit-key"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { out(w, map[string]string{"service": "mixpay-exchange-bybit"}) })
	mux.HandleFunc("/v1/transfers", func(w http.ResponseWriter, r *http.Request) {
		out(w, map[string]string{"status": "submitted", "externalRef": "BYB-" + strings.ToUpper(uuid.New().String()[:8]), "provider": "bybit"})
	})
	log.Fatal((&http.Server{Addr: ":8080", Handler: gate(key, mux), ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}
func gate(k string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || r.Header.Get("X-MixPay-Service-Key") == k {
			h.ServeHTTP(w, r)
		} else {
			http.Error(w, "unauthorized", 401)
		}
	})
}
func out(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(v)
}
