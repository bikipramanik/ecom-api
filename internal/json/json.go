package json

import (
	"encoding/json"
	"net/http"
)

// Write sends a JSON HTTP response back to the client (similar to jsonEncode in Dart).
func Write(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}
