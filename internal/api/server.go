package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/LYH2263/go-slotbroker"
)

type Server struct {
	Broker *slotbroker.Broker
	WebDir string
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	web := s.WebDir
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(web))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, web+"/index.html")
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.Broker.Health())
	})
	mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.Broker.Stats())
	})
	mux.HandleFunc("/api/pools", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, s.Broker.ListPools())
		case http.MethodPost:
			var req struct {
				Name     string                `json:"name"`
				Capacity int                   `json:"capacity"`
				Policy   slotbroker.PoolPolicy `json:"policy"`
			}
			b, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(b, &req); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if req.Policy.DefaultTTL == 0 {
				req.Policy = slotbroker.DefaultPoolPolicy()
			}
			if err := s.Broker.RegisterPool(req.Name, req.Capacity, req.Policy); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			writeJSON(w, map[string]any{"ok": true})
		default:
			http.Error(w, "method", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/acquire", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Pool     string `json:"pool"`
			Holder   string `json:"holder"`
			Priority int    `json:"priority"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		res, err := s.Broker.Acquire(r.Context(), req.Pool, req.Holder, req.Priority)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, res)
	})
	mux.HandleFunc("/api/renew", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			LeaseID string `json:"lease_id"`
			Holder  string `json:"holder"`
			TTLSec  int    `json:"ttl_sec"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		ttl := time.Duration(req.TTLSec) * time.Second
		lease, err := s.Broker.Renew(r.Context(), req.LeaseID, req.Holder, ttl)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, lease)
	})
	mux.HandleFunc("/api/release", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			LeaseID string `json:"lease_id"`
			Holder  string `json:"holder"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if err := s.Broker.Release(r.Context(), req.LeaseID, req.Holder); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/leases", func(w http.ResponseWriter, r *http.Request) {
		pool := r.URL.Query().Get("pool")
		writeJSON(w, s.Broker.ListLeases(pool))
	})
	mux.HandleFunc("/api/wait", func(w http.ResponseWriter, r *http.Request) {
		pool := r.URL.Query().Get("pool")
		rows, err := s.Broker.WaitQueue(pool)
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		writeJSON(w, rows)
	})
	mux.HandleFunc("/api/slots", func(w http.ResponseWriter, r *http.Request) {
		pool := r.URL.Query().Get("pool")
		rows, err := s.Broker.ListSlots(pool)
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		writeJSON(w, rows)
	})
	mux.HandleFunc("/api/sweep", func(w http.ResponseWriter, r *http.Request) {
		n, err := s.Broker.SweepExpired(r.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]any{"reclaimed": n})
	})
	mux.HandleFunc("/api/drain", func(w http.ResponseWriter, r *http.Request) {
		pool := r.URL.Query().Get("pool")
		n := s.Broker.DrainQueue(pool)
		writeJSON(w, map[string]any{"allocated": n})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

var _ = strconv.Itoa
