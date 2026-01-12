package views

import (
	"MVC-1/Todo-API/model"
	"encoding/json"
	"net/http"
)

// RenderJSON renders a response as JSON
func RenderJSON(w http.ResponseWriter, data model.Response) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
