package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Request struct {
	ID        int       `json:"id"`
	Room      string    `json:"room"`
	Message   string    `json:"message"`
	Category  string    `json:"category"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"createdAt"`
}

var (
	requests []Request
	nextID   = 1
	mu       sync.Mutex
)

// Categorize picks a category from keywords.
func Categorize(msg string) string {
	m := strings.ToLower(msg)
	switch {
	case containsAny(m, "towel", "clean", "sheet", "pillow", "blanket"):
		return "housekeeping"
	case containsAny(m, "broken", "leak", "hot water", "heating", "tv", "wifi", "light"):
		return "maintenance"
	case containsAny(m, "checkout", "check-out", "check in", "checkin", "key", "invoice"):
		return "front desk"
	default:
		return "other"
	}
}

func containsAny(s string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

func cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			return
		}
		next(w, r)
	}
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	out := make([]Request, len(requests))
	// newest first
	for i, req := range requests {
		out[len(requests)-1-i] = req
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func createHandler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Room    string `json:"room"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	in.Room = strings.TrimSpace(in.Room)
	in.Message = strings.TrimSpace(in.Message)
	if in.Room == "" || in.Message == "" {
		http.Error(w, "room and message are required", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()
	req := Request{
		ID:        nextID,
		Room:      in.Room,
		Message:   in.Message,
		Category:  Categorize(in.Message),
		CreatedAt: time.Now(),
	}
	nextID++
	requests = append(requests, req)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(req)
}

func doneHandler(w http.ResponseWriter, r *http.Request) {
	// path: /requests/{id}/done
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[2] != "done" {
		http.NotFound(w, r)
		return
	}
	id, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for i := range requests {
		if requests[i].ID == id {
			requests[i].Done = true
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(requests[i])
			return
		}
	}
	http.NotFound(w, r)
}

func requestsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		listHandler(w, r)
	case http.MethodPost:
		createHandler(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/requests", cors(requestsHandler))
	http.HandleFunc("/requests/", cors(doneHandler))
	println("API running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
