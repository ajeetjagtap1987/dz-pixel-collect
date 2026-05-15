package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

// 1x1 transparent GIF (43 bytes) — what we return for every pixel hit
var pixel, _ = base64.StdEncoding.DecodeString(
	"R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7",
)

var rdb *redis.Client

func main() {
	rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", env("REDIS_HOST", "localhost"), env("REDIS_PORT", "6379")),
		Password: os.Getenv("REDIS_PASSWORD"),
	})

	// Non-fatal Redis probe at startup
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("WARN redis ping failed: %v (continuing anyway)", err)
	} else {
		log.Println("redis: connected")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", health)
	mux.HandleFunc("/p", servePixel)
	mux.HandleFunc("/", root)

	addr := ":" + env("PORT", "8080")
	log.Printf("collect-svc listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "collect-svc",
		"version": env("APP_VERSION", "dev"),
	})
}

func servePixel(w http.ResponseWriter, r *http.Request) {
	user := r.URL.Query().Get("u")
	event := r.URL.Query().Get("e")

	if user != "" && event != "" {
		// Fire-and-forget enqueue to Redis Stream — worker-svc consumes from this
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			_, err := rdb.XAdd(ctx, &redis.XAddArgs{
				Stream: "pixel:events:stream",
				MaxLen: 1_000_000,
				Approx: true,
				Values: map[string]interface{}{
					"user":      user,
					"event":     event,
					"ip":        r.RemoteAddr,
					"userAgent": r.UserAgent(),
					"referrer":  r.Referer(),
					"ts":        time.Now().Unix(),
				},
			}).Result()
			if err != nil {
				log.Printf("xadd error: %v", err)
			}
		}()
	}

	// Anti-cache headers so every hit reaches origin
	w.Header().Set("Content-Type", "image/gif")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	_, _ = w.Write(pixel)
}

func root(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintln(w, "pixel-collect ready — POST /p?u=USER&e=EVENT")
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
