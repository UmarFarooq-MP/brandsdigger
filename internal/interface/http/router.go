package http

import (
	"brandsdigger/internal/domain/auth"
	"net/http"

	"github.com/gorilla/mux"
)

// frontendOrigin is the only browser origin allowed to call this API
const frontendOrigin = "https://brandsdigger.com"

// withCORS lets the frontend (served from frontendOrigin) call the API from the browser
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", frontendOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Vary", "Origin")

		// Answer browser preflight requests without running the handler
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// CreateRouter sets up the entire router with public and protected routes
func CreateRouter(authHandler *AuthHandler, namesHandler *NamesHandler, tokenService auth.TokenService) *mux.Router {
	r := mux.NewRouter()
	r.Use(withCORS)

	// Public routes
	r.HandleFunc("/healthcheck", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}).Methods("GET")

	r.HandleFunc("/auth/login", authHandler.Login).Methods("POST")
	r.HandleFunc("/auth/signup", authHandler.Signup).Methods("POST")
	r.HandleFunc("/generate/names", namesHandler.ServeHTTP).Methods("POST")

	// Preflight (OPTIONS) routes so browsers can send cross-origin POSTs
	for _, path := range []string{"/healthcheck", "/auth/login", "/auth/signup", "/generate/names"} {
		r.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {}).Methods("OPTIONS")
	}

	// Protected routes
	//protected := r.PathPrefix("/").Subrouter()
	//protected.Use(middleware.JWTMiddleware(tokenService))

	// Add JWT-protected endpoints here
	//protected.HandleFunc("/generate/names", namesHandler.ServeHTTP).Methods("POST")

	return r
}
