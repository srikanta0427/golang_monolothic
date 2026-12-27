package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"

	// "log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/srikanta0427/listing_app/internal/config"
	httpx "github.com/srikanta0427/listing_app/internal/htttpx"

	// "golang.org/x/crypto"
	"golang.org/x/crypto/bcrypt"
)

type user struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// userHandler struct holds a reference to the database connection.
// It is used to handle user-related HTTP requests.
// userHandler struct holds a reference to the database connection.
type userHandler struct {
	db  *sql.DB
	cfg config.Config
}

// NewUserHandler creates a new instance of userHandler with the provided database connection.
// It returns a pointer to the newly created userHandler.
// NewUserHandler creates a new instance of userHandler with the provided database connection.
func NewUserHandler(db *sql.DB, cfg config.Config) *userHandler {
	return &userHandler{
		db:  db,
		cfg: cfg,
	}
}

// Signup handles user registration requests.
func (uh userHandler) Signup(w http.ResponseWriter, r *http.Request) {
	// Implement the signup logic here

	ctx := r.Context()
	id := ctx.Value("requestCTXId").(string)

	var userReq UserSignUp
	if err := json.NewDecoder(r.Body).Decode(&userReq); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid request payload", "err")
		return
	}
	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userReq.Password), 10)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Failed to hash password", "err")
		return
	}

	if err := userReq.Validate(); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error(), "err")
		return
	}

	// Insert the user into the database
	query := `INSERT INTO users (id, name, email, password) VALUES ($1, $2, $3,$4) RETURNING id`
	// Variable to hold the returned user ID
	var userRes user
	// Execute the query with the hashed password
	if err := uh.db.QueryRowContext(ctx, query, id, userReq.Name, userReq.Email, hashedPassword).Scan(&userRes.Id, &userRes.Name, &userRes.Email); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Failed to create user", "err")
		// log the error for debugging purposes
		return
	}
	// Respond with the created user ID
	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"email":   userRes.Email,
		"message": "User created successfully",
	})
}

// signin handler user authentication
func (uh userHandler) Signin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = ctx.Value("requestCTXId").(string)

	// Decode the request body into a UserSignin struct
	var userSignin UserSignin
	if err := json.NewDecoder(r.Body).Decode(&userSignin); err != nil {
		httpx.Error(w, http.StatusBadRequest, "input invalid", "err")
		return
	}
	// Validate the input fields
	if err := userSignin.Validate(); err != nil {
		httpx.Error(w, http.StatusBadRequest, "input invalid", "err")
		return
	}

	var userRes user
	// Query the database for the user with the provided email
	const query = `SELECT id, email, password FROM users WHERE email = $1`
	err := uh.db.QueryRowContext(ctx, query, userSignin.Email).Scan(
		&userRes.Id,
		&userRes.Email,
		&userRes.Password)
	if err != nil {
		// Check if the error is due to no rows being returned
		if errors.Is(err, sql.ErrNoRows) {
			httpx.Error(w, http.StatusUnauthorized, "Invalid credentials", "err")
			return
		}
		slog.Error("Failed to scan user data", "err", err)
		// Handle other potential errors
		httpx.Error(w, http.StatusInternalServerError, "Failed to scan user data", "err")
		return
	}
	// Scan the result into a user struct
	// Create a variable to hold the user data
	// var userRes user

	// Compare the provided password with the hashed password from the database
	if err := bcrypt.CompareHashAndPassword([]byte(userRes.Password), []byte(userSignin.Password)); err != nil {
		httpx.Error(w, http.StatusUnauthorized, "Invalid credentials", "err")
		return
	}

	// jwt
	claims := jwt.RegisteredClaims{
		Subject:   userRes.Id,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // Token expires in 24 hours
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	// 
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(uh.cfg.JwtSecret))
	if err != nil {
		slog.Error("err",err.Error())
		httpx.Error(w, http.StatusInternalServerError, "Failed to generate token", "err")
		return
	}

	// Respond with the generated token
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Authorization",tokenString)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(SinginResponse{
		Token:     tokenString,
		ExpiresAt: int64(claims.ExpiresAt.Unix()),
	})
}
