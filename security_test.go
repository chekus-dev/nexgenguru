package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSecureBackendSetsSecurityHeadersAndPreventsAdminCSRF(t *testing.T) {
	handler := secureBackend(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	crossOrigin := httptest.NewRequest(http.MethodPost, "http://example.com/admin/testimonials/delete", nil)
	crossOrigin.Header.Set("Origin", "https://attacker.example")
	rejected := httptest.NewRecorder()
	handler.ServeHTTP(rejected, crossOrigin)
	if rejected.Code != http.StatusForbidden {
		t.Fatalf("cross-origin admin POST status = %d, want %d", rejected.Code, http.StatusForbidden)
	}

	missingOrigin := httptest.NewRequest(http.MethodPost, "http://example.com/admin/testimonials/delete", nil)
	missingOriginResponse := httptest.NewRecorder()
	handler.ServeHTTP(missingOriginResponse, missingOrigin)
	if missingOriginResponse.Code != http.StatusForbidden {
		t.Fatalf("admin POST without origin status = %d, want %d", missingOriginResponse.Code, http.StatusForbidden)
	}

	sameOrigin := httptest.NewRequest(http.MethodPost, "http://example.com/admin/testimonials/delete", nil)
	sameOrigin.Header.Set("Origin", "http://example.com")
	accepted := httptest.NewRecorder()
	handler.ServeHTTP(accepted, sameOrigin)
	if accepted.Code != http.StatusNoContent {
		t.Fatalf("same-origin admin POST status = %d, want %d", accepted.Code, http.StatusNoContent)
	}
	if got := accepted.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("admin Cache-Control = %q, want no-store", got)
	}
	if got := accepted.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}

	publicRequest := httptest.NewRequest(http.MethodPost, "http://example.com/contact", nil)
	publicResponse := httptest.NewRecorder()
	handler.ServeHTTP(publicResponse, publicRequest)
	if publicResponse.Code != http.StatusNoContent {
		t.Fatalf("public POST status = %d, want %d", publicResponse.Code, http.StatusNoContent)
	}
}

func TestSecureBackendAllowsOnlySameOriginLegacyLogoutLinks(t *testing.T) {
	handler := secureBackend(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	crossOrigin := httptest.NewRequest(http.MethodGet, "http://example.com/admin/logout", nil)
	crossOrigin.Header.Set("Referer", "https://attacker.example/")
	rejected := httptest.NewRecorder()
	handler.ServeHTTP(rejected, crossOrigin)
	if rejected.Code != http.StatusForbidden {
		t.Fatalf("cross-origin logout status = %d, want %d", rejected.Code, http.StatusForbidden)
	}

	sameOrigin := httptest.NewRequest(http.MethodGet, "http://example.com/admin/logout", nil)
	sameOrigin.Header.Set("Referer", "http://example.com/admin")
	accepted := httptest.NewRecorder()
	handler.ServeHTTP(accepted, sameOrigin)
	if accepted.Code != http.StatusNoContent {
		t.Fatalf("same-origin logout status = %d, want %d", accepted.Code, http.StatusNoContent)
	}
}

func TestSecureBackendRejectsOversizedRequestBody(t *testing.T) {
	handler := secureBackend(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.Copy(io.Discard, r.Body)
		if err != nil {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	request := httptest.NewRequest(http.MethodPost, "http://example.com/contact", strings.NewReader(strings.Repeat("x", maxRequestBodySize+1)))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized request status = %d, want %d", response.Code, http.StatusRequestEntityTooLarge)
	}
}
