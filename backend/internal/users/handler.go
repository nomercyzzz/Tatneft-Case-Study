package users 

import (
	"net/http"
)

func getAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("GetAllUsers"))
}

func getProfileHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("getProfile"))
}

func updateProfileHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("updateProfile"))
}

func deleteProfileHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("delete profile"))
}