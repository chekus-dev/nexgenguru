package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEmbeddedStaticAssetsAreServedFromTheBundle(t *testing.T) {
	handler := http.FileServer(http.FS(appAssets))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/static/app.min.css", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("embedded static asset status = %d, want %d", response.Code, http.StatusOK)
	}
	if response.Body.Len() == 0 {
		t.Fatal("embedded static asset response was empty")
	}
}

func TestPortfolioTemplatePNGIsServed(t *testing.T) {
	handler := http.FileServer(http.FS(appAssets))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/static/graphic-design-portfolio-template.png", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("portfolio template PNG status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "image/png" {
		t.Fatalf("portfolio template PNG content type = %q, want %q", contentType, "image/png")
	}
	if response.Body.Len() == 0 {
		t.Fatal("portfolio template PNG response was empty")
	}
}
