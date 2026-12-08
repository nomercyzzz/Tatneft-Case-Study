package server

import (
	"backend/internal/auth"
	"backend/internal/users"
	"backend/internal/middleware"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func NewRouter(db *mongo.Database) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.LoggerMiddleware)

	r.Route("/api/v1", func(api chi.Router) {
		api.Mount("/auth", auth.Routes(db))
		api.Mount("/users", users.Routes())
	})

	return r 
}