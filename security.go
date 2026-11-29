package main

import (
	"net/http"
	"net/url"
	"strings"
)

const maxRequestBodySize = 4 << 20

func secureBackend(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")

		if isAdminPath(r.URL.Path) {
			w.Header().Set("Cache-Control", "no-store")
			requiresOrigin := r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions
			if r.Method == http.MethodGet && r.URL.Path == "/admin/logout" {
				requiresOrigin = true
			}
			if requiresOrigin && !requestOriginMatchesHost(r) {
				http.Error(w, "Invalid request origin.", http.StatusForbidden)
				return
			}
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)
		next.ServeHTTP(w, r)
	})
}

func isAdminPath(path string) bool {
	return path == "/admin" || strings.HasPrefix(path, "/admin/")
}

func requestOriginMatchesHost(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = r.Header.Get("Referer")
	}
	if origin == "" {
		return false
	}

	parsed, err := url.Parse(origin)
	if err != nil || parsed.User != nil || parsed.Host == "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {
		return false
	}
	if r.Header.Get("Origin") != "" && parsed.Path != "" {
		return false
	}
	return strings.EqualFold(parsed.Host, r.Host)
}
