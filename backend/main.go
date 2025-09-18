// backend/main.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"github.com/rs/xid"
)

var (
	rdb       *redis.Client
	ctx       = context.Background()
	upgrader  = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	clientsMu sync.Mutex
	clients   = make(map[*websocket.Conn]bool)
)

type Alarm struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	TimeMs  int64  `json:"timeMs"` // unix ms
	Enabled bool   `json:"enabled"`
}

type WSMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

func main() {
	// Redis client (adjust options if needed)
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0, // use default DB
	})

	// Simple HTTP routes
	http.HandleFunc("/ws", wsHandler)
	http.HandleFunc("/api/alarms", alarmsHandler)
	http.HandleFunc("/api/alarm/", alarmSingleHandler) // /api/alarm/{id}
	http.HandleFunc("/api/stopwatch", stopwatchHandler)

	// Start alarm checker
	go alarmChecker()

	fmt.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Websocket endpoint: sends time ticks and alarm notifications
func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("ws upgrade:", err)
		return
	}
	clientsMu.Lock()
	clients[conn] = true
	clientsMu.Unlock()

	// Send initial time immediately
	sendJSON(conn, WSMessage{Type: "time", Data: time.Now().Format(time.RFC3339)})

	// read pump to keep connection alive (ignoring incoming messages)
	go func() {
		defer func() {
			clientsMu.Lock()
			delete(clients, conn)
			clientsMu.Unlock()
			conn.Close()
		}()
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	}()
}

// Broadcast helper
func broadcast(msg WSMessage) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	for c := range clients {
		if err := sendJSON(c, msg); err != nil {
			_ = c.Close()
			delete(clients, c)
		}
	}
}
func sendJSON(c *websocket.Conn, v interface{}) error {
	c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return c.WriteJSON(v)
}

// Alarms: GET lists, POST create
func alarmsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Alarms handler:", r.Method)
	const alarmKey = "alarm"
	if r.Method == http.MethodGet {
		// get all alarms from sorted set
		// GET

		// GET
		items, err := rdb.ZRangeWithScores(ctx, alarmKey, 0, -1).Result()

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		fmt.Println("Alarms in sorted set:", items)
		out := []Alarm{}

		for _, it := range items {
			id := it.Member.(string)

			// read hash
			h, _ := rdb.HGetAll(ctx, "alarm:"+id).Result()
			fmt.Println("Alarm data:", h)
			log.Printf("alarm %s raw hash: %+v\n", id, h)
			if len(h) == 0 {
				continue
			}

			timeMs, _ := strconv.ParseInt(h["timeMs"], 10, 64)
			enabled := h["enabled"] == "1"

			out = append(out, Alarm{
				ID:      id,
				Label:   h["label"],
				TimeMs:  timeMs,
				Enabled: enabled,
			})
		}

		writeJSON(w, out)
		return
	}

	if r.Method == http.MethodPost {
		var req struct {
			Label  string `json:"label"`
			TimeMs int64  `json:"timeMs"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		id := xid.New().String()
		h := map[string]string{
			"label":   req.Label,
			"timeMs":  strconv.FormatInt(req.TimeMs, 10),
			"enabled": "1",
		}
		if err := rdb.HSet(ctx, "alarm:"+id, h).Err(); err != nil {
			log.Printf("HSET failed: %v", err)
			http.Error(w, err.Error(), 500)
			return
		}

		// POST add to sorted set
		if err := rdb.ZAdd(ctx, alarmKey, redis.Z{
			Score:  float64(req.TimeMs),
			Member: id,
		}).Err(); err != nil {
			log.Printf("ZADD failed: %v", err)
			http.Error(w, err.Error(), 500)
			return
		}

		log.Printf("Created alarm %s at %d", id, req.TimeMs)

		alarm := Alarm{ID: id, Label: req.Label, TimeMs: req.TimeMs, Enabled: true}
		writeJSON(w, alarm)
		return
	}

	http.Error(w, "method not allowed", 405)
}

// Single alarm operations: DELETE or PATCH toggle/update
func alarmSingleHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/api/alarm/"):]
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodDelete:
		// Remove hash + ZSET entry
		if err := rdb.Del(ctx, "alarm:"+id).Err(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := rdb.ZRem(ctx, "alarm", id).Err(); err != nil { // FIXED
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	case http.MethodPatch:
		var upd map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&upd); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Apply updates
		if enabled, ok := upd["enabled"]; ok {
			val := "0"
			if b, ok := enabled.(bool); ok && b {
				val = "1"
			}
			rdb.HSet(ctx, "alarm:"+id, "enabled", val)
		}

		if label, ok := upd["label"]; ok {
			if s, ok := label.(string); ok {
				rdb.HSet(ctx, "alarm:"+id, "label", s)
			}
		}

		if tmsRaw, ok := upd["timeMs"]; ok {
			switch v := tmsRaw.(type) {
			case float64:
				tms := int64(v)
				rdb.HSet(ctx, "alarm:"+id, "timeMs", fmt.Sprintf("%d", tms))
				rdb.ZAdd(ctx, "alarm", redis.Z{Score: float64(tms), Member: id}) // FIXED
			case int64:
				rdb.HSet(ctx, "alarm:"+id, "timeMs", fmt.Sprintf("%d", v))
				rdb.ZAdd(ctx, "alarm", redis.Z{Score: float64(v), Member: id}) // FIXED
			}
		}

		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// Alarm checker: every 500ms, pop due alarms and broadcast
func alarmChecker() {
	ticker := time.NewTicker(500 * time.Millisecond) // faster for testing
	defer ticker.Stop()

	for range ticker.C {
		nowMs := time.Now().UnixNano() / int64(time.Millisecond)

		// get due alarms (score <= now)
		items, err := rdb.ZRangeByScore(ctx, "alarm", &redis.ZRangeBy{
			Min:    "-inf",
			Max:    fmt.Sprintf("%d", nowMs),
			Offset: 0,
			Count:  100,
		}).Result()
		fmt.Println("Due alarms:", items)
		if err != nil {
			log.Println("alarmChecker ZRangeByScore error:", err)
			continue
		}

		if len(items) > 0 {
			log.Printf("Found %d alarm(s) due\n", len(items))
		}

		for _, id := range items {
			h, err := rdb.HGetAll(ctx, "alarm:"+id).Result()
			if err != nil {
				log.Println("HGetAll error:", err)
				rdb.ZRem(ctx, "alarms", id)
				continue
			}
			if len(h) == 0 {
				log.Printf("Alarm hash empty, removing %s\n", id)
				rdb.ZRem(ctx, "alarms", id)
				continue
			}
			if h["enabled"] != "1" {
				log.Printf("Alarm %s disabled, removing from set\n", id)
				rdb.ZRem(ctx, "alarms", id)
				continue
			}

			timeMs, err := strconv.ParseInt(h["timeMs"], 10, 64)
			if err != nil {
				log.Println("ParseInt error:", err)
				rdb.ZRem(ctx, "alarms", id)
				continue
			}

			alarm := Alarm{ID: id, Label: h["label"], TimeMs: timeMs, Enabled: true}

			// broadcast alarm notification via WS
			broadcast(WSMessage{Type: "alarm", Data: alarm})
			log.Printf("Broadcasted alarm %s: %s\n", id, h["label"])

			// remove one-shot alarm and mark disabled
			rdb.ZRem(ctx, "alarms", id)
			rdb.HSet(ctx, "alarm:"+id, "enabled", "0")
		}

		// broadcast current time tick
		broadcast(WSMessage{Type: "time", Data: time.Now().Format(time.RFC3339)})
	}
}

// Stopwatch handlers
// GET returns current state, POST controls: {"op":"start"} / {"op":"stop"} / {"op":"reset"}
type StopwatchState struct {
	Running   bool  `json:"running"`
	StartMs   int64 `json:"startMs"` // start epoch ms if running
	ElapsedMs int64 `json:"elapsedMs"`
}

func stopwatchHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s := loadStopwatch()
		writeJSON(w, s)
	case http.MethodPost:
		var op struct {
			Op string `json:"op"`
		}
		if err := json.NewDecoder(r.Body).Decode(&op); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		s := loadStopwatch()
		nowMs := time.Now().UnixNano() / int64(time.Millisecond)
		switch op.Op {
		case "start":
			if !s.Running {
				s.Running = true
				s.StartMs = nowMs
			}
		case "stop":
			if s.Running {
				// accumulate elapsed
				s.ElapsedMs += nowMs - s.StartMs
				s.Running = false
				s.StartMs = 0
			}
		case "reset":
			s = StopwatchState{}
		default:
			http.Error(w, "unknown op", 400)
			return
		}
		saveStopwatch(s)
		// Broadcast stopwatch update
		broadcast(WSMessage{Type: "stopwatch", Data: s})
		writeJSON(w, s)
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func loadStopwatch() StopwatchState {
	val, _ := rdb.Get(ctx, "stopwatch").Result()
	if val == "" {
		return StopwatchState{}
	}
	var s StopwatchState
	_ = json.Unmarshal([]byte(val), &s)
	return s
}
func saveStopwatch(s StopwatchState) {
	b, _ := json.Marshal(s)
	rdb.Set(ctx, "stopwatch", b, 0)
}
