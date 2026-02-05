package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"

	"learn.zone01kisumu.ke/git/aochuka/ascii-art/ascii"
)

var tmpl *template.Template

func main() {
    var err error
    tmpl, err = template.ParseFiles("templates/index.html")
    if err != nil {
        fmt.Println("Error parsing template:", err)
        os.Exit(1)
    }

    input := ""
    banner := ""

    // -- INPUT FROM THE CLI
    if len(os.Args) > 1 {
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

        for _, line := range art {
            fmt.Println(line)
        }
        return
    }

    // -- INPUT FROM THE WEB
    runWeb()
}

func runWeb() {
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/ascii-art", asciiArtHandler)

    fmt.Println("Server starting at http://localhost:8080")
    err := http.ListenAndServe(":8080", nil)
    if err != nil {
        fmt.Println("Error starting server:", err)
        os.Exit(1)
    }
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	if tmpl == nil {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	err := tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
	}
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "400 Bad Request", http.StatusBadRequest)
        return
    }

    if tmpl == nil {
        http.Error(w, "404 Not Found", http.StatusNotFound)
        return
    }

    text := r.FormValue("text")
    text = strings.ReplaceAll(text, "\r\n", "\n")
    banner := r.FormValue("banner")

    if text == "" {
        http.Error(w, "400 Bad Request", http.StatusBadRequest)
        return
    }

    result, err := ascii.Generate(text, banner)
    if err != nil {
        http.Error(w, "404 Not Found", http.StatusNotFound)
        return
    }

    resultStr := ""
    for _, line := range result {
        htmlLine := strings.ReplaceAll(line, " ", "&nbsp;")
        resultStr += htmlLine + "<br>"
    }

    w.WriteHeader(http.StatusOK)
    err = tmpl.Execute(w, map[string]any{
        "Result": template.HTML(resultStr),
    })
    if err != nil {
        http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
    }
}
