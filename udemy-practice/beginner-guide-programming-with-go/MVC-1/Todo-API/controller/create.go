package controller

import (
	"MVC-1/Todo-API/model"
	"net/http"
)

func create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			if err := model.CreateTodo(); err != nil {
				w.Write([]byte("Some Error"))
				return
			}
		}
	}
}
