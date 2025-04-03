package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// NOTE Gammal för att testa i början

type NameRequest struct {
	Name string `json:"name"`
}

func NameHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Endast POST tillåten", http.StatusMethodNotAllowed)
		return
	}

	var req NameRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Ogiltig JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("Mottaget namn: %s\n", req.Name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Hej " + req.Name + "!",
	})
}
