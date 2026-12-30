package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPages(t *testing.T) {
	site, err := New(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantText   string
	}{
		{"home page", "/", http.StatusOK, "Learn a skill in the time you have."},
		{"health check", "/health", http.StatusOK, "ok"},
		{"stylesheet", "/static/style.css", http.StatusOK, "--brand"},
		{"unknown page", "/missing", http.StatusNotFound, "We could not find that page"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			site.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))

			if response.Code != test.wantStatus {
				t.Errorf("got status %d, want %d", response.Code, test.wantStatus)
			}
			if !strings.Contains(response.Body.String(), test.wantText) {
				t.Errorf("response does not contain %q", test.wantText)
			}
		})
	}
}
