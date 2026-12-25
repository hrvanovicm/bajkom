package health

import (
	"encoding/json"
	"net/http"
)

type HealthResponse struct {
	Status string
}

// TODO
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	v := HealthResponse{
		Status: "OK",
	}

	if err := json.NewEncoder(w).Encode(v); err != nil {

	}
}
