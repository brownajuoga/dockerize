package main

import (
	"learn.zone01kisumu.ke/git/aochuka/ascii-art/ascii"
	"fmt"
	"os"
	"net/http"
	"html/template"
	"strings"
)

var tmpl *template.Template
func main() {
	// Load HTML template
	var err error
	tmpl, err = template.ParseFiles("templates/index.html")
	if err != nil {
		fmt.Println("Error loading template:", err)
		os.Exit(1)
	}

	input := ""
	banner := ""

	//--INPUT FROM THE CLI
	if len(os.Args) > 1{
	// Validate arguments
	if len(os.Args) != 3 {
		fmt.Println("Usage: ./ascii-art 'text' banner")
		os.Exit(1)
	}

	input = os.Args[1]
	banner = os.Args[2]

	art, err := ascii.Generate(input, banner)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	// Print each line of the generated ASCII art
	for _, line := range art {
		fmt.Println(line)
	}
	return
}


	//--INPUT FROM THE WEB
	runWeb()
	
}


func runWeb() {
	// Setup HTTP handlers
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/generate", generateHandler)

	// Start server
	fmt.Println("Server starting at http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
		os.Exit(1)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl.Execute(w, nil)
}

func generateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	text = strings.ReplaceAll(text, "\r\n", "\n") // Handle Windows line endings
	banner := r.FormValue("banner")

	if text == "" {//400
		tmpl.Execute(w, map[string]interface{}{"Error": "Text cannot be empty"})
		return
	}

	result, err := ascii.Generate(text, banner)
	if err != nil {
		tmpl.Execute(w, map[string]interface{}{"Error": err.Error()})
		return
	}

	// Convert to HTML-friendly format
	resultStr := ""
	for _, line := range result {
		// Replace spaces with &nbsp; for HTML display
		htmlLine := strings.ReplaceAll(line, " ", "&nbsp;")
		resultStr += htmlLine + "<br>"
	}

	tmpl.Execute(w, map[string]interface{}{"Result": template.HTML(resultStr)})
}






