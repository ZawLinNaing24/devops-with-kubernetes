package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
	"sync/atomic"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

var isHealthy atomic.Bool

func main() {
	ctx := context.Background()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Println("Not found Database Url");
	}

	var pool *pgxpool.Pool
	var err error

	// App-level Connection Retry Loop (pgxpool ဖြင့် Database ချိတ်ဆက်ရန် စောင့်ဆိုင်းခြင်း)
	for {
		pool, err = pgxpool.New(ctx, databaseURL)
		if err == nil {
			err = pool.Ping(ctx)
			if err == nil {
				log.Println("Connected to PostgreSQL successfully using pgxpool!")
				break
			}
			pool.Close()
		}

		log.Println("waiting for PostgreSQL...")
		time.Sleep(2 * time.Second)
	}
	defer pool.Close()

	// 'todos' table မရှိသေးပါက အလိုအလျောက် ဆောက်ပေးမည့် Query
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS todos (
			id SERIAL PRIMARY KEY,
			text TEXT NOT NULL
		)
	`)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}
	// Database connection နှင့် table အဆင်ပြေပြီးမှ healthy ဖြစ်စေမည်
	isHealthy.Store(true)

	// Kubernetes liveness/readiness probe အတွက် health endpoint
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status": "method not allowed",
			})
			return
		}

		// Break button နှိပ်ထားလျှင် unhealthy ပြန်ပေးမည်
		if !isHealthy.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status": "unhealthy",
			})
			return
		}

		// Database connection တကယ်ရနေသေးလား စစ်မည်
		pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(pingCtx); err != nil {
			log.Printf("Health check database ping failed: %v", err)

			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status": "unhealthy",
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
		})
	})

	// App ကို intentionally break လုပ်ရန် endpoint
	http.HandleFunc("/break", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status": "method not allowed",
			})
			return
		}

		// နောက်ထပ် health check များအားလုံး 500 ပြန်ပေးစေမည်
		isHealthy.Store(false)

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "app marked unhealthy",
		})
	})

	http.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if !isHealthy.Load() {
			http.Error(w, "application is unhealthy", http.StatusServiceUnavailable)
			return
		}

		// GET Method: Database မှ Todo များကို SELECT လုပ်၍ ပြန်ထုတ်ပေးခြင်း
		if r.Method == http.MethodGet {
			rows, err := pool.Query(ctx, "SELECT id, text FROM todos ORDER BY id ASC")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			defer rows.Close()

			todos := []Todo{}
			for rows.Next() {
				var t Todo
				if err := rows.Scan(&t.ID, &t.Text); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				todos = append(todos, t)
			}

			json.NewEncoder(w).Encode(todos)
			return
		}

		// POST Method: Todo အသစ်ကို Database ထဲသို့ INSERT လုပ်၍ သိမ်းဆည်းခြင်း
		if r.Method == http.MethodPost {
			var newTodo Todo
			if err := json.NewDecoder(r.Body).Decode(&newTodo); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			// 1. Request Logging - ဝင်လာတဲ့ Todo အားလုံးကို Log မှတ်မည်
			log.Printf("INFO: Received todo request | Text: %s", newTodo.Text)

			// 2. Character Limit Validation (140 characters ကန့်သတ်ချက်)
			if len(newTodo.Text) > 140 {
				log.Printf("WARNING: Todo rejected - exceeds 140 characters (Length: %d)", len(newTodo.Text))
				http.Error(w, "Todo is too long (maximum 140 characters allowed)", http.StatusBadRequest)
				return
			}

			query := `INSERT INTO todos (text) VALUES ($1) RETURNING id`
			err := pool.QueryRow(ctx, query, newTodo.Text).Scan(&newTodo.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(newTodo)
			return
		}
	})

	log.Println("Todo Backend listening on port 5000...")
	if err := http.ListenAndServe(":5000", nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}