package handlers

import (
	"fmt"
	"net/http"
)

// verkar vara som en default, när man kommer fel?
func DefaultHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "You found a secret page")
}
