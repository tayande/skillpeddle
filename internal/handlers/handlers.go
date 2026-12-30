// Package handlers reads requests and returns pages.
package handlers

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
)

// appName is the name shown on every page.
const appName = "SkillPeddle"

// pageData holds the values a page can show.
type pageData struct {
	AppName string
	Title   string
}

// Handler holds what the pages need to answer requests.
type Handler struct {
	pages map[string]*template.Template
}

// New loads the templates and returns the router for the whole site.
func New(files fs.FS) (http.Handler, error) {
	h := &Handler{pages: make(map[string]*template.Template)}

	for _, name := range []string{"home", "not_found"} {
		page, err := template.ParseFS(files, "templates/layout.html", "templates/"+name+".html")
		if err != nil {
			return nil, fmt.Errorf("load page %q: %w", name, err)
		}
		h.pages[name] = page
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.home)
	mux.HandleFunc("GET /health", h.health)
	mux.Handle("GET /static/style.css", http.FileServerFS(files))
	mux.HandleFunc("/", h.notFound)
	return mux, nil
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	h.render(w, http.StatusOK, "home", "Learn a skill in the time you have")
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}

func (h *Handler) notFound(w http.ResponseWriter, r *http.Request) {
	h.render(w, http.StatusNotFound, "not_found", "Page not found")
}

// render builds the full page first, so an error never sends half a page.
func (h *Handler) render(w http.ResponseWriter, status int, name, title string) {
	var page bytes.Buffer
	data := pageData{AppName: appName, Title: title}

	if err := h.pages[name].ExecuteTemplate(&page, "layout", data); err != nil {
		log.Printf("render page %q: %v", name, err)
		http.Error(w, "Something went wrong. Please try again.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	page.WriteTo(w)
}
