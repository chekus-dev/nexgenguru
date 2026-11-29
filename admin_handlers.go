package main

import (
	"bytes" // <-- ADDED
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func isAuthenticated(r *http.Request) (bool, error) {
	cookie, err := r.Cookie("admin_session")
	if err != nil {
		return false, nil
	}
	return adminSessions.valid(r.Context(), cookie.Value)
}

func requireAuth(w http.ResponseWriter, r *http.Request) bool {
	authenticated, err := isAuthenticated(r)
	if err != nil {
		log.Printf("admin session validation failed: %v", err)
		http.Error(w, "Admin authentication is temporarily unavailable.", http.StatusServiceUnavailable)
		return false
	}
	if !authenticated {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return false
	}
	return true
}

var adminPages = map[string]*template.Template{}

func loadAdminPages() {
	for _, n := range []string{"login", "dashboard", "applications", "messages", "subscribers", "testimonials", "history", "assistant"} {
		adminPages[n] = template.Must(template.ParseFS(appAssets, "templates/admin_layout.html", "templates/admin_"+n+".html"))
	}
}

func renderAdmin(w http.ResponseWriter, name string, status int, d map[string]interface{}) {
	t, ok := adminPages[name]
	if !ok {
		http.Error(w, "page not found", http.StatusInternalServerError)
		return
	}
	if _, ok := d["LoggedIn"]; !ok {
		d["LoggedIn"] = false
	}

	// FIX: Declare the buffer before using it
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "admin_layout", d); err != nil {
		log.Println("admin render error:", err)
		http.Error(w, "Internal Server Error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

// ---------- Handlers ----------

func AdminLoginHandler(w http.ResponseWriter, r *http.Request) {
	authenticated, err := isAuthenticated(r)
	if err != nil {
		log.Printf("admin session validation failed: %v", err)
		http.Error(w, "Admin authentication is temporarily unavailable.", http.StatusServiceUnavailable)
		return
	}
	if authenticated {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	renderAdmin(w, "login", http.StatusOK, map[string]interface{}{"LoggedIn": false})
}

func AdminLoginSubmitHandler(w http.ResponseWriter, r *http.Request) {
	expected := os.Getenv("ADMIN_PASSWORD")
	if len(expected) < 16 {
		log.Println("admin login unavailable: ADMIN_PASSWORD is missing or shorter than 16 characters")
		http.Error(w, "Admin login is unavailable.", http.StatusServiceUnavailable)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid login request.", http.StatusBadRequest)
		return
	}

	password := r.PostFormValue("password")
	if subtle.ConstantTimeCompare([]byte(password), []byte(expected)) != 1 {
		renderAdmin(w, "login", http.StatusUnauthorized, map[string]interface{}{
			"LoggedIn": false,
			"Error":    "Invalid password. Please try again.",
		})
		return
	}

	token, err := generateToken()
	if err != nil {
		log.Printf("admin session token generation failed: %v", err)
		http.Error(w, "Could not start admin session.", http.StatusInternalServerError)
		return
	}
	expires := time.Now().Add(24 * time.Hour)
	if err := adminSessions.create(r.Context(), token, expires); err != nil {
		log.Printf("admin session creation failed: %v", err)
		http.Error(w, "Could not start admin session.", http.StatusServiceUnavailable)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "admin_session",
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func AdminLogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("admin_session")
	http.SetCookie(w, &http.Cookie{
		Name:     "admin_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	if err == nil {
		if err := adminSessions.delete(r.Context(), cookie.Value); err != nil {
			log.Printf("admin session deletion failed: %v", err)
			http.Error(w, "Could not end the admin session.", http.StatusServiceUnavailable)
			return
		}
	}
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

func AdminDashboardHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}

	type trendPoint struct {
		X             int
		ApplicationsY int
		MessagesY     int
		SubscribersY  int
		TestimonialsY int
		HistoryY      int
		Applications  int
		Messages      int
		Subscribers   int
		Testimonials  int
		History       int
		Label         string
		ShowLabel     bool
	}
	type applicationPreview struct {
		Name, Course, Location string
		CreatedAt              time.Time
	}
	type messagePreview struct {
		Name, Email, Interest, Message string
		CreatedAt                      time.Time
	}

	days := 30
	switch r.URL.Query().Get("range") {
	case "7":
		days = 7
	case "90":
		days = 90
	}

	renderError := func(err error) {
		log.Printf("AdminDashboardHandler: %v", err)
		renderAdmin(w, "dashboard", http.StatusInternalServerError, map[string]interface{}{
			"LoggedIn": true,
			"DBError":  "Could not load dashboard data. Please try again later.",
			"Range":    days,
		})
	}

	ctx := r.Context()
	var appCount, msgCount, subCount, testCount int
	err := db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM applications),
			(SELECT COUNT(*) FROM messages),
			(SELECT COUNT(*) FROM subscribers),
			(SELECT COUNT(*) FROM testimonials)`,
	).Scan(&appCount, &msgCount, &subCount, &testCount)
	if err != nil {
		renderError(err)
		return
	}

	chartRows, err := db.QueryContext(ctx, `
		WITH days AS (
			SELECT generate_series(
				(CURRENT_DATE - ($1::int - 1))::timestamp,
				CURRENT_DATE::timestamp,
				INTERVAL '1 day'
			)::date AS day
		),
		app_counts AS (
			SELECT created_at::date AS day, COUNT(*) AS count
			FROM applications
			WHERE created_at >= CURRENT_DATE - ($1::int - 1)
			  AND created_at < CURRENT_DATE + 1
			GROUP BY created_at::date
		),
		message_counts AS (
			SELECT created_at::date AS day, COUNT(*) AS count
			FROM messages
			WHERE created_at >= CURRENT_DATE - ($1::int - 1)
			  AND created_at < CURRENT_DATE + 1
			GROUP BY created_at::date
		),
		subscriber_counts AS (
			SELECT created_at::date AS day, COUNT(*) AS count
			FROM subscribers
			WHERE created_at >= CURRENT_DATE - ($1::int - 1)
			  AND created_at < CURRENT_DATE + 1
			GROUP BY created_at::date
		),
		testimonial_counts AS (
			SELECT created_at::date AS day, COUNT(*) AS count
			FROM testimonials
			WHERE created_at >= CURRENT_DATE - ($1::int - 1)
			  AND created_at < CURRENT_DATE + 1
			GROUP BY created_at::date
		),
		history_counts AS (
			SELECT created_at::date AS day, COUNT(*) AS count
			FROM admin_edit_revisions
			WHERE created_at >= CURRENT_DATE - ($1::int - 1)
			  AND created_at < CURRENT_DATE + 1
			GROUP BY created_at::date
		)
		SELECT days.day,
		       COALESCE(app_counts.count, 0),
		       COALESCE(message_counts.count, 0),
		       COALESCE(subscriber_counts.count, 0),
		       COALESCE(testimonial_counts.count, 0),
		       COALESCE(history_counts.count, 0)
		FROM days
		LEFT JOIN app_counts USING (day)
		LEFT JOIN message_counts USING (day)
		LEFT JOIN subscriber_counts USING (day)
		LEFT JOIN testimonial_counts USING (day)
		LEFT JOIN history_counts USING (day)
		ORDER BY days.day`, days)
	if err != nil {
		renderError(err)
		return
	}
	var trend []trendPoint
	rangeAppCount, rangeMsgCount, rangeSubCount, rangeTestCount, rangeHistoryCount, maxDailyCount := 0, 0, 0, 0, 0, 0
	for chartRows.Next() {
		var day time.Time
		var point trendPoint
		if err := chartRows.Scan(&day, &point.Applications, &point.Messages, &point.Subscribers, &point.Testimonials, &point.History); err != nil {
			chartRows.Close()
			renderError(err)
			return
		}
		point.Label = day.Format("Jan 02")
		rangeAppCount += point.Applications
		rangeMsgCount += point.Messages
		rangeSubCount += point.Subscribers
		rangeTestCount += point.Testimonials
		rangeHistoryCount += point.History
		if dailyCount := point.Applications + point.Messages + point.Subscribers + point.Testimonials + point.History; dailyCount > maxDailyCount {
			maxDailyCount = dailyCount
		}
		trend = append(trend, point)
	}
	if err := chartRows.Err(); err != nil {
		chartRows.Close()
		renderError(err)
		return
	}
	if err := chartRows.Close(); err != nil {
		renderError(err)
		return
	}

	if maxDailyCount == 0 {
		maxDailyCount = 1
	}
	var appPath, messagePath, subscriberPath, testimonialPath, historyPath []string
	labelInterval := (days - 1) / 6
	for i := range trend {
		point := &trend[i]
		point.X = 40 + i*640/(days-1)
		point.ApplicationsY = 190 - point.Applications*160/maxDailyCount
		point.MessagesY = 190 - point.Messages*160/maxDailyCount
		point.SubscribersY = 190 - point.Subscribers*160/maxDailyCount
		point.TestimonialsY = 190 - point.Testimonials*160/maxDailyCount
		point.HistoryY = 190 - point.History*160/maxDailyCount
		point.ShowLabel = i == 0 || i == len(trend)-1 || (labelInterval > 0 && i%labelInterval == 0)
		appPath = append(appPath, fmt.Sprintf("%d,%d", point.X, point.ApplicationsY))
		messagePath = append(messagePath, fmt.Sprintf("%d,%d", point.X, point.MessagesY))
		subscriberPath = append(subscriberPath, fmt.Sprintf("%d,%d", point.X, point.SubscribersY))
		testimonialPath = append(testimonialPath, fmt.Sprintf("%d,%d", point.X, point.TestimonialsY))
		historyPath = append(historyPath, fmt.Sprintf("%d,%d", point.X, point.HistoryY))
	}

	appRows, err := db.QueryContext(ctx, `
		SELECT name, course, location, created_at
		FROM applications
		ORDER BY created_at DESC
		LIMIT 5`)
	if err != nil {
		renderError(err)
		return
	}
	var recentApplications []applicationPreview
	for appRows.Next() {
		var item applicationPreview
		if err := appRows.Scan(&item.Name, &item.Course, &item.Location, &item.CreatedAt); err != nil {
			appRows.Close()
			renderError(err)
			return
		}
		recentApplications = append(recentApplications, item)
	}
	if err := appRows.Err(); err != nil {
		appRows.Close()
		renderError(err)
		return
	}
	if err := appRows.Close(); err != nil {
		renderError(err)
		return
	}

	messageRows, err := db.QueryContext(ctx, `
		SELECT name, email, interest, message, created_at
		FROM messages
		ORDER BY created_at DESC
		LIMIT 5`)
	if err != nil {
		renderError(err)
		return
	}
	var recentMessages []messagePreview
	for messageRows.Next() {
		var item messagePreview
		if err := messageRows.Scan(&item.Name, &item.Email, &item.Interest, &item.Message, &item.CreatedAt); err != nil {
			messageRows.Close()
			renderError(err)
			return
		}
		recentMessages = append(recentMessages, item)
	}
	if err := messageRows.Err(); err != nil {
		messageRows.Close()
		renderError(err)
		return
	}
	if err := messageRows.Close(); err != nil {
		renderError(err)
		return
	}

	renderAdmin(w, "dashboard", http.StatusOK, map[string]interface{}{
		"LoggedIn":           true,
		"AppCount":           appCount,
		"MsgCount":           msgCount,
		"SubCount":           subCount,
		"TestCount":          testCount,
		"Range":              days,
		"RangeAppCount":      rangeAppCount,
		"RangeMsgCount":      rangeMsgCount,
		"RangeSubCount":      rangeSubCount,
		"RangeTestCount":     rangeTestCount,
		"RangeHistoryCount":  rangeHistoryCount,
		"Trend":              trend,
		"ApplicationPath":    strings.Join(appPath, " "),
		"MessagePath":        strings.Join(messagePath, " "),
		"SubscriberPath":     strings.Join(subscriberPath, " "),
		"TestimonialPath":    strings.Join(testimonialPath, " "),
		"HistoryPath":        strings.Join(historyPath, " "),
		"RecentApplications": recentApplications,
		"RecentMessages":     recentMessages,
	})
}

func AdminApplicationsHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}

	rows, err := db.Query(`
		SELECT id, 
		       COALESCE(name, '') as name, 
		       COALESCE(email, '') as email, 
		       COALESCE(phone, '') as phone, 
		       COALESCE(age, 0) as age, 
		       COALESCE(course, '') as course, 
		       COALESCE(location, '') as location, 
		       profile_image IS NOT NULL AND octet_length(profile_image) > 0 AS has_profile_image,
		       created_at 
		FROM applications 
		ORDER BY created_at DESC`)
	if err != nil {
		log.Println("AdminApplicationsHandler SQL Error:", err)
		renderAdmin(w, "applications", http.StatusOK, map[string]interface{}{
			"LoggedIn":         true,
			"Applications":     []struct{}{},
			"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
			"DBError":          "Could not load applications: " + err.Error(),
		})
		return
	}
	defer rows.Close()

	type AppRow struct {
		ID              int
		Name            string
		Email           string
		Phone           string
		Age             int
		Course          string
		Location        string
		HasProfileImage bool
		CreatedAt       time.Time
	}
	var apps []AppRow
	for rows.Next() {
		var a AppRow
		if err := rows.Scan(&a.ID, &a.Name, &a.Email, &a.Phone, &a.Age, &a.Course, &a.Location, &a.HasProfileImage, &a.CreatedAt); err != nil {
			log.Println("AdminApplicationsHandler Scan Error:", err)
			renderAdmin(w, "applications", http.StatusInternalServerError, map[string]interface{}{
				"LoggedIn":         true,
				"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
				"DBError":          "Could not load applications.",
			})
			return
		}
		apps = append(apps, a)
	}
	if err := rows.Err(); err != nil {
		log.Println("AdminApplicationsHandler Rows Error:", err)
		renderAdmin(w, "applications", http.StatusInternalServerError, map[string]interface{}{
			"LoggedIn":         true,
			"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
			"DBError":          "Could not load applications.",
		})
		return
	}

	renderAdmin(w, "applications", http.StatusOK, map[string]interface{}{
		"LoggedIn":         true,
		"Applications":     apps,
		"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
		"Message":          map[bool]string{true: "Application deleted and saved in Change History.", false: ""}[r.URL.Query().Get("deleted") == "1"],
	})
}

func AdminMessagesHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}

	rows, err := db.Query(`
		SELECT id, 
		       COALESCE(name, '') as name, 
		       COALESCE(email, '') as email, 
		       COALESCE(phone, '') as phone, 
		       COALESCE(interest, '') as interest, 
		       COALESCE(message, '') as message, 
		       image IS NOT NULL AND octet_length(image) > 0 AS has_image,
		       created_at 
		FROM messages 
		ORDER BY created_at DESC`)
	if err != nil {
		log.Println("AdminMessagesHandler SQL Error:", err)
		renderAdmin(w, "messages", http.StatusOK, map[string]interface{}{
			"LoggedIn":        true,
			"Messages":        []struct{}{},
			"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
			"DBError":         "Could not load messages: " + err.Error(),
		})
		return
	}
	defer rows.Close()

	type MsgRow struct {
		ID           int
		Name         string
		Email        string
		Phone        string
		Interest     string
		Message      string
		ReplySubject string
		HasImage     bool
		CreatedAt    time.Time
	}
	var msgs []MsgRow
	for rows.Next() {
		var m MsgRow
		if err := rows.Scan(&m.ID, &m.Name, &m.Email, &m.Phone, &m.Interest, &m.Message, &m.HasImage, &m.CreatedAt); err != nil {
			log.Println("AdminMessagesHandler Scan Error:", err)
			renderAdmin(w, "messages", http.StatusInternalServerError, map[string]interface{}{
				"LoggedIn":        true,
				"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
				"DBError":         "Could not load messages. Please try again.",
			})
			return
		}
		m.ReplySubject = replySubject(m.Interest)
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		log.Println("AdminMessagesHandler Rows Error:", err)
		renderAdmin(w, "messages", http.StatusInternalServerError, map[string]interface{}{
			"LoggedIn":        true,
			"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
			"DBError":         "Could not load messages. Please try again.",
		})
		return
	}

	renderAdmin(w, "messages", http.StatusOK, map[string]interface{}{
		"LoggedIn":        true,
		"Messages":        msgs,
		"Message":         map[bool]string{true: "Message deleted and saved in Change History.", false: ""}[r.URL.Query().Get("deleted") == "1"],
		"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
	})
}

func AdminSubscribersHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}

	rows, err := db.Query(`
		SELECT id, 
		       COALESCE(email, '') as email, 
		       created_at 
		FROM subscribers 
		ORDER BY created_at DESC`)
	if err != nil {
		log.Println("AdminSubscribersHandler SQL Error:", err)
		renderAdmin(w, "subscribers", http.StatusOK, map[string]interface{}{
			"LoggedIn":        true,
			"Subscribers":     []struct{}{},
			"SubscriberCount": 0,
			"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
			"DBError":         "Could not load subscribers: " + err.Error(),
		})
		return
	}
	defer rows.Close()

	type SubRow struct {
		ID        int
		Email     string
		CreatedAt time.Time
	}
	var subs []SubRow
	for rows.Next() {
		var s SubRow
		if err := rows.Scan(&s.ID, &s.Email, &s.CreatedAt); err != nil {
			log.Println("AdminSubscribersHandler Scan Error:", err)
			continue
		}
		subs = append(subs, s)
	}
	if err := rows.Err(); err != nil {
		log.Println("AdminSubscribersHandler Rows Error:", err)
		renderAdmin(w, "subscribers", http.StatusInternalServerError, map[string]interface{}{
			"LoggedIn":        true,
			"Subscribers":     []struct{}{},
			"SubscriberCount": 0,
			"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
			"DBError":         "Could not load subscribers. Please try again.",
		})
		return
	}

	message := ""
	if r.URL.Query().Get("deleted") == "1" {
		message = "Subscriber deleted and saved in Change History."
	}
	renderAdmin(w, "subscribers", http.StatusOK, map[string]interface{}{
		"LoggedIn":        true,
		"Subscribers":     subs,
		"SubscriberCount": len(subs),
		"Message":         message,
		"EmailDraftReady": strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "",
	})
}

func AdminTestimonialsHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}

	rows, err := db.Query(`
		SELECT id, 
		       COALESCE(name, '') as name, 
		       COALESCE(email, '') as email, 
		       COALESCE(course, '') as course, 
		       COALESCE(quote, '') as quote, 
		       COALESCE(rating, 0) as rating, 
		       COALESCE(is_public, true) as is_public, 
		       profile_image IS NOT NULL AND octet_length(profile_image) > 0 AS has_profile_image,
		       created_at 
		FROM testimonials 
		ORDER BY created_at DESC`)
	if err != nil {
		log.Println("AdminTestimonialsHandler SQL Error:", err)
		renderAdmin(w, "testimonials", http.StatusOK, map[string]interface{}{
			"LoggedIn":     true,
			"Site":         currentSite(),
			"Testimonials": []struct{}{},
			"DBError":      "Could not load testimonials: " + err.Error(),
		})
		return
	}
	defer rows.Close()

	type TestRow struct {
		ID              int
		Name            string
		Email           string
		Course          string
		Quote           string
		Rating          int
		IsPublic        bool
		HasProfileImage bool
		CreatedAt       time.Time
	}
	var tests []TestRow
	for rows.Next() {
		var t TestRow
		if err := rows.Scan(&t.ID, &t.Name, &t.Email, &t.Course, &t.Quote, &t.Rating, &t.IsPublic, &t.HasProfileImage, &t.CreatedAt); err != nil {
			log.Println("AdminTestimonialsHandler Scan Error:", err)
			continue
		}
		tests = append(tests, t)
	}
	if err := rows.Err(); err != nil {
		log.Println("AdminTestimonialsHandler Rows Error:", err)
		renderAdmin(w, "testimonials", http.StatusInternalServerError, map[string]interface{}{
			"LoggedIn": true,
			"Site":     currentSite(),
			"DBError":  "Could not load testimonials. Please try again.",
		})
		return
	}

	message := ""
	switch r.URL.Query().Get("saved") {
	case "1":
		message = "Testimonial changes saved."
	case "":
		switch {
		case r.URL.Query().Get("created") == "1":
			message = "Testimonial added."
		case r.URL.Query().Get("missing") == "1":
			message = "That testimonial was already removed. The list has been refreshed."
		case r.URL.Query().Get("deleted") == "1":
			message = "Testimonial deleted. You can restore it from Change History."
		}
	}
	renderAdmin(w, "testimonials", http.StatusOK, map[string]interface{}{
		"LoggedIn":     true,
		"Site":         currentSite(),
		"Testimonials": tests,
		"Message":      message,
	})
}

func AdminToggleTestimonialHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}

	r.ParseForm()
	id := r.PostFormValue("id")
	_, err := db.Exec(`UPDATE testimonials SET is_public = NOT is_public WHERE id = $1`, id)
	if err != nil {
		log.Println("toggle testimonial error:", err)
		http.Error(w, "Could not update testimonial: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/testimonials", http.StatusSeeOther)
}
