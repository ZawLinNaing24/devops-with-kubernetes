package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Println("Not Found Database URL")
	}

	var pool *pgxpool.Pool
	var dbReady atomic.Bool

	// Background Goroutine ဖြင့် Database ချိတ်ဆက်ခြင်းနှင့် Table ပြင်ဆင်ခြင်း
	go func() {
		for {
			p, err := pgxpool.New(ctx, databaseURL)
			if err == nil {
				if err = p.Ping(ctx); err == nil {
					_, err = p.Exec(ctx, `
						CREATE TABLE IF NOT EXISTS ping_pongs (
							id INTEGER PRIMARY KEY,
							count INTEGER NOT NULL
						)
					`)
					if err == nil {
						_, err = p.Exec(ctx, `
							INSERT INTO ping_pongs (id, count)
							VALUES (1, 0)
							ON CONFLICT (id) DO NOTHING
						`)
					}

					if err == nil {
						pool = p
						dbReady.Store(true)
						log.Println("Connected to PostgreSQL and initialized schema successfully!")
						return
					}
					log.Printf("Failed to initialize schema: %v", err)
				}
				p.Close()
			}

			log.Println("waiting for PostgreSQL...")
			time.Sleep(2 * time.Second)
		}
	}()

	ensureDBReady := func(w http.ResponseWriter) bool {
		if !dbReady.Load() || pool == nil {
			http.Error(w, "Database not ready", http.StatusServiceUnavailable)
			return false
		}
		return true
	}

	// ReadinessProbe Endpoint (/healthz)
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if !ensureDBReady(w) {
			return
		}

		pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(pingCtx); err != nil {
			http.Error(w, "Database unreachable", http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	// 1. Root / Ping-pong Endpoint: Request ရောက်တိုင်း count ကို Database ထဲတွင် တိုးမည်
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if !ensureDBReady(w) {
			return
		}

		reqCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		var count int
		err := pool.QueryRow(reqCtx, `
			UPDATE ping_pongs
			SET count = count + 1
			WHERE id = 1
			RETURNING count
		`).Scan(&count)
		if err != nil {
			log.Printf("Database error on /: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "pong %d", count)
	})

	// 2. /count Endpoint: Database ထဲရှိ လက်ရှိ count တန်ဖိုးကို ထုတ်ပေးမည်
	http.HandleFunc("/count", func(w http.ResponseWriter, r *http.Request) {
		if !ensureDBReady(w) {
			return
		}

		reqCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		var count int
		err := pool.QueryRow(reqCtx, `
			SELECT count FROM ping_pongs WHERE id = 1
		`).Scan(&count)
		if err != nil {
			log.Printf("Database error on /count: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "%d", count)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Ping-pong app listening on port %s...", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}