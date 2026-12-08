package users

import (
	"github.com/go-chi/chi/v5"
)

func Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", getAllUsersHandler)
	r.Get("/profile", getProfileHandler)
	r.Patch("/profile", updateProfileHandler)
	r.Delete("/profile", deleteProfileHandler)
	
	return r
}

