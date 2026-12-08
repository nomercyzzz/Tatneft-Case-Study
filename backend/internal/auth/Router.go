package auth

import (
	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Handler struct {
	users *mongo.Collection
	sessions *mongo.Collection
}

func Routes(db *mongo.Database) chi.Router {
	r := chi.NewRouter()

	h := &Handler{
		users: db.Collection("users"),
		sessions: db.Collection("sessions"),
	}

	r.Post("/register", h.registerHandler)
	r.Post("/login", h.loginHandler)
	r.Post("/logout", h.logoutHandler)

	return r
}