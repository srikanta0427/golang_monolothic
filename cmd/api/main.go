package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	// Import internal application packages
	"github.com/srikanta0427/listing_app/internal/config"
	"github.com/srikanta0427/listing_app/internal/db"
	"github.com/srikanta0427/listing_app/internal/handler"
	"github.com/srikanta0427/listing_app/internal/middleware"
)

// main is the entry point of the application.
func main() {

	// Print a startup message to the console.
	fmt.Println("Start")

	// Load application configuration (database URL, port, etc.).
	// MustLoadConfig() will stop the application if configuration is invalid.
	cfg := config.MustLoadConfig()

	// Establish a connection to the database using the configured URL.
	db, err := db.Connect(cfg.DatabaseURL)

	// Check whether the database connection was successful.
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Create a JSON logger that writes logs to standard output.
	// AddSource includes the file name and line number in log entries.
	// LevelDebug enables debug-level logs and all higher severity levels.
	log_handlers := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
	})

	// Create a logger using the JSON handler.
	logger := slog.New(log_handlers)

	// Set this logger as the default logger for the application.
	slog.SetDefault(logger)

	// Create a new HTTP request multiplexer.
	// It routes incoming HTTP requests to their registered handlers.
	mux := http.NewServeMux()

	// Create a listing handler and pass the database connection to it.
	lh := handler.NewListingHandler(db)
	// Create a user handler and pass the database connection to it.
	userHandler := handler.NewUserHandler(db, cfg)


	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.DeleteList)
	mux.HandleFunc("POST /listings", lh.Create)
	mux.HandleFunc("POST /signup", userHandler.Signup)

	mux.HandleFunc("POST /signin", userHandler.Signin)

	handlers := middleware.RequestId(mux)

	// Configure the HTTP server.
	server := &http.Server{
		// Set the server port from the application configuration.
		Addr: ":" + cfg.Port,

		// Attach the request multiplexer to the HTTP server.
		Handler: handlers,

		// Maximum time allowed to read an incoming request.
		ReadTimeout: time.Second * 10,

		// Maximum time allowed to write a response.
		WriteTimeout: time.Second * 10,

		// Maximum time to wait for the next request on an idle connection.
		IdleTimeout: time.Second * 30,
	}

	// Print the port on which the server is configured to run.
	fmt.Println("Server is running on port", cfg.Port)

	// Start the HTTP server and listen for incoming requests.
	// ListenAndServe blocks until the server stops or encounters an error.
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
