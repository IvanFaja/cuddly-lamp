package engine

import (
	"encoding/json/v2"
	"errors"
	"net/http"
)

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	WriteJSONError(w, "Not found", http.StatusNotFound, errors.New("Not found"))
}

func WriteJSONError(w http.ResponseWriter, message string, statusCode int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{
		Code:    statusCode,
		Message: message,
	}
	if err := json.MarshalWrite(w, response); err != nil {
		http.Error(w, `{"error": "Internal Server Error"}`, http.StatusInternalServerError)
	}
}

func WriteJson(w http.ResponseWriter, body any, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.MarshalWrite(w, body); err != nil {
		WriteJSONError(w, "Internal Server Error", http.StatusInternalServerError, err)
	}
}
