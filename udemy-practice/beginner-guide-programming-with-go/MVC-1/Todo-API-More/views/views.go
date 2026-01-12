package views

import (
	"MVC-1/Todo-API-More/model"
	"encoding/json"
	"net/http"
)

// RenderJSON renders a response as JSON
func RenderJSON(w http.ResponseWriter, data model.Response) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func RenderJSONPostRequest(w http.ResponseWriter, data model.PostRequest) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func RenderJSONReadAll(w http.ResponseWriter, data []model.PostRequest) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func RenderJSONStatus(w http.ResponseWriter, data model.Status) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
