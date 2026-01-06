package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/joho/godotenv"
)

const (
	maxRequestsPerHour = 50
	maxTrackedIPs      = 10000
)

type requestLog struct {
	mu    sync.Mutex
	times []time.Time
}

var ipCache *lru.Cache[string, *requestLog]

func init() {
	var err error
	ipCache, err = lru.New[string, *requestLog](maxTrackedIPs)
	if err != nil {
		log.Fatal("Failed to create LRU cache:", err)
	}
}

// checkRateLimit returns true if request is allowed, false if rate limited
func checkRateLimit(ip string) (allowed bool, remaining int) {
	now := time.Now()
	hourAgo := now.Add(-time.Hour)

	// Get or create request log for this IP
	log, ok := ipCache.Get(ip)
	if !ok {
		log = &requestLog{times: []time.Time{}}
		ipCache.Add(ip, log)
	}

	log.mu.Lock()
	defer log.mu.Unlock()

	// Filter to only requests in the last hour
	var valid []time.Time
	for _, t := range log.times {
		if t.After(hourAgo) {
			valid = append(valid, t)
		}
	}

	if len(valid) >= maxRequestsPerHour {
		log.times = valid
		return false, 0
	}

	// Add this request
	log.times = append(valid, now)
	return true, maxRequestsPerHour - len(log.times)
}

type ClaudeRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Messages  []Message `json:"messages"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ClaudeResponse struct {
	Content []Content `json:"content"`
	Error   *APIError `json:"error,omitempty"`
}

type Content struct {
	Text string `json:"text"`
}

type APIError struct {
	Message string `json:"message"`
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (for proxies/load balancers)
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return forwarded
	}
	// Check X-Real-IP header
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}
	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

func claudeProxyHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check rate limit
	clientIP := getClientIP(r)
	allowed, remaining := checkRateLimit(clientIP)
	if !allowed {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Rate limit exceeded. Maximum 25 requests per hour. Please try again later.",
		})
		log.Printf("Rate limited IP: %s", clientIP)
		return
	}
	log.Printf("Request from %s (remaining: %d)", clientIP, remaining)

	// Get API key from environment
	apiKey := os.Getenv("CLAUDE_API_KEY")
	if apiKey == "" {
		http.Error(w, "API key not configured", http.StatusInternalServerError)
		return
	}

	// Read request body
	var requestBody ClaudeRequest
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Marshal request to JSON
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		http.Error(w, "Failed to marshal request", http.StatusInternalServerError)
		return
	}

	// Create request to Claude API
	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	// Send request to Claude API
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Failed to call Claude API", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read response", http.StatusInternalServerError)
		return
	}

	// Forward the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write(body)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	http.HandleFunc("/api/claude", claudeProxyHandler)
	http.HandleFunc("/health", healthHandler)

	// Determine dist directory path
	distDir := "./dist"
	if _, err := os.Stat(distDir); os.IsNotExist(err) {
		distDir = "../dist"
	}
	
	fmt.Printf("Serving static files from: %s\n", distDir)
	fs := http.FileServer(http.Dir(distDir))
	http.Handle("/", fs)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server starting on port %s...\n", port)
	fmt.Printf("Rate limit: %d requests per hour per IP\n", maxRequestsPerHour)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
