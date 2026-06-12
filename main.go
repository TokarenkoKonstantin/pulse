package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Check struct {
	URL string    `json:"url"`
	Up  bool      `json:"up"`
	Ms  int64     `json:"latency_ms"`
	At  time.Time `json:"checked_at"`
}

var (
	mu      sync.RWMutex
	results = map[string]Check{}
)

func probe(url string) {
	start := time.Now()
	resp, err := http.Get(url)
	c := Check{URL: url, At: time.Now(), Ms: time.Since(start).Milliseconds()}
	if err == nil {
		c.Up = resp.StatusCode < 400
		resp.Body.Close()
	}
	mu.Lock()
	results[url] = c
	mu.Unlock()
}

func main() {
	targets := strings.Split(os.Getenv("TARGETS"), ",")
	if targets[0] == "" {
		targets = []string{"https://google.com"}
	}
	go func() {
		for {
			for _, t := range targets {
				go probe(t)
			}
			time.Sleep(15 * time.Second)
		}
	}()
	http.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	http.HandleFunc("/status", func(w http.ResponseWriter, _ *http.Request) {
		mu.RLock()
		defer mu.RUnlock()
		json.NewEncoder(w).Encode(results)
	})
	log.Println("pulse listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
