package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type server struct {
	queue *Queue
}

type matchResponse struct {
	TeamA     []Player `json:"teamA"`
	TeamB     []Player `json:"teamB"`
	EloDiff   int      `json:"eloDiff"`
	Size      int      `json:"size"`
	Remaining int      `json:"remaining"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	api := &server{queue: NewQueue()}
	mux := http.NewServeMux()
	mux.HandleFunc("/queue", api.handleQueue)
	mux.HandleFunc("/match", api.handleMatch)
	mux.HandleFunc("/health", api.handleHealth)

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           requestLogger(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("matchmaking service listening on :%s", port)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func (s *server) handleQueue(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.joinQueue(w, r)
	case http.MethodGet:
		players := s.queue.Snapshot()
		writeJSON(w, http.StatusOK, map[string]any{
			"size":    len(players),
			"players": players,
		})
	case http.MethodDelete:
		name := strings.TrimSpace(r.URL.Query().Get("player"))
		if name == "" {
			writeError(w, http.StatusBadRequest, "query parameter 'player' is required")
			return
		}
		if !s.queue.Leave(name) {
			writeError(w, http.StatusNotFound, "player is not in the queue")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"removed":   name,
			"remaining": s.queue.Len(),
		})
	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *server) joinQueue(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var player Player
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&player); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}

	player.Player = strings.TrimSpace(player.Player)
	if player.Player == "" {
		writeError(w, http.StatusBadRequest, "'player' must not be empty")
		return
	}
	if player.Elo < 0 || player.Elo > 10000 {
		writeError(w, http.StatusBadRequest, "'elo' must be between 0 and 10000")
		return
	}

	size, added := s.queue.Join(player)
	if !added {
		writeError(w, http.StatusConflict, "player is already queued")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"queued": size,
		"player": player,
	})
}

func (s *server) handleMatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	size := 10
	if raw := r.URL.Query().Get("size"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 2 || parsed > 100 {
			writeError(w, http.StatusBadRequest, "'size' must be an integer between 2 and 100")
			return
		}
		size = parsed
	}

	players := s.queue.Match(size)
	if len(players) < 2 {
		writeError(w, http.StatusConflict, "need at least 2 queued players to form a match")
		return
	}

	teamA, teamB, diff := Balance(players)
	writeJSON(w, http.StatusOK, matchResponse{
		TeamA:     teamA,
		TeamB:     teamB,
		EloDiff:   diff,
		Size:      len(players),
		Remaining: s.queue.Len(),
	})
}

func (s *server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"queued": s.queue.Len(),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.RequestURI(), time.Since(start).Round(time.Microsecond))
	})
}
