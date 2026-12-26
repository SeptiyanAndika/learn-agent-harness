package api

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"risk-monitor/internal/alerts"
)

// Routes serves the alerts as JSON and the built React app from web/dist.
func Routes(a alerts.App) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/alerts", func(w http.ResponseWriter, r *http.Request) {
		alerts, err := a.Alerts(r.Context())
		if err != nil {
			log.Print(err)
			http.Error(w, "could not load alerts", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, alerts)
	})
	mux.Handle("GET /", http.FileServer(http.Dir("web/dist")))
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func Serve(h http.Handler) error {
	if _, err := os.Stat("web/dist/index.html"); err != nil {
		log.Print("no web page yet: run npm install and npm run build in the web folder")
	}
	log.Print("open http://localhost:8080")
	srv := &http.Server{Addr: "127.0.0.1:8080", Handler: h, ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}
