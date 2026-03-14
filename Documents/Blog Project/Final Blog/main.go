package main

import (
	"blog-api/database"
	"blog-api/handlers"
	"blog-api/middleware"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	database.Connect()
	database.Migrate()

	r := chi.NewRouter()

	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	
	// CORS middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-CSRF-Token")
			
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	})

	// API routes
	authHandler := handlers.NewAuthHandler()
	blogHandler := handlers.NewBlogHandler()
	
	r.Route("/api", func(r chi.Router) {
		r.Post("/signup", authHandler.SignUp)
		r.Post("/signin", authHandler.SignIn)
		r.Get("/blogs", blogHandler.GetBlogs)
		
		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware)
			r.Post("/blogs", blogHandler.CreateBlog)
			r.Get("/my-blogs", blogHandler.GetMyBlogs)
			r.Delete("/blogs/{id}", blogHandler.DeleteBlog)
		})
	})

	// Serve static files from frontend directory
	workDir, _ := os.Getwd()
	frontendDir := filepath.Join(workDir, "frontend")
	
	// Serve static files
	fs := http.FileServer(http.Dir(frontendDir))
	r.Handle("/frontend/*", http.StripPrefix("/frontend/", fs))
	
	// Handle root route - serve index.html
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(frontendDir, "index.html"))
	})

	// Handle any other routes by serving index.html (for SPA)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(frontendDir, "index.html"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("Frontend available at http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
