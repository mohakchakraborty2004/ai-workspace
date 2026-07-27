package server


import (
	"net/http"
)

func (s *Server) registerRoutes() {

	s.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {

		w.Write([]byte("Workspace Cloud is Healthy 🚀"))

	})

	s.router.Get("/welcome", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"message": "Welcome to Workspace Cloud! 🚀"}`))
	})

}