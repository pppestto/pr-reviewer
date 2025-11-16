package apperr

import (
    "errors"
    "net/http"
    "encoding/json"
    "net/http/httputil"
)

type AppError struct {
    Code       string `json:"code"`
    Message    string `json:"message"`
    HTTPStatus int    `json:"-"`
}

func (e *AppError) Error() string { return e.Message }

func New(code, message string, httpStatus int) *AppError {
    return &AppError{Code: code, Message: message, HTTPStatus: httpStatus}
}

// WriteAppError writes the application error according to OpenAPI schema.
func WriteAppError(w http.ResponseWriter, err error) {
    var ae *AppError
    if errors.As(err, &ae) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(ae.HTTPStatus)
        _ = json.NewEncoder(w).Encode(map[string]interface{}{"error": map[string]interface{}{"code": ae.Code, "message": ae.Message}})
        return
    }

    // fallback: internal server error
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusInternalServerError)
    _ = json.NewEncoder(w).Encode(map[string]interface{}{"error": map[string]interface{}{"code": "INTERNAL_ERROR", "message": err.Error()}})
}

// Debug helper to return full dump of request for logging if needed.
func DumpRequest(r *http.Request) string {
    b, _ := httputil.DumpRequest(r, false)
    return string(b)
}
