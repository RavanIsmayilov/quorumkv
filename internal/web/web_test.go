package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	built := handler(fstest.MapFS{
		"index.html":    {Data: []byte("page")},
		"favicon.svg":   {Data: []byte("icon")},
		"assets/app.js": {Data: []byte("script")},
	})
	for path, want := range map[string]struct {
		code int
		body string
	}{
		"/":              {http.StatusOK, "page"},
		"/tokens":        {http.StatusOK, "page"},
		"/favicon.svg":   {http.StatusOK, "icon"},
		"/assets/app.js": {http.StatusOK, "script"},
		"/assets/old.js": {http.StatusNotFound, "404 page not found\n"},
	} {
		response := httptest.NewRecorder()
		built.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != want.code || response.Body.String() != want.body {
			t.Errorf("%s answered %d %q", path, response.Code, response.Body.String())
		}
	}
	empty := httptest.NewRecorder()
	handler(fstest.MapFS{}).ServeHTTP(empty, httptest.NewRequest(http.MethodGet, "/", nil))
	if empty.Code != http.StatusNotFound {
		t.Errorf("a build without the page answered %d", empty.Code)
	}
}
