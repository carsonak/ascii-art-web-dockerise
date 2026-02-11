package main

import (
	"flag"
	"log"
	"net/http"

	"ascii-art-web-dockerise/handlers"
	"ascii-art-web-dockerise/middleware"
)

func main() {
	// Define command-line flags for logging configuration
	enableLogging := flag.Bool("log", true, "Enable request logging")
	colorLogging := flag.Bool("color", true, "Enable coloured logging output")
	flag.Parse()

	log.Println("Starting Ascii art web server")
	log.Printf("Logging enabled: %v, Colours enabled: %v\n", *enableLogging, *colorLogging)
	log.Println("Open browser and go to: http://localhost:8080")

	// Create a new ServeMux (router)
	mux := http.NewServeMux()

	// Setup Routes using the handlers package
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/ascii-art", handlers.AsciiHandler)

	// Serve CSS
	fs := http.FileServer(http.Dir("templates"))
	mux.Handle("/templates/", http.StripPrefix("/templates/", fs))

	// Configure middleware
	config := middleware.Config{
		EnableLogging: *enableLogging,
		ColorLogging:  *colorLogging,
	}

	// Wrap the mux with the logging middleware
	loggedRouter := middleware.LoggingMiddleware(mux, config)

	// Start the server
	log.Fatal(http.ListenAndServe(":8080", loggedRouter))
}
