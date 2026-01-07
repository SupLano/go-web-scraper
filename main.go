package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	// "bytes"
	"github.com/Suplano/go-web-scraper/internal/db"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"

	_ "github.com/lib/pq"
)

type apiConfig struct {
	DB *db.Queries
}

func main() {
	help := flag.Bool("help", false, "Display help message")
	flag.Parse()

	if *help {
		fmt.Println("Go Web Scraper - A RSS feed aggregator server")
		fmt.Println("\nUsage:")
		fmt.Println("  go run . [flags]")
		fmt.Println("\nFlags:")
		fmt.Println("  -help    Display this help message")
		fmt.Println("\nEnvironment Variables:")
		fmt.Println("  PORT          Port to run the server on (default: 8080)")
		fmt.Println("  DATABASE_URL  PostgreSQL connection string (required)")
		fmt.Println("\nAPI Endpoints (v1):")
		fmt.Println("  GET    /v1/health                  - Health check")
		fmt.Println("  POST   /v1/users                   - Create a user")
		fmt.Println("  GET    /v1/users                   - Get user by API key (Auth required)")
		fmt.Println("  POST   /v1/feeds                   - Create a feed (Auth required)")
		fmt.Println("  GET    /v1/feeds                   - Get all feeds")
		fmt.Println("  POST   /v1/feeds_follows           - Follow a feed (Auth required)")
		fmt.Println("  GET    /v1/feeds_follows           - Get followed feeds (Auth required)")
		fmt.Println("  DELETE /v1/feeds_follows/{feed_id} - Unfollow a feed (Auth required)")
		fmt.Println("  GET    /v1/posts                   - Get posts for user (Auth required)")
		os.Exit(0)
	}

	fmt.Println("Hello, World!")
	
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Server is running on port", port)

	// Set up database connection first
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		fmt.Println("DB_URL environment variable is not set")
		os.Exit(1)
	}

	connection, error := sql.Open("postgres", dbUrl)
	if error != nil {
		fmt.Println("Error connecting to database", error)
		log.Fatal("Error connecting to database")
	}

	queries := db.New(connection)


	apiCfg := &apiConfig{
		DB: queries,
	}

	go StartScraping(apiCfg.DB, 15, time.Duration(10*time.Second))

	// Now set up the router with access to apiCfg
	router := chi.NewRouter()

	// Apply middlewares
	router.Use(middleware.RequestID)                 // Adds request ID to each request
	router.Use(middleware.RealIP)                    // Sets client IP from X-Forwarded-For or X-Real-IP
	router.Use(middleware.Logger)                    // Logs HTTP requests
	router.Use(middleware.Recoverer)                 // Recovers from panics and returns 500
	router.Use(middleware.Timeout(60 * time.Second)) // Sets request timeout
	router.Use(middleware.Compress(5))               // Compresses responses (gzip)

	// CORS middleware
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	}))
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, World!")
	})

	// Set up v1 API routes
	router.Route("/v1", func(r chi.Router) {
		setupV1Routes(r, apiCfg)
	}) 

	

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  10 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil {
		fmt.Println("Error starting server:", err)
		os.Exit(1)
	}
}

func setupV1Routes(r chi.Router, apiCfg *apiConfig) {
	// Health check endpoint
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		respondWithJSON(w, http.StatusOK, map[string]string{
			"status":  "ok",
			"version": "v1",
		})
	})

	// User creation endpoint
	r.Post("/users", apiCfg.handleCreateUser)
	r.Get("/users", apiCfg.MiddlewareAuth(apiCfg.handleGetUserByApiKey))

	// Example: Scrape endpoint (you can add more routes here)
	r.Post("/scrape", func(w http.ResponseWriter, r *http.Request) {
		respondWithJSON(w, http.StatusOK, map[string]string{
			"message": "Scrape endpoint - implement your scraper logic here",
		})
	})
	
	r.Post("/feeds", apiCfg.MiddlewareAuth(apiCfg.handleCreateFeed))
	r.Get("/feeds", apiCfg.getFeeds)

	r.Post("/feeds_follows", apiCfg.MiddlewareAuth(apiCfg.handleCreateFeedFollows))	
	r.Get("/feeds_follows", apiCfg.MiddlewareAuth(apiCfg.getFeedFollows))
	r.Delete("/feeds_follows/{feed_id}", apiCfg.MiddlewareAuth(apiCfg.deleteFeedFollow))

	r.Get("/posts", apiCfg.MiddlewareAuth(apiCfg.handleGetPostsForUser))	
}
