package errors

import (
	"belize-holidays-api/utils"
	"fmt"
	"net/http"
)

// APIError represents an API error response
type APIError struct {
	Err     string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"-"`
}

// Error implements the error interface
func (e APIError) Error() string {
	return e.Err
}

// SendError sends an error response to the client
func SendError(w http.ResponseWriter, err APIError) {
	utils.WriteJSON(w, err.Code, err)
}

// BadRequest creates a 400 Bad Request error
func BadRequest(message string) APIError {
	return APIError{
		Err:     "Bad Request",
		Message: message,
		Code:    http.StatusBadRequest,
	}
}

// NotFound creates a 404 Not Found error
func NotFound(message string) APIError {
	return APIError{
		Err:     "Not Found",
		Message: message,
		Code:    http.StatusNotFound,
	}
}

// InternalServerError creates a 500 Internal Server Error
func InternalServerError(message string) APIError {
	return APIError{
		Err:     "Internal Server Error",
		Message: message,
		Code:    http.StatusInternalServerError,
	}
}

// InvalidYearError creates an error for invalid year format
func InvalidYearError(yearStr string) APIError {
	return BadRequest(fmt.Sprintf("Invalid year format: %s. Please provide a 4-digit year, e.g. /api/holidays/year/2026", yearStr))
}

// NoDataForYearError creates an error for missing year data
func NoDataForYearError(year int) APIError {
	return NotFound(fmt.Sprintf("No holiday data found for %d. Currently only 2026 is available.", year))
}

// InvalidYearRangeError creates an error for year out of valid range
func InvalidYearRangeError(year int) APIError {
	return BadRequest(fmt.Sprintf("Year %d is out of valid range (1900-2100). Please provide a year between 1900 and 2100.", year))
}