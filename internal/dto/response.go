package dto

import "net/http"

// Response is the unified API response envelope.
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func OK(data interface{}) Response {
	return Response{Code: http.StatusOK, Message: "success", Data: data}
}

func Created(data interface{}) Response {
	return Response{Code: http.StatusCreated, Message: "created", Data: data}
}

func Error(code int, msg string) Response {
	return Response{Code: code, Message: msg}
}

// Paginated holds list results with total count for pagination.
type Paginated struct {
	Items interface{} `json:"items"`
	Total int64       `json:"total"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
}
