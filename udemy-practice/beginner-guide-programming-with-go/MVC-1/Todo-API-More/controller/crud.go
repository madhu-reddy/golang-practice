package controller

import (
	"MVC-1/Todo-API-More/model"
	"MVC-1/Todo-API-More/views"
	"encoding/json"
	"fmt"
	"net/http"
)

func crud() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("func invoked")
		if r.Method == http.MethodPost {
			data := model.PostRequest{}
			json.NewDecoder(r.Body).Decode(&data)
			fmt.Println(data)
			if err := model.CreateTodo(data.Name, data.Todo); err != nil {
				w.Write([]byte("Some Error"))
				return
			}
			// w.WriteHeader(http.StatusCreated)
			// json.NewEncoder(w).Encode(data)
			views.RenderJSONPostRequest(w, data) // Send the response using the View
		} else if r.Method == http.MethodGet {
			name := r.URL.Query().Get("name")
			data, err := model.ReadByName(name)
			if err != nil {
				w.Write([]byte(err.Error()))
				return
			}
			views.RenderJSONReadAll(w, data)
		} else if r.Method == http.MethodDelete {
			name := r.URL.Path[1:]
			data := model.Status{
				Status: "Item deleted",
			}
			if err := model.DeleteTodo(name); err != nil {
				w.Write([]byte("Some Error"))
				return
			}
			views.RenderJSONStatus(w, data)
		}
		//else if r.Method == http.MethodGet {
		//data, err := model.ReadAll()
		//if err != nil {
		//	w.Write([]byte(err.Error()))
		//}
		//views.RenderJSONReadAll(w, data)
		//}

	}
}

/*

crud() Function:
crud() is a function that returns another function of type "http.HandlerFunc".
The returned function func(w http.ResponseWriter, r *http.Request) is of type "http.HandlerFunc"

Inside crud():
Inside that returned function, you can write the logic for handling the request.

Using crud():
You then pass the returned function from crud() in crud.go to http.HandleFunc (in route.go)

*/
