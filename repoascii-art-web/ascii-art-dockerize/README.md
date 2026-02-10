# Description

## ASCII Art Web

ASCII Art Web is a simple web application built in Go, powered by a private module (ascii-art). It allows users to generate ASCII art from text input directly in their browser or via the command line.

***Features***

***Web interface***

1.Enter text in a form

2.Select a banner style (radio buttons)

3.Click "Convert to ASCII Art" to generate ASCII art

4.View the result directly on the page

***Command-line interface***

1.Generate ASCII art from terminal using:

  - ./ascii-art "Hello" standard

Multiple banner support

Users can select different styles for the ASCII art (depending on what the ascii-art module provides)

Clean & Minimal Design

Uses Go templates for HTML rendering

Minimalistic backend for easy understanding and extension

***Authors***

Elizabeth Omito

Brown Ajuoga

Amon Ochuka

# ***Usage: how to run***

## ***Prerequisites***

1.Go installed (version 1.24+ recommended)

2.Access to private module: learn.zone01kisumu.ke/git/aochuka/ascii-art

3.Basic knowledge of terminal/command line

***If you have a local clone of the ascii-art module:***

go mod edit, use: replace learn.zone01kisumu.ke/git/aochuka/ascii-art => ../ascii-art

go mod tidy

  - replace… tells Go to use your local folder ../ascii-art instead of fetching from the private repo.

  - go mod tidy updates go.sum and cleans unused dependencies.

  - You can remove the replace line before pushing to production or CI, or leave it harmless if the remote is available.

***Running Locally (On Your Computer)***

1.Clone the repository

  - git clone https://learn.zone01kisumu.ke/git/elomito/ascii-art-web

  - cd ascii-art-web

2.Set the private Go module path

``` go env -w GOPRIVATE=learn.zone01kisumu.ke```

This step is required only once per machine. It tells Go that your module is private and should not use the public proxy.

***Download dependencies***

1.go mod tidy

  - Ensures Go fetches your ascii-art module and any other dependencies.

2.Run the application

``` go run main.go or go run . ```

  - Open your browser

  - http://localhost:8080


You’ll see the main page with the text input, banner selection, and “Convert to ASCII Art” button.

Enter text, choose a banner, click the button → view ASCII art results directly.

  - Run via CLI (optional)

    -./ascii-art "Hello Zone01" standard

Generates ASCII art in your terminal.
 
***Implementation Details / Algorithm***

The ASCII Art Web app combines CLI functionality and HTTP server functionality, leveraging the ascii-art module to generate ASCII art. Below is an overview of the implementation:

1.CLI Flow

  - Check if command-line arguments are provided (os.Args):

  - If arguments exist:

    - Expect exactly two:

    - text → the string to convert

    - banner → the ASCII art style

  - Validate inputs

  - Call ascii.Generate(text, banner) from the private module.

  - Print each line of the generated ASCII art to the terminal.

  - Exit the program after CLI output.

This allows the app to function purely in the terminal without running a web server.

2.Web Server Flow

The web server uses Go’s net/http package and HTML templates (html/template) for dynamic pages.

Steps:

  - Load HTML template (templates/index.html) at startup.

    - If missing → handlers return 404 Not Found.

  - Define HTTP endpoints:

    - GET / → serves the main page.

    - POST /ascii-art → receives form data and returns the ASCII art result.

  - Handle GET /:

    - Verify r.URL.Path == "/" and r.Method == GET.

    - Render template with no data for initial page load.

    - Return 400 or 404 if method/template is invalid.

  - Handle POST /ascii-art:

    - Verify request method is POST.

    - Extract form values:

      - text → string to convert

      - banner → banner style

  - Validate inputs (text cannot be empty)

    - If invalid → return 400 Bad Request

    - Call ascii.Generate(text, banner):

      - If banner doesn’t exist → return 404 Not Found

  - Convert result to HTML-friendly format:

    - Replace spaces with "`&nbsp;`"

    - Add `<br>` after each line
 
    - Render template with Result data

***If template execution fails → return 500 Internal Server Error***

3.ASCII Art Generation Algorithm (Module)

The ascii-art module reads the banner font definition (predefined ASCII patterns).

For each character in the input string:

  - Retrieve corresponding ASCII representation from the banner.

  - Combine characters line by line to produce a multi-line ASCII string slice.

  - Return the result slice to main.go for printing or HTML rendering.

***Quick Test Commands (Trigger HTTP Status Codes)***

You can use curl to test your application and see how it handles different scenarios.

1.200 OK (Success)

  - Home page GET

    - curl -i http://localhost:8080/

  - ASCII art POST

    - curl -i -X POST http://localhost:8080/ascii-art -d "text=Hello&banner=standard"


Returns 200 OK and the ASCII art result.

2.400 Bad Request

  - Triggered by missing input or wrong HTTP method:

  - Wrong method on home page

    - curl -i -X POST http://localhost:8080/

  - Wrong method on /ascii-art

    - curl -i http://localhost:8080/ascii-art

  - Missing text field

    -curl -i -X POST http://localhost:8080/ascii-art -d "banner=standard"

All return 400 Bad Request.

3.404 Not Found

  - Triggered when a resource or route is missing:

  - Invalid route

    - curl -i http://localhost:8080/invalidpath

  - Non-existent banner

    - curl -i -X POST http://localhost:8080/ascii-art -d "text=Hello&banner=nonexistent"


  - Missing template file

    - Temporarily rename templates/index.html:

      - mv templates/index.html templates/index_backup.html
      - curl -i http://localhost:8080/


All return 404 Not Found.

4.500 Internal Server Error

  - To test how the server handles an internal error, a temporary testing hook can be added to the handler.

Add the following check at the beginning of the handler:


if r.URL.Query().Get("fail") == "1" {
    http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
    return
}

Run the server and test it using:

curl -X POST "http://localhost:8080/ascii-art?fail=1"


The server should respond with:

500 Internal Server Error


***Notes***

These commands show how the server responds to different situations.

Useful for testing and validating error handling.

Always restore templates and correct handler code after testing 500 to avoid breaking normal functionality.
