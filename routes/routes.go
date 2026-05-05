package routes

import (
	"belize-holidays-api/handlers"
	"net/http"
)

// corsMiddleware adds CORS headers to allow cross-origin requests
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// SetupRoutes configures all the API routes
func SetupRoutes(mux *http.ServeMux) {
	// API endpoints with CORS middleware
	mux.HandleFunc("/api/holidays/current-month", corsMiddleware(http.HandlerFunc(handlers.HandleThisMonth)).ServeHTTP)
	mux.HandleFunc("/api/holidays/this-month", corsMiddleware(http.HandlerFunc(handlers.HandleThisMonth)).ServeHTTP) // alias
	mux.HandleFunc("/api/holidays/next-month", corsMiddleware(http.HandlerFunc(handlers.HandleNextMonth)).ServeHTTP)
	mux.HandleFunc("/api/holidays/occasions", corsMiddleware(http.HandlerFunc(handlers.HandleOccasions)).ServeHTTP)
	mux.HandleFunc("/api/holidays/dates", corsMiddleware(http.HandlerFunc(handlers.HandleDates)).ServeHTTP)
	mux.HandleFunc("/api/holidays/days", corsMiddleware(http.HandlerFunc(handlers.HandleDays)).ServeHTTP)
	mux.HandleFunc("/api/holidays/today-check", corsMiddleware(http.HandlerFunc(handlers.HandleTodayCheck)).ServeHTTP)
	mux.HandleFunc("/api/holidays/next", corsMiddleware(http.HandlerFunc(handlers.HandleNext)).ServeHTTP)
	mux.HandleFunc("/api/holidays/year/", corsMiddleware(http.HandlerFunc(handlers.HandleByYear)).ServeHTTP)

	// Static UI files
	mux.Handle("/", http.FileServer(http.Dir("./")))
}