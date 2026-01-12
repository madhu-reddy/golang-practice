# Steps assuming `/ping` URI
- `go mod init MVC`
- `register()` function from the `controller` `route.go` file is called first
- Next `ping()` function from the `controller` `route.go` file is called


<br>

# Controller Package

The `controller` package is responsible for handling API routing and processing requests in the `Todo-API` application. It is built using the **Model-View-Controller (MVC)** architecture, ensuring a clean separation of concerns.

## Features

- **Ping Endpoint:**
  - Provides a `/ping` route for health checks.
  - Responds with a JSON message `pong` and HTTP status code `200 OK`.

- **Routing Setup:**
  - The `Register` function registers all API routes and returns an HTTP router (`http.ServeMux`) for the application.


## Role of the `controller` Package in MVC

The `controller` package plays the **Controller** role in the `Todo-API` application. Below is how each part of the **MVC (Model-View-Controller)** architecture is structured:

- **Model:** Handles the application’s data and logic (e.g., `Response` struct in the `model` package).  
- **View:** Formats and renders responses (e.g., `views.RenderJSON` method in the `views` package).  
- **Controller:** Manages routing and processes incoming HTTP requests (e.g., `Ping` handler and `Register` function).


<br>

## How Go traverse directory to find go.mod
Go keeps going up until it finds `go.`mod`
Go will go up as many levels as needed to find `go.mod`

![alt text](image.png)
![alt text](image-1.png)



