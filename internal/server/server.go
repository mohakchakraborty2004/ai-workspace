package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	router *chi.Mux
	port  string
}

func NewServer() *Server {
	s := &Server{
		router: chi.NewRouter(),
		port:   ":8080",
	}

	s.registerRoutes()

	return s
}

func (s *Server) Start() error {
	return http.ListenAndServe(s.port, s.router)
}