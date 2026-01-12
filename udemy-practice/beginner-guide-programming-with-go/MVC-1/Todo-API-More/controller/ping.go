package controller

import (
	"MVC-1/Todo-API-More/model"
	"MVC-1/Todo-API-More/views"
	"net/http"
)

func ping() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			data := model.Response{
				Code: http.StatusOK,
				Body: "pong",
			}
			views.RenderJSON(w, data) // Send the response using the View
		}
	}
}
