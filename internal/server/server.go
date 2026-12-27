package server

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/darinaadil/assignment2/internal/model"
	"github.com/darinaadil/assignment2/internal/store"
)

type Server struct {
	store    *store.Store[string, string]
	requests atomic.Int64
	started  time.Time
}

func New(s *store.Store[string, string]) *Server {
	return &Server{store: s, started: time.Now()}
}

// Requests returns the number of requests received so far.
func (s *Server) Requests() int64 {
	return s.requests.Load()
}

// Handler returns all routes wrapped in the request counter.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /data", s.createPair)
	mux.HandleFunc("GET /data", s.listPairs)
	mux.HandleFunc("GET /data/{key}", s.getPair)
	mux.HandleFunc("DELETE /data/{key}", s.deletePair)
	mux.HandleFunc("GET /stats", s.stats)

	// Without a method: any other method on a known path.
	mux.HandleFunc("/data", methodNotAllowed("GET, HEAD, POST"))
	mux.HandleFunc("/data/{key}", methodNotAllowed("GET, HEAD, DELETE"))
	mux.HandleFunc("/stats", methodNotAllowed("GET, HEAD"))
	// Every unknown path.
	mux.HandleFunc("/", notFound)

	return s.count(mux)
}

func (s *Server) count(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) createPair(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "cannot read body")
		return
	}

	var pair model.Pair
	if err := json.Unmarshal(body, &pair); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if pair.Key == "" || pair.Value == "" {
		writeError(w, http.StatusBadRequest, "key and value are required")
		return
	}

	s.store.Set(pair.Key, pair.Value)
	writeJSON(w, http.StatusCreated, pair)
}

func (s *Server) listPairs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Snapshot())
}

func (s *Server) getPair(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	value, ok := s.store.Get(key)
	if !ok {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: key, Value: value})
}

func (s *Server) deletePair(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	value, ok := s.store.Get(key)
	if !ok || !s.store.Delete(key) {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: key, Value: value})
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, model.Stats{
		Requests:      s.Requests(),
		Keys:          len(s.store.Snapshot()),
		UptimeSeconds: int64(time.Since(s.started).Seconds()),
	})
}

func methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not found")
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, model.ErrorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Println("write response:", err)
	}
}
