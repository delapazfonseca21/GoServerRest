package handlers

import (
	"encoding/json"
	"net/http"
	"servidor-proyecto/server"
)

type HomeResponse struct {
	Message string `json:"message"`
	Estado  bool   `json:"estado"`
}

func HomeHandler(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(HomeResponse{
			Message: "Te quiero mucho Icelys",
			Estado:  true,
		})
	}
}
