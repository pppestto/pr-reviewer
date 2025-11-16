package http

import (
	"net/http"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/pkg/errors"
)

type Server struct {
	router                *chi.Mux
	teamHandler           *TeamHandler
	userHandler           *UserHandler
	userAssignmentHandler *UserAssignmentHandler
	prHandler             *PRHandler
}

func NewServer(
	teamHandler *TeamHandler,
	userHandler *UserHandler,
	userAssignmentHandler *UserAssignmentHandler,
	prHandler *PRHandler,
) (*Server, error) {

	if teamHandler == nil || userHandler == nil || prHandler == nil || userAssignmentHandler == nil {
		return nil, errors.New("all handlers must be provided")
	}

	s := &Server{
		router:                chi.NewRouter(),
		teamHandler:           teamHandler,
		userHandler:           userHandler,
		userAssignmentHandler: userAssignmentHandler,
		prHandler:             prHandler,
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s, nil
}

func (s *Server) setupMiddleware() {
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
	s.router.Use(middleware.RequestID)
}

func (s *Server) setupRoutes() {
	s.router.Route("/team", func(r chi.Router) {
		r.Mount("/", s.teamHandler.Routes())
	})

	s.router.Route("/users", func(r chi.Router) {
		r.Mount("/", s.userHandler.Routes())
	})

	s.router.Route("/stats", func(r chi.Router) {
		r.Mount("/", s.userAssignmentHandler.Routes())
	})

	s.router.Route("/pullRequest", func(r chi.Router) {
		r.Mount("/", s.prHandler.Routes())
	})

	s.router.Get("/health", s.healthCheck)
}

func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.router)
}
