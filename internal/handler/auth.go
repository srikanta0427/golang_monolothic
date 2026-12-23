package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"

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
	db *sql.DB
}

// NewUserHandler creates a new instance of userHandler with the provided database connection.
// It returns a pointer to the newly created userHandler.
// NewUserHandler creates a new instance of userHandler with the provided database connection.
func NewUserHandler(db *sql.DB) *userHandler {
	return &userHandler{
		db: db,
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
		"email": userRes.Email,
		"message": "User created successfully",
	})
}
