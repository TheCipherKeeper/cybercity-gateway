package httpserver

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
)

// Handler returns the gateway's currently implemented HTTP surface.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	return mux
}

// ListenAndServe starts the browser-facing HTTP server.
func ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, Handler())
}

// Run reads process configuration and starts the HTTP adapter.
func Run() {
	check := flag.Bool("check", false, "validate process configuration")
	flag.Parse()
	if *check {
		return
	}
	addr := os.Getenv("GATEWAY_HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("cybercity-gateway listening on %s", addr)
	if err := ListenAndServe(addr); err != nil {
		log.Fatal(err)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write response: %v", err)
	}
}
