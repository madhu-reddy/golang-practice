package model

// Response is the structure for the response data
type Response struct {
	Code int         `json:"code"`
	Body interface{} `json:"body"`
}
