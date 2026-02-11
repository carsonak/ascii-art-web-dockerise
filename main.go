package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"ascii-art-web-dockerise/ascii"
)

// responseWriter is a custom wrapper to capture the HTTP status code
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func main() {
	log.Println("Starting Ascii art web server")
	log.Println("Open browser and go to: http://localhost:8080")

	setupRoutes()

	// Wrap the default router (nil) with our logging middleware
	log.Fatal(http.ListenAndServe(":8080", loggingMiddleware(http.DefaultServeMux)))
}

// Wraps an http.Handler to log request details
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap ResponseWriter to capture the status code
		wrappedWriter := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(wrappedWriter, r)

		log.Printf("%s %s %d %v", r.Method, r.URL.Path, wrappedWriter.status, time.Since(start))
	})
}

// Setup handlers for the URLs
func setupRoutes() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiHandler)

	// Serve CSS
	fs := http.FileServer(http.Dir("templates"))
	http.Handle("/templates/", http.StripPrefix("/templates/", fs))
}

// Handle root URL "/"
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		renderError(w, "Page not found", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		// Log the actual error for the developer
		log.Printf("Error parsing template: %v", err)
		renderError(w, "Template not found", http.StatusNotFound)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		log.Printf("Error executing template: %v", err)
		renderError(w, "Internal server error", http.StatusInternalServerError)
	}
}

func validateText(text string) (index int, r rune) {
	for index, r = range text {
		if r == '\n' {
			continue
		}

		if r < 32 || r > 126 {
			return
		}
	}

	return 0, 0
}

// Handle request to generate ascii art
func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, "Please use the form to submit", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/ascii-art" {
		renderError(w, "Page not found", http.StatusNotFound)
		return
	}
	err := r.ParseForm()
	if err != nil {
		renderError(w, "Bad request: Could not parse form data", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	// Standardize line endings
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	banner := r.FormValue("banner")

	if text == "" {
		renderError(w, "Please enter some text", http.StatusBadRequest)
		return
	}

	if banner == "" {
		renderError(w, "Please select a banner style", http.StatusBadRequest)
		return
	}

	// NOTE: Check if index is 0 but verify logic; assuming index 0 failure is caught
	if i, char := validateText(text); i != 0 || (i == 0 && (char < 32 || char > 126) && char != '\n') {
		renderError(w,
			fmt.Sprintf("Invalid character at position %d: '%c'", i+1, char),
			http.StatusBadRequest,
		)
		return
	}

	asciiArt, err := ascii.GenerateAsciiArt(text, "banners/"+banner+".txt")
	if err != nil {
		// Log the internal error
		log.Printf("Generation error: %v", err)
		renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Printf("Error parsing template: %v", err)
		renderError(w, "error:", http.StatusInternalServerError)
		return
	}

	data := map[string]string{"Art": asciiArt}

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing template: %v", err)
		renderError(w, "Internal server error", http.StatusInternalServerError)
	}
}

func renderError(w http.ResponseWriter, message string, status int) {
	// Log the error to the console so you can debug it
	log.Printf("Returning Error: %d - %s", status, message)

	w.WriteHeader(status)

	data := map[string]string{
		"Message": message,
		"Status":  fmt.Sprint(status),
	}

	tmpl, err := template.ParseFiles("templates/Error.html")
	if err != nil {
		// If the error template fails, fallback to plain text
		log.Printf("Error template missing: %v", err)
		http.Error(w, message, status)
		return
	}

	tmpl.Execute(w, data)
}
