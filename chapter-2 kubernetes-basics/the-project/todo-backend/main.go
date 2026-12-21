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
	"strconv"
	"strings"
)

type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`   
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
			text TEXT NOT NULL,
			done BOOLEAN NOT NULL DEFAULT false
		)
	`)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}

	// For existing tables that were created without the done column
	_, _ = pool.Exec(ctx, `
		ALTER TABLE todos 
		ADD COLUMN IF NOT EXISTS done BOOLEAN NOT NULL DEFAULT false
	`)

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
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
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
			rows, err := pool.Query(ctx, "SELECT id, text, done FROM todos ORDER BY id ASC")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			defer rows.Close()

			todos := []Todo{}
			for rows.Next() {
				var t Todo
				if err := rows.Scan(&t.ID, &t.Text, &t.Done); err != nil {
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

			query := `INSERT INTO todos (text, done) VALUES ($1, $2) RETURNING id`
			err := pool.QueryRow(ctx, query, newTodo.Text, newTodo.Done).Scan(&newTodo.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(newTodo)
			return
		}
	})

	// ===== /todos/{id}  (PUT update) =====
	http.HandleFunc("/todos/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if !isHealthy.Load() {
			http.Error(w, "application is unhealthy", http.StatusServiceUnavailable)
			return
		}

		// Extract ID from path: /todos/123 → "123"
		path := strings.TrimPrefix(r.URL.Path, "/todos/")
		path = strings.Trim(path, "/")
		if path == "" {
			http.Error(w, "Missing todo ID", http.StatusBadRequest)
			return
		}

		id, err := strconv.Atoi(path)
		if err != nil {
			http.Error(w, "Invalid todo ID", http.StatusBadRequest)
			return
		}

		// PUT - update todo (mainly for setting done = true)
		if r.Method == http.MethodPut {
			var updateData struct {
				Text *string `json:"text"`
				Done *bool   `json:"done"`
			}

			if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			// First check if the todo exists
			var existing Todo
			err := pool.QueryRow(ctx, "SELECT id, text, done FROM todos WHERE id = $1", id).
				Scan(&existing.ID, &existing.Text, &existing.Done)
			if err != nil {
				http.Error(w, "Todo not found", http.StatusNotFound)
				return
			}

			// Apply updates
			newText := existing.Text
			newDone := existing.Done

			if updateData.Text != nil {
				if len(*updateData.Text) > 140 {
					http.Error(w, "Todo is too long (maximum 140 characters allowed)", http.StatusBadRequest)
					return
				}
				newText = *updateData.Text
			}
			if updateData.Done != nil {
				newDone = *updateData.Done
			}

			_, err = pool.Exec(ctx,
				"UPDATE todos SET text = $1, done = $2 WHERE id = $3",
				newText, newDone, id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			// Return the updated todo
			updated := Todo{
				ID:   id,
				Text: newText,
				Done: newDone,
			}

			log.Printf("INFO: Updated todo id=%d | done=%v", id, newDone)
			json.NewEncoder(w).Encode(updated)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	log.Println("Todo Backend listening on port 5000...")
	if err := http.ListenAndServe(":5000", nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}