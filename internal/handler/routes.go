package handler

import (
	"github.com/go-chi/chi/v5"
	"github.com/jskonst/ai-teacher-backend/internal/mw"
	"github.com/jskonst/ai-teacher-backend/internal/repository"
	"github.com/jskonst/ai-teacher-backend/internal/service"
)

func SetupRoutes(r chi.Router, repo repository.Repository, openmaic *service.OpenMAICClient, limiter *service.RateLimiter, adminToken string) {
	h := NewHandler(repo, openmaic, limiter)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/proxy/generate", h.GenerateCourse)

		r.Route("/users", func(r chi.Router) {
			r.Get("/{id}", h.GetUser)
			r.Post("/", h.CreateUser)
			r.Put("/{id}", h.UpdateUser)
		})

		r.Route("/admin", func(r chi.Router) {
			r.Use(mw.AdminAuth(adminToken))
			r.Get("/users", h.ListUsers)
			r.Get("/stats", h.GetStats)
		})
	})
}
