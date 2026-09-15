package main

import (
	"bytes"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"ascii-art-web/functions"
)

const maxInputLength = 50

type pageData struct {
	Text   string
	Banner string
	Result string
	Error  string
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		renderError(w, http.StatusNotFound, "Page not found.")
		return
	}
	if r.Method != http.MethodGet {
		renderError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	renderPage(w, http.StatusOK, pageData{Banner: "standard"})
}

func handleAsciiArt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	if err := r.ParseForm(); err != nil {
		renderError(w, http.StatusBadRequest, "Could not parse form.")
		return
	}

	text := strings.ReplaceAll(r.FormValue("text"), "\r\n", "\n")

	data := pageData{
		Text:   text,
		Banner: r.FormValue("banner"),
	}

	switch {
	case data.Text == "":
		data.Error = "Please enter some text."
		renderPage(w, http.StatusBadRequest, data)
		return
	case len(data.Text) > maxInputLength:
		data.Error = "Too many characters: maximum is 50."
		renderPage(w, http.StatusBadRequest, data)
		return
	}

	lines, ok := functions.Banners[data.Banner]
	if !ok {
		data.Error = "Unknown banner: " + data.Banner
		renderPage(w, http.StatusNotFound, data)
		return
	}

	out, err := functions.Render(data.Text, lines)
	if err != nil {
		if strings.Contains(err.Error(), "unsupported character") {
			data.Error = err.Error()
			renderPage(w, http.StatusBadRequest, data)
			return
		}
		data.Error = "Internal error while rendering."
		renderPage(w, http.StatusInternalServerError, data)
		return
	}

	data.Result = out
	renderPage(w, http.StatusOK, data)
}

func handleStyle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}

	name := path.Clean("/" + strings.TrimPrefix(r.URL.Path, "/style/"))
	file := filepath.Join("style", filepath.FromSlash(name))

	info, err := os.Stat(file)
	if err != nil || info.IsDir() || r.Header.Get("Sec-Fetch-Dest") != "style" {
		renderError(w, http.StatusNotFound, "Page not found.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Sec-Fetch-Dest")
	http.ServeFile(w, r, file)
}

func renderError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	errorTmpl.Execute(w, struct {
		Code    int
		Message string
	}{status, message})
}

func renderPage(w http.ResponseWriter, status int, data pageData) {
	var buf bytes.Buffer

	if err := tmpl.Execute(&buf, data); err != nil {
		log.Printf("template execute error: %v", err)
		renderError(w, http.StatusInternalServerError, "500 internal server error")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}
