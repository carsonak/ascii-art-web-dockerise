package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ascii-art-web-dockerise/handlers"
	"ascii-art-web-dockerise/middleware"
)

func main() {
	enableLogging := flag.Bool("log", true, "Enable request logging")
	colorLogging := flag.Bool("color", true, "Enable coloured logging output")
	port := flag.Int("port", 8080, "Port to run the server on")

	flag.Parse()

	addr := fmt.Sprintf(":%d", *port)

	log.Println("Starting Ascii art web server")
	log.Printf("Logging enabled: %v, Colours enabled: %v\n", *enableLogging, *colorLogging)
	log.Printf("Listening on http://localhost%s\n", addr)

	// Create a new router
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/ascii-art", handlers.AsciiHandler)
	// Serve CSS
	fs := http.FileServer(http.Dir("templates"))
	mux.Handle("/templates/", http.StripPrefix("/templates/", fs))

	// Wrap the multiplexer with the logging middleware
	loggedRouter := middleware.LoggingMiddleware(mux, middleware.Config{EnableLogging: *enableLogging, ColorLogging: *colorLogging})

	server := &http.Server{Addr: addr, Handler: loggedRouter}

	// Start the server in a separate goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Could not listen on %s: %v\n", addr, err)
		}
	}()

	// Channel to listen for interrupt or terminate signals from the OS
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	// Block until a signal is received
	<-stop
	log.Println("Shutting down server...")

	// Create a context with a timeout to allow active requests to complete
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
