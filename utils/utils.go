package utils

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// TodayMidnight returns the current date at midnight
func TodayMidnight() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
}

// WriteJSON writes a JSON response with the given status code
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// ValidYear checks if a year is within a reasonable range (1900-2100)
func ValidYear(year int) bool {
	return year >= 1900 && year <= 2100
}

// YearParam extracts the year parameter from the request query string
func YearParam(r *http.Request, fallback int) int {
	if s := r.URL.Query().Get("year"); s != "" {
		if y, err := strconv.Atoi(s); err == nil {
			if ValidYear(y) {
				return y
			}
		}
	}
	return fallback
}