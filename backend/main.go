package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type User struct {
	Name string `json:"name"`
}

func main() {
	http.HandleFunc("/", withCORS(homeHandler))
	http.HandleFunc("/api/name", withCORS(nameHandler))
	http.HandleFunc("/api/login", withCORS(loginHandler))

	fmt.Println("Servern körs på http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

// HANDLER FUNCTIONS
func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hej från CarbonQuest!")
}


// login 

type loginRequest struct{
	Username string `json:"username"`
	Password string `json:"password"`
}
func loginHandler(w http.ResponseWriter, r *http.Request){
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

	// TODO: här vill vi ha en koll som kolla emot databasen
	if req.Username == "admin" && req.Password == "admin" {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "message": "Inloggning lyckades!",
        })
    } else {
        http.Error(w, "Felaktigt användarnamn eller lösenord", http.StatusUnauthorized)
    }
}

// handle the /api/name POST req
type NameRequest struct {
	Name string `json:"name"`
}
func nameHandler(w http.ResponseWriter, r *http.Request) {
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

// Detta kan man ockåså göra med middleware. Detta godkänner godkända adresser 
func withCORS(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // Lägg till CORS-headers
        w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

        // Om det är en preflight (OPTIONS), svara direkt
        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusOK)
            return
        }

        // Gå vidare till riktiga handlern
		// TODO: hur funkar detta?
        next.ServeHTTP(w, r)
    }
}
