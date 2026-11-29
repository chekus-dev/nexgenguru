package main

import "net/http"

const defaultMaxConcurrentRequests = 256

func limitConcurrentRequests(next http.Handler, max int) http.Handler {
	if max < 1 {
		max = 1
	}
	slots := make(chan struct{}, max)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}

		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
			next.ServeHTTP(w, r)
		default:
			w.Header().Set("Retry-After", "1")
			http.Error(w, "Server is busy; retry shortly.", http.StatusServiceUnavailable)
		}
	})
}
