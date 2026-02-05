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