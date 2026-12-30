package handlers

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHomePage(t *testing.T) {
	response := visit(t, "/")
	checkResponse(t, response, 200, "Learn a skill in the time you have.")
}

func TestHealthCheck(t *testing.T) {
	response := visit(t, "/health")
	checkResponse(t, response, 200, "ok")
}

func TestStylesheet(t *testing.T) {
	response := visit(t, "/static/style.css")
	checkResponse(t, response, 200, "--brand")
}

func TestUnknownPage(t *testing.T) {
	response := visit(t, "/missing")
	checkResponse(t, response, 404, "We could not find that page")
}

// visit opens an address on the site and returns the response.
func visit(t *testing.T, address string) *httptest.ResponseRecorder {
	projectFolder := os.DirFS("../..")
	site, err := New(projectFolder)
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest("GET", address, nil)
	response := httptest.NewRecorder()
	site.ServeHTTP(response, request)
	return response
}

// checkResponse fails the test if the status or text is wrong.
func checkResponse(t *testing.T, response *httptest.ResponseRecorder, status int, text string) {
	if response.Code != status {
		t.Errorf("got status %d, want %d", response.Code, status)
	}
	if !strings.Contains(response.Body.String(), text) {
		t.Errorf("response does not contain %q", text)
	}
}
