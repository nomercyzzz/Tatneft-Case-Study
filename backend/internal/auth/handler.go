package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/argon2"
)

const (
    memory      uint32 = 64 * 1024
    iterations  uint32 = 3
    parallelism uint8  = 4
    keyLen      uint32 = 32
)

type Request struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Response struct {
	Success bool `json:"success"`
	Message string `json:"message"`
}

type User struct {
	ID bson.ObjectID `bson:"_id,omitempty"`
	Username string `bson:"username"`
	PasswordHash string `bson:"password_hash"`
}

type Session struct {
    ID string        `bson:"_id"`
    UserID bson.ObjectID `bson:"user_id"`
    CreatedAt time.Time     `bson:"created_at"`
    ExpiresAt time.Time     `bson:"expires_at"`
}

const (
	tokenLen = 32
	sessionTTL = 12 * time.Hour
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println(err)
	}
}

func generateToken() (string, error) {
	token := make([]byte, tokenLen)

	if _, err := rand.Read(token); err != nil {
		return "", err 
	}

	return base64.RawStdEncoding.EncodeToString(token), nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))

	return fmt.Sprintf("%x", hash)
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)

	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		keyLen,
	)

	saltBase64 := base64.RawStdEncoding.EncodeToString(salt)
	hashBase64 := base64.RawStdEncoding.EncodeToString(hash)

	phc := fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		memory,
		iterations,
		parallelism,
		saltBase64,
		hashBase64,
	)

	return phc, nil
}

func verifyPassword(password, phc string) (bool, error) {
	parts := strings.Split(phc, "$")

	if len(parts) != 6 {
		return false, errors.New("Invalid phc format")
	}

	if parts[1] != "argon2id" {
		return false, errors.New("Invalid version")
	}

	saltBase64 := parts[4]
	hashBase64 := parts[5]

	var memory uint32
	var iterations uint32
	var parallelism uint8	

	n, err := fmt.Sscanf(
		parts[3],
		"m=%d,t=%d,p=%d",
		&memory,
		&iterations,
		&parallelism,
	)

	if err != nil || n != 3 {
		return false, errors.New("invalid PHC parameters")
	}

	hash, err := base64.RawStdEncoding.DecodeString(hashBase64)

	if err != nil {
		return false, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(saltBase64)

	if err != nil {
		return false, err
	}

	newHash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		keyLen,
	)

	return subtle.ConstantTimeCompare(hash, newHash) == 1, nil
}

func (h *Handler)registerHandler(w http.ResponseWriter, r *http.Request) {
	var request Request

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Println(err)

		return
	}

	if request.Username == "" {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Username is required",
		})

		return
	}

	if request.Password == "" {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Password is required",
		})

		return
	}

	filter := bson.M{
		"username": request.Username,
	}

	err := h.users.FindOne(r.Context(), filter).Err()

	if err == nil {
		writeJSON(w, http.StatusConflict, Response{
			Success: false,
			Message: "User already exists",
		})

		return
	}

	if !errors.Is(err, mongo.ErrNoDocuments) {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "Internal server error",
		})

		return
	}
	
	phc, err := hashPassword(request.Password)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "Internal server error",
		})

		return
	}

	user := User{
		Username: request.Username,
		PasswordHash: phc,
	}

	_, err = h.users.InsertOne(r.Context(), user)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "Internal setver error",
		})

		return
	}

	writeJSON(w, http.StatusCreated, Response{
		Success: true,
		Message: "Register success",
	})
}

func (h *Handler) loginHandler(w http.ResponseWriter, r *http.Request) {
	var request Request

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Println(err)

		return
	}

	if request.Username == "" {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Username is required",
		})

		return
	}

	if request.Password == "" {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Password is required",
		})

		return
	}

	var user User

	filter := bson.M{
		"username": request.Username,
	}

	err := h.users.FindOne(r.Context(), filter).Decode(&user)

	if errors.Is(err, mongo.ErrNoDocuments) {
		writeJSON(w, http.StatusNotFound, Response{
			Success: false,
			Message: "Invalid username or password",
		})

		return
	}

	if err != nil {
		log.Println(err)

		return
	}

	isVerify, err := verifyPassword(request.Password, user.PasswordHash)

	if err != nil {
		log.Println(err)

		return
	}

	if !isVerify {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Invalid username or password",
		})

		return
	}

	token, err := generateToken()

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "Internal server error",
		})

		return
	}

	now := time.Now()

	session := Session{
		ID: hashToken(token),
		UserID: user.ID,
		CreatedAt: now,
		ExpiresAt: now.Add(sessionTTL),
	}

	_, err = h.sessions.InsertOne(r.Context(), session)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "Internal server error",
		})

		return
	}

	http.SetCookie(w, &http.Cookie{
		Name: "session_id",
		Value: token,
		Path: "/",
		HttpOnly: true,
		Secure: false,
		SameSite: http.SameSiteLaxMode,
		MaxAge: int(sessionTTL.Seconds()),
	})

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Login successful",
	})
}

func (h *Handler) logoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")

	if err == nil {
		filter := bson.M{
			"_id": hashToken(cookie.Value),
		}

		_, err = h.sessions.DeleteOne(r.Context(), filter)

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Response{
				Success: false,
				Message: "Internal server error",
			})

			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name: "session_id",
		Value: "",
		Path: "/",
		HttpOnly: true,
		Secure: false,
		SameSite: http.SameSiteLaxMode,
		MaxAge: -1,
	})

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Logout successful",
	})
}