package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEmbeddedStaticAssetsAreServedFromTheBundle(t *testing.T) {
	handler := staticAssetsHandler()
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
	handler := staticAssetsHandler()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/static/graphic-design-portfolio-template.png", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("portfolio template PNG status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "image/png" {
		t.Fatalf("portfolio template PNG content type = %q, want %q", contentType, "image/png")
	}
	if cacheControl := response.Header().Get("Cache-Control"); cacheControl != "public, max-age=86400" {
		t.Errorf("portfolio template PNG Cache-Control = %q, want %q", cacheControl, "public, max-age=86400")
	}
	if response.Body.Len() == 0 {
		t.Fatal("portfolio template PNG response was empty")
	}
}

func TestOptimizedHomepageImageIsServedAsWebP(t *testing.T) {
	handler := staticAssetsHandler()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/static/nigerian-students.webp", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("optimized homepage image status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "image/webp" {
		t.Fatalf("optimized homepage image content type = %q, want %q", contentType, "image/webp")
	}
	if response.Body.Len() == 0 {
		t.Fatal("optimized homepage image response was empty")
	}
}
