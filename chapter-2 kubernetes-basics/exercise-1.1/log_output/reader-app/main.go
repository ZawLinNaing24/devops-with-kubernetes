package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	logFilePath    = "/usr/src/app/files/log.txt"
	configFilePath = "/usr/src/app/config/information.txt"
)

func statusHandler(w http.ResponseWriter, r *http.Request) {
	// ၁။ Log File (Writer က ရေးထားသည်) ကို ဖတ်ပါ
	logData, err := os.ReadFile(logFilePath)
	if err != nil {
		http.Error(w, "Log file not generated yet...", http.StatusNotFound)
		return
	}

	// ၂။ ConfigMap မှ Mounted File (information.txt) ကို ဖတ်ပါ
	fileContentBytes, err := os.ReadFile(configFilePath)
	fileText := ""
	if err == nil {
		fileText = strings.TrimSpace(string(fileContentBytes))
	} else {
		log.Printf("Error reading config file at %s: %v", configFilePath, err)
	}

	// ၃။ Environment Variable (MESSAGE) ကို ဖတ်ပါ
	messageEnv := os.Getenv("MESSAGE")

	// ၄။ Ping-pong Count ကို HTTP endpoint မှ ဖတ်ပါ (Timeout 2s ဖြင့်)
	pingCount := "0"
	pingPongURL := os.Getenv("PINGPONG_URL")
	if pingPongURL == "" {
		pingPongURL = "http://pingpong-svc:8080/count"
	}

	client := http.Client{
		Timeout: 2 * time.Second,
	}

	resp, err := client.Get(pingPongURL)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			body, readErr := io.ReadAll(resp.Body)
			if readErr == nil {
				pingCount = strings.TrimSpace(string(body))
			} else {
				log.Printf("Error reading ping count response body: %v", readErr)
			}
		} else {
			log.Printf("Ping-pong returned non-200 status (%d) from %s", resp.StatusCode, pingPongURL)
		}
	} else {
		log.Printf("Error fetching ping count from %s: %v", pingPongURL, err)
	}

	responseText := fmt.Sprintf(
		"file content: %s\nenv variable: MESSAGE=%s\n%s.\nPing / Pongs: %s\n",
		fileText,
		messageEnv,
		strings.TrimSpace(string(logData)),
		pingCount,
	)

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(responseText))
}

func checkHealthzHandler(w http.ResponseWriter, r *http.Request) {
	client := http.Client{
		Timeout: 2 * time.Second,
	}

	// pingpong-svc ရဲ့ Port ကို လိုအပ်သလို ညှိပါ (ဥပမာ :8080)
	resp, err := client.Get("http://pingpong-svc:8080/healthz")
	if err != nil {
		http.Error(w, "ping-pong is not reachable", http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		http.Error(w, "ping-pong is not ready", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	http.HandleFunc("/", statusHandler)
	http.HandleFunc("/healthz", checkHealthzHandler)

	log.Printf("Reader Server is listening on port %s...", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}