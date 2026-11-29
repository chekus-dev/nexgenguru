package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func loadEnv() {
	b, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if os.Getenv(strings.TrimSpace(k)) == "" {
			os.Setenv(strings.TrimSpace(k), v)
		}
	}
}

func main() {
	loadEnv()

	maxConcurrentRequests := defaultMaxConcurrentRequests
	if value := strings.TrimSpace(os.Getenv("MAX_CONCURRENT_REQUESTS")); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit < 1 {
			log.Fatal("MAX_CONCURRENT_REQUESTS must be a positive integer")
		}
		maxConcurrentRequests = limit
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	loadPages()
	loadAdminPages()

	if err := connectDB(); err != nil {
		log.Fatal("database: ", err)
	}
	defer db.Close()
	if err := initializeAdminContentStore(); err != nil {
		log.Fatal("admin content store: ", err)
	}
	if err := initializeAdminSessionStore(db); err != nil {
		log.Fatal("admin session store: ", err)
	}

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServer(http.FS(appAssets)))
	mux.HandleFunc("POST /api/chat", GeminiChatHandler)
	mux.HandleFunc("GET /{$}", HomeHandler)
	mux.Handle("GET /home", http.RedirectHandler("/", http.StatusMovedPermanently))
	mux.HandleFunc("GET /about", AboutHandler)
	mux.HandleFunc("GET /courses", CoursesHandler)
	mux.HandleFunc("GET /for-schools", SchoolHandler)
	mux.HandleFunc("GET /apply", ApplyHandler)
	mux.HandleFunc("POST /apply", ApplySubmitHandler)
	mux.Handle("GET /register", http.RedirectHandler("/apply", http.StatusMovedPermanently))
	mux.HandleFunc("GET /testimonials", TestimonialHandler)
	mux.HandleFunc("POST /testimonials", SubmitTestimonialHandler)
	mux.HandleFunc("GET /testimonials/{id}/image", TestimonialProfileImageHandler)
	mux.HandleFunc("GET /blog", BlogHandler)
	mux.HandleFunc("GET /blog/{slug}", BlogPostHandler)
	mux.HandleFunc("GET /contact", ContactHandler)
	mux.HandleFunc("POST /contact", ContactSubmitHandler)
	mux.HandleFunc("POST /subscribe", SubscribeHandler)
	mux.HandleFunc("GET /admin/login", AdminLoginHandler)
	mux.HandleFunc("POST /admin/login", AdminLoginSubmitHandler)
	mux.HandleFunc("GET /admin/logout", AdminLogoutHandler)
	mux.HandleFunc("POST /admin/logout", AdminLogoutHandler)
	mux.HandleFunc("GET /admin", AdminDashboardHandler)
	mux.HandleFunc("GET /admin/applications", AdminApplicationsHandler)
	mux.HandleFunc("POST /admin/applications/{id}/welcome-draft", AdminApplicationWelcomeDraftHandler)
	mux.HandleFunc("GET /admin/applications/{id}/image", AdminApplicationProfileImageHandler)
	mux.HandleFunc("POST /admin/applications/delete", AdminApplicationDeleteHandler)
	mux.HandleFunc("GET /admin/assistant", AdminAssistantHandler)
	mux.HandleFunc("POST /admin/assistant/chat", AdminAssistantChatHandler)
	mux.HandleFunc("GET /admin/messages", AdminMessagesHandler)
	mux.HandleFunc("POST /admin/messages/{id}/draft", AdminMessageReplyDraftHandler)
	mux.HandleFunc("GET /admin/messages/{id}/image", AdminMessageImageHandler)
	mux.Handle("GET /admin/messages/delete", http.RedirectHandler("/admin/messages", http.StatusSeeOther))
	mux.HandleFunc("POST /admin/messages/delete", AdminMessageDeleteHandler)
	mux.HandleFunc("GET /admin/subscribers", AdminSubscribersHandler)
	mux.HandleFunc("POST /admin/newsletter/draft", AdminNewsletterDraftHandler)
	mux.HandleFunc("POST /admin/subscribers/delete", AdminSubscriberDeleteHandler)
	mux.HandleFunc("GET /admin/testimonials", AdminTestimonialsHandler)
	mux.HandleFunc("GET /admin/testimonials/{id}/image", AdminTestimonialProfileImageHandler)
	mux.HandleFunc("POST /admin/testimonials/create", AdminTestimonialCreateHandler)
	mux.HandleFunc("POST /admin/testimonials/save", AdminTestimonialSaveHandler)
	mux.HandleFunc("POST /admin/testimonials/delete", AdminTestimonialDeleteHandler)
	mux.HandleFunc("GET /admin/history", AdminHistoryHandler)
	mux.HandleFunc("POST /admin/history/restore", AdminHistoryRestoreHandler)
	mux.HandleFunc("POST /admin/history/delete", AdminHistoryDeleteHandler)
	mux.HandleFunc("POST /admin/testimonials/toggle", AdminToggleTestimonialHandler)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           secureBackend(limitConcurrentRequests(mux, maxConcurrentRequests)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      40 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Starting the server on localhost:%s\n", port)
	log.Fatal(srv.ListenAndServe())
}
