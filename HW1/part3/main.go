// main.go
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type computeResponse struct {
	Operation string  `json:"operation"`
	A         float64 `json:"a"`
	B         float64 `json:"b"`
	Result    float64 `json:"result,omitempty"`
	Error     string  `json:"error,omitempty"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func computeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	query := r.URL.Query()
	op := strings.ToLower(query.Get("op"))
	aStr := query.Get("a")
	bStr := query.Get("b")
	if op == "" || aStr == "" || bStr == "" {
		http.Error(w, "Missing parameters: op, a, b are required", http.StatusBadRequest)
		return
	}
	a, err := strconv.ParseFloat(aStr, 64)
	if err != nil {
		http.Error(w, "Invalid 'a' parameter: not a number", http.StatusBadRequest)
		return
	}
	b, err := strconv.ParseFloat(bStr, 64)
	if err != nil {
		http.Error(w, "Invalid 'b' parameter: not a number", http.StatusBadRequest)
		return
	}
	var result float64
	var errMsg string
	switch op {
	case "add":
		result = a + b
	case "sub":
		result = a - b
	case "mul":
		result = a * b
	case "div":
		if b == 0 {
			errMsg = "division by zero"
		} else {
			result = a / b
		}
	default:
		errMsg = "unknown operation: " + op
	}
	resp := computeResponse{
		Operation: op,
		A:         a,
		B:         b,
	}
	if errMsg != "" {
		resp.Error = errMsg
		w.WriteHeader(http.StatusBadRequest)
	} else {
		resp.Result = result
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/compute", computeHandler)
	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}