package main

import (
	"encoding/json"
	"io"
	"net/http"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		response := map[string]string{"status": "ok", "Method": r.Method}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	http.HandleFunc("/exchange", func(w http.ResponseWriter, r *http.Request) {
		resp, err := http.Get("https://www.cbr-xml-daily.ru/daily_json.js")
		if err != nil {
			http.Error(w, "Failed to fetch exchange rates", http.StatusInternalServerError)
			return
		}

		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, "Failed to read exchange rates", http.StatusInternalServerError)
			return
		}

		response := map[string]string{
			"status":   "ok",
			"Method":   r.Method,
			"exchange": string(body),
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	http.ListenAndServe(":8080", nil)
}
