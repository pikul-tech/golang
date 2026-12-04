package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type WebhookData struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"`
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("REQUEST: %s %s | Remote: %s", r.Method, r.URL.Path, r.RemoteAddr)
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()

	var payload WebhookData

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Odebrane informacje
	log.Printf("Odebrano webhook: %+v\n", payload)

	// Odpowiedź do klienta
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"message": "Dane odebrane",
		"time":    time.Now(),
	})
}

func main() {
	http.HandleFunc("/webhook", webhookHandler)

	log.Println("Serwer HTTPS uruchomiony na porcie 8443")

	err := http.ListenAndServeTLS(
		":8443",
		"server.crt",
		"server.key",
		nil,
	)

	if err != nil {
		log.Fatal(err)
	}
}
