package server


import (
	"net/http"

	"github.com/mohakchakraborty2004/workspace-cloud/internal/handlers"
)



func (s *Server) registerRoutes() {
	healthHandler := handlers.NewHealthHandler()

	s.router.Get("/health", healthHandler.HealthCheck )

	s.router.Get("/welcome", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"message": "Welcome to Workspace Cloud! 🚀"}`))
	})

}