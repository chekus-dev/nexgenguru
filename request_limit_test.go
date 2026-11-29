package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLimitConcurrentRequestsShedsLoadAndKeepsHealthAvailable(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	handler := limitConcurrentRequests(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/work" {
			close(entered)
			<-release
		}
		w.WriteHeader(http.StatusNoContent)
	}), 1)

	firstResponse := httptest.NewRecorder()
	firstDone := make(chan struct{})
	go func() {
		handler.ServeHTTP(firstResponse, httptest.NewRequest(http.MethodGet, "/work", nil))
		close(firstDone)
	}()
	<-entered

	overloadedResponse := httptest.NewRecorder()
	handler.ServeHTTP(overloadedResponse, httptest.NewRequest(http.MethodGet, "/work", nil))
	if overloadedResponse.Code != http.StatusServiceUnavailable {
		t.Fatalf("overloaded response status = %d, want %d", overloadedResponse.Code, http.StatusServiceUnavailable)
	}
	if got := overloadedResponse.Header().Get("Retry-After"); got != "1" {
		t.Fatalf("Retry-After = %q, want %q", got, "1")
	}

	healthResponse := httptest.NewRecorder()
	handler.ServeHTTP(healthResponse, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if healthResponse.Code != http.StatusNoContent {
		t.Fatalf("health response status = %d, want %d", healthResponse.Code, http.StatusNoContent)
	}

	close(release)
	<-firstDone
	if firstResponse.Code != http.StatusNoContent {
		t.Fatalf("accepted response status = %d, want %d", firstResponse.Code, http.StatusNoContent)
	}
}

func TestLimitConcurrentRequestsDefaultsInvalidLimitToOne(t *testing.T) {
	handler := limitConcurrentRequests(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), 0)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/work", nil))

	if response.Code != http.StatusNoContent {
		t.Fatalf("response status = %d, want %d", response.Code, http.StatusNoContent)
	}
}
