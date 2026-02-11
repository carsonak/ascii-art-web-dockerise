package handlers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"

	"ascii-art-web-dockerise/ascii"
)

// Handle root URL "/"
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		RenderError(w, "Page not found", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("../templates/index.html")
	if err != nil {
		log.Printf("Error parsing template: %v", err)
		RenderError(w, "Template not found", http.StatusNotFound)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		log.Printf("Error executing template: %v", err)
		RenderError(w, "Internal server error", http.StatusInternalServerError)
	}
}

// Handle request to generate ascii art
func AsciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		RenderError(w, "Please use the form to submit", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/ascii-art" {
		RenderError(w, "Page not found", http.StatusNotFound)
		return
	}
	err := r.ParseForm()
	if err != nil {
		RenderError(w, "Bad request: Could not parse form data", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	// Standardize line endings
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	banner := r.FormValue("banner")

	if text == "" {
		RenderError(w, "Please enter some text", http.StatusBadRequest)
		return
	}

	if banner == "" {
		RenderError(w, "Please select a banner style", http.StatusBadRequest)
		return
	}

	if i, char := validateText(text); i != 0 || char != 0 {
		RenderError(w,
			fmt.Sprintf("Invalid character at position %d: '%c'", i+1, char),
			http.StatusBadRequest,
		)
		return
	}

	asciiArt, err := ascii.GenerateAsciiArt(text, "../banners/"+banner+".txt")
	if err != nil {
		log.Printf("Generation error: %v", err)
		RenderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("../templates/index.html")
	if err != nil {
		log.Printf("Error parsing template: %v", err)
		RenderError(w, "error:", http.StatusInternalServerError)
		return
	}

	data := map[string]string{"Art": asciiArt}

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing template: %v", err)
		RenderError(w, "Internal server error", http.StatusInternalServerError)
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

func RenderError(w http.ResponseWriter, message string, status int) {
	log.Printf("Returning Error: %d - %s", status, message)

	w.WriteHeader(status)

	data := map[string]string{
		"Message": message,
		"Status":  fmt.Sprint(status),
	}

	tmpl, err := template.ParseFiles("../templates/Error.html")
	if err != nil {
		log.Printf("Error template missing: %v", err)
		http.Error(w, message, status)
		return
	}

	tmpl.Execute(w, data)
}
