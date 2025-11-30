package routes

import (
	"net/http"
)

func RegisterRoutes() {
    http.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodPost:
            
        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    })
}
