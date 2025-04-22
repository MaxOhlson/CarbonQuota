package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/gamelogic/models"

	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginHandler handles user login
// Detta gjordes för att den ska kunna ta in parametrar som inte en vanligt handler annars kan
// kan låta detta vara kvar ifall vi skulle vilja ha det i framtiden
func LoginHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("try login")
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

		// Check if the username exists in the database
		db := DBsetup.GetDBInstance()
		var user models.User
		result := db.Where("username = ?", req.Username).First(&user)
		if result.Error != nil {
			http.Error(w, "Felaktigt användarnamn eller lösenord", http.StatusUnauthorized)
			return
		}

		fmt.Println(user.Username)

		if checkCredentials(req, user) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"token": "dummy123",
			})
		} else {
			http.Error(w, "Felaktigt användarnamn eller lösenord", http.StatusUnauthorized)
		}
	}
}

func checkCredentials(req loginRequest, userDB models.User) bool {
	err := bcrypt.CompareHashAndPassword([]byte(userDB.Password), []byte(req.Password))
	return err == nil
}
