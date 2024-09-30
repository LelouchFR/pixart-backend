package api

import (
	"fmt"
	"net/http"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Printf("ResponseWriter: %d\nHost: %s", w, r.RemoteAddr)
}
