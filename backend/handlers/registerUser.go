package handlers

import (
	"encoding/json"
	"net/http"

	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/gamelogic/models"

	"golang.org/x/crypto/bcrypt"
)

// Separate input struct for registration
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Separate output struct (response to the client)
type RegisterResponse struct {
	Token string `json:"token"`
}

// RegisterHandler handles user registration
// Detta gjordes för att den ska kunna ta in parametrar som inte en vanligt handler annars kan
// kan låta detta vara kvar ifall vi skulle vilja ha det i framtiden
func RegisterHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Endast POST tillåten", http.StatusMethodNotAllowed)
			return
		}

		var req RegisterRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "Ogiltig JSON", http.StatusBadRequest)
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Kunde inte kryptera lösenord", http.StatusInternalServerError)
			return
		}

		user := models.User{
			Username: req.Username,
			Password: string(hashedPassword),
		}

		db := DBsetup.GetDBInstance()

		result := db.Create(&user) 
		if result != nil {
			http.Error(w, "Användarnamn finns redan", http.StatusConflict)
			return
		}

		// Return JSON with token
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(RegisterResponse{
			Token: "dummy123",
		})
	}
}
