package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// TODO: kolla emot databasen istället
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Endast POST tillåten", http.StatusMethodNotAllowed)
		return
	}

	var req loginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Ogiltig JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("Mottaget username: %s\n", req.Username)

	if req.Username == "admin" && req.Password == "admin" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"token": "dummy123",
		})
	} else {
		http.Error(w, "Felaktigt användarnamn eller lösenord", http.StatusUnauthorized)
	}
}
