package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"

	"learn.zone01kisumu.ke/git/aochuka/ascii-art/ascii"
)

// TemplateData holds data to pass to the HTML template
type TemplateData struct {
	Art []string
	Err string
}

func main() {
	// Parse the HTML template
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		// 500 Internal Server Error if template cannot be loaded
		log.Fatal("Failed to parse template:", err)
	}

	// GET / → display main page
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := TemplateData{}
		if err := tmpl.Execute(w, data); err != nil {
			// 500 Internal Server Error if template execution fails
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}
		// 200 OK is implicit if no error
	})

	// POST /ascii-art → generate ASCII art
	http.HandleFunc("/ascii-art", func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST
		if r.Method != http.MethodPost {
			// 400 Bad Request (could also use 405, but rules say 400 for incorrect request)
			http.Error(w, "Invalid request method", http.StatusBadRequest)
			return
		}

		// Read form values
		text := r.FormValue("text")
		banner := r.FormValue("banner")

		// Validate input
		if text == "" || banner == "" {
			// 400 Bad Request if required fields are missing
			http.Error(w, "Text and banner must be provided", http.StatusBadRequest)
			return
		}

		// Generate ASCII art using the module function
		art, err := ascii.Generate(text, banner)
		if err != nil {
			// 404 Not Found if the banner file is missing
			if strings.Contains(err.Error(), "failed to read banner file") {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			// 400 Bad Request if banner type is invalid
			if strings.Contains(err.Error(), "invalid banner type") {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			// 500 Internal Server Error for any other unexpected errors
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Render template with ASCII art result
		data := TemplateData{Art: art}
		if err := tmpl.Execute(w, data); err != nil {
			// 500 Internal Server Error if template execution fails
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}

		// 200 OK is implicit if template executes successfully
	})

	log.Println("ASCII Art Web server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
