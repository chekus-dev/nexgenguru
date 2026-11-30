package main

import (
	"embed"
	"net/http"
)

//go:embed templates static
var appAssets embed.FS

func staticAssetsHandler() http.Handler {
	fileServer := http.FileServer(http.FS(appAssets))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		fileServer.ServeHTTP(w, r)
	})
}
