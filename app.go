package main

import (
	"encoding/json"
	"net/http"

	"github.com/syumai/workers-go"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{

			"status": "ok",
		})
	})

	workers.Serve(mux)
}
