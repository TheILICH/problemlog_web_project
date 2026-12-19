package api

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"problemlog/internal/auth"
	"problemlog/internal/store"
)

type Server struct {
	store  *store.Store
	tokens *auth.Tokens
}

var publicRoutes = []string{
	"GET    /",
	"GET    /health",
	"GET    /overview",
	"POST   /auth/signup",
	"POST   /auth/login",
	"GET    /tags?q=&sort=&order=&page=&limit=",
	"GET    /tags/{id}",
}

var protectedRoutes = []string{
	"POST   /auth/logout",
	"GET    /me",
	"PATCH  /me",
	"PUT    /me/password",
	"PUT    /me/profile",
	"DELETE /me",
	"GET    /problems?q=&tag=&status=&min_rating=&max_rating=&sort=&order=&page=&limit=",
	"POST   /problems",
	"GET    /problems/{id}",
	"PUT    /problems/{id}",
	"PATCH  /problems/{id}",
	"DELETE /problems/{id}",
	"GET    /problems/{id}/attempts",
	"POST   /problems/{id}/attempts",
	"DELETE /problems/{id}/attempts/{attemptId}",
	"GET    /problems/{id}/tags",
	"PUT    /problems/{id}/tags/{tagId}",
	"DELETE /problems/{id}/tags/{tagId}",
	"POST   /tags",
	"PATCH  /tags/{id}",
	"DELETE /tags/{id}",
	"GET    /tags/{id}/problems?q=&status=&min_rating=&max_rating=&sort=&order=&page=&limit=",
	"GET    /stats",
	"GET    /review",
}

func New(s *store.Store, tokens *auth.Tokens) http.Handler {
	srv := &Server{store: s, tokens: tokens}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) { writeError(w, http.StatusNotFound, "route not found") })
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	r.Get("/", srv.index)
	r.Get("/health", srv.health)
	r.Get("/overview", srv.overview)
	r.Post("/auth/signup", srv.signup)
	r.Post("/auth/login", srv.login)
	r.Get("/tags", srv.listTags)
	r.Get("/tags/{id}", srv.getTag)

	r.Group(func(r chi.Router) {
		r.Use(srv.requireAuth)

		r.Post("/auth/logout", srv.logout)

		r.Get("/me", srv.getMe)
		r.Patch("/me", srv.patchMe)
		r.Put("/me/password", srv.changePassword)
		r.Put("/me/profile", srv.putProfile)
		r.Delete("/me", srv.deleteMe)

		r.Get("/problems", srv.listProblems)
		r.Post("/problems", srv.createProblem)
		r.Get("/problems/{id}", srv.getProblem)
		r.Put("/problems/{id}", srv.putProblem)
		r.Patch("/problems/{id}", srv.patchProblem)
		r.Delete("/problems/{id}", srv.deleteProblem)

		r.Get("/problems/{id}/attempts", srv.listAttempts)
		r.Post("/problems/{id}/attempts", srv.addAttempt)
		r.Delete("/problems/{id}/attempts/{attemptId}", srv.deleteAttempt)

		r.Get("/problems/{id}/tags", srv.listProblemTags)
		r.Put("/problems/{id}/tags/{tagId}", srv.attachTag)
		r.Delete("/problems/{id}/tags/{tagId}", srv.detachTag)

		r.Post("/tags", srv.createTag)
		r.Patch("/tags/{id}", srv.patchTag)
		r.Delete("/tags/{id}", srv.deleteTag)
		r.Get("/tags/{id}/problems", srv.listTagProblems)

		r.Get("/stats", srv.stats)
		r.Get("/review", srv.review)
	})

	return r
}

func (s *Server) index(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service":       "problem-log",
		"public":        publicRoutes,
		"auth_required": protectedRoutes,
	})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "db": "down"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "db": "up"})
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	ov, err := s.store.PublicOverview(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ov)
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	st, err := s.store.Stats(r.Context(), currentUser(r))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) review(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.Review(r.Context(), currentUser(r))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
