// Package handlers reads requests and returns pages.
package handlers

import (
	"bytes"
	"html/template"
	"io/fs"
	"log"
	"net/http"
)

const appName = "SkillPeddle"

// PageData holds the values a template can show.
type PageData struct {
	AppName string
	Title   string
}

// Handler holds the pages that are ready to be shown.
type Handler struct {
	homePage     *template.Template
	notFoundPage *template.Template
}

// New loads the pages and connects each address to its handler.
func New(files fs.FS) (http.Handler, error) {
	homePage, err := loadPage(files, "home.html")
	if err != nil {
		return nil, err
	}

	notFoundPage, err := loadPage(files, "not_found.html")
	if err != nil {
		return nil, err
	}

	h := Handler{homePage: homePage, notFoundPage: notFoundPage}

	router := http.NewServeMux()
	router.HandleFunc("GET /{$}", h.home) // {$} matches only the home page address
	router.HandleFunc("GET /health", h.health)
	router.Handle("GET /static/style.css", http.FileServerFS(files))
	router.HandleFunc("/", h.notFound) // every other address
	return router, nil
}

// loadPage joins the shared layout with one page.
func loadPage(files fs.FS, name string) (*template.Template, error) {
	return template.ParseFS(files, "templates/layout.html", "templates/"+name)
}

func (h Handler) home(w http.ResponseWriter, r *http.Request) {
	showPage(w, h.homePage, http.StatusOK, "Learn a skill in the time you have")
}

func (h Handler) notFound(w http.ResponseWriter, r *http.Request) {
	showPage(w, h.notFoundPage, http.StatusNotFound, "Page not found")
}

func (h Handler) health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

// showPage fills in a page and sends it to the browser.
func showPage(w http.ResponseWriter, page *template.Template, status int, title string) {
	data := PageData{AppName: appName, Title: title}

	// Build the whole page first, so an error never sends half a page.
	var html bytes.Buffer
	err := page.ExecuteTemplate(&html, "layout", data)
	if err != nil {
		log.Println("could not build page:", err)
		http.Error(w, "Something went wrong. Please try again.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	w.Write(html.Bytes())
}
