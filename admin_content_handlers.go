package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func adminEditorError(w http.ResponseWriter, r *http.Request, status int, message string) {
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
		return
	}
	http.Error(w, message, status)
}

func adminTestimonialFromForm(r *http.Request) (testimonialSnapshot, error) {
	rating, err := strconv.Atoi(r.FormValue("rating"))
	if err != nil {
		return testimonialSnapshot{}, errors.New("Rating must be a number from 1 to 5.")
	}
	testimonial := testimonialSnapshot{
		Name:     strings.TrimSpace(r.FormValue("name")),
		Email:    strings.TrimSpace(r.FormValue("email")),
		Course:   strings.TrimSpace(r.FormValue("course")),
		Quote:    strings.TrimSpace(r.FormValue("quote")),
		Rating:   rating,
		IsPublic: r.FormValue("is_public") == "true",
	}
	if testimonial.Name == "" || testimonial.Course == "" || testimonial.Quote == "" || testimonial.Rating < 1 || testimonial.Rating > 5 {
		return testimonialSnapshot{}, errors.New("Name, course, review, and a rating from 1 to 5 are required.")
	}
	return testimonial, nil
}

func AdminTestimonialCreateHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	const maxProfileImageSize = 2 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxProfileImageSize+(64<<10))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid testimonial form.")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	created, err := adminTestimonialFromForm(r)
	if err != nil {
		adminEditorError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	created.ProfileImage, created.ProfileImageType, err = readTestimonialProfileImage(r, maxProfileImageSize)
	if err != nil {
		adminEditorError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	if _, err = createAdminTestimonial(r.Context(), created); err != nil {
		log.Printf("AdminTestimonialCreateHandler: %v", err)
		adminEditorError(w, r, http.StatusInternalServerError, "Could not add testimonial. Please try again.")
		return
	}
	http.Redirect(w, r, "/admin/testimonials?created=1", http.StatusSeeOther)
}

func AdminTestimonialProfileImageHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	var data []byte
	var contentType string
	err = db.QueryRowContext(r.Context(), `
		SELECT profile_image, profile_image_type
		FROM testimonials
		WHERE id = $1 AND profile_image IS NOT NULL`, id,
	).Scan(&data, &contentType)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("AdminTestimonialProfileImageHandler: %v", err)
		http.Error(w, "Could not load profile picture.", http.StatusInternalServerError)
		return
	}
	if contentType != "image/jpeg" && contentType != "image/png" {
		http.Error(w, "Invalid profile picture type.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(data)
}

func AdminApplicationProfileImageHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	var data []byte
	var contentType string
	err = db.QueryRowContext(r.Context(), `
		SELECT profile_image, profile_image_type
		FROM applications
		WHERE id = $1 AND profile_image IS NOT NULL`, id,
	).Scan(&data, &contentType)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("AdminApplicationProfileImageHandler: %v", err)
		http.Error(w, "Could not load applicant picture.", http.StatusInternalServerError)
		return
	}
	if contentType != "image/jpeg" && contentType != "image/png" {
		http.Error(w, "Invalid applicant picture type.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(data)
}

func AdminMessageImageHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	var data []byte
	var contentType string
	err = db.QueryRowContext(r.Context(), `
		SELECT image, image_type FROM messages
		WHERE id = $1 AND image IS NOT NULL`, id,
	).Scan(&data, &contentType)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("AdminMessageImageHandler: %v", err)
		http.Error(w, "Could not load message image.", http.StatusInternalServerError)
		return
	}
	if contentType != "image/jpeg" && contentType != "image/png" {
		http.Error(w, "Invalid message image type.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(data)
}

func AdminTestimonialSaveHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid testimonial form.")
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id < 1 {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid testimonial ID.")
		return
	}
	updated, err := adminTestimonialFromForm(r)
	if err != nil {
		adminEditorError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	updated.ID = id
	if err := saveAdminTestimonial(r.Context(), updated); err != nil {
		log.Printf("AdminTestimonialSaveHandler: %v", err)
		adminEditorError(w, r, http.StatusInternalServerError, "Could not save testimonial. Please try again.")
		return
	}
	http.Redirect(w, r, "/admin/testimonials?saved=1", http.StatusSeeOther)
}

func AdminTestimonialDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid testimonial form.")
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id < 1 {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid testimonial ID.")
		return
	}
	if err := deleteAdminTestimonial(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Redirect(w, r, "/admin/testimonials?missing=1", http.StatusSeeOther)
			return
		}
		log.Printf("AdminTestimonialDeleteHandler: %v", err)
		adminEditorError(w, r, http.StatusInternalServerError, "Could not delete testimonial. Please try again.")
		return
	}
	http.Redirect(w, r, "/admin/testimonials?deleted=1", http.StatusSeeOther)
}

func AdminApplicationDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid application form.")
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id < 1 {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid application ID.")
		return
	}
	if err := deleteAdminApplication(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			adminEditorError(w, r, http.StatusNotFound, "Application was not found.")
			return
		}
		log.Printf("AdminApplicationDeleteHandler: %v", err)
		adminEditorError(w, r, http.StatusInternalServerError, "Could not delete application. Please try again.")
		return
	}
	http.Redirect(w, r, "/admin/applications?deleted=1", http.StatusSeeOther)
}

func AdminSubscriberDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid subscriber form.")
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id < 1 {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid subscriber ID.")
		return
	}
	if err := deleteAdminSubscriber(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			adminEditorError(w, r, http.StatusNotFound, "Subscriber was not found.")
			return
		}
		log.Printf("AdminSubscriberDeleteHandler: %v", err)
		adminEditorError(w, r, http.StatusInternalServerError, "Could not delete subscriber. Please try again.")
		return
	}
	http.Redirect(w, r, "/admin/subscribers?deleted=1", http.StatusSeeOther)
}

func AdminMessageDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid message form.")
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id < 1 {
		adminEditorError(w, r, http.StatusBadRequest, "Invalid message ID.")
		return
	}
	if err := deleteAdminMessage(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			adminEditorError(w, r, http.StatusNotFound, "Message was not found.")
			return
		}
		log.Printf("AdminMessageDeleteHandler: %v", err)
		adminEditorError(w, r, http.StatusInternalServerError, "Could not delete message. Please try again.")
		return
	}
	http.Redirect(w, r, "/admin/messages?deleted=1", http.StatusSeeOther)
}

func AdminHistoryHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	before, err := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	if err != nil && r.URL.Query().Get("before") != "" {
		http.Error(w, "Invalid history cursor.", http.StatusBadRequest)
		return
	}
	if before < 0 {
		http.Error(w, "Invalid history cursor.", http.StatusBadRequest)
		return
	}
	revisions, hasMore, err := loadEditRevisions(r.Context(), before)
	if err != nil {
		log.Printf("AdminHistoryHandler: %v", err)
		renderAdmin(w, "history", http.StatusInternalServerError, map[string]interface{}{
			"LoggedIn": true, "DBError": "Could not load change history.",
		})
		return
	}
	message := ""
	switch r.URL.Query().Get("restored") {
	case "1":
		message = "Previous version restored and recorded in history."
	default:
		if r.URL.Query().Get("deleted") == "1" {
			message = "History entry removed. The saved version can no longer be restored."
		}
	}
	nextBefore := int64(0)
	if len(revisions) > 0 {
		nextBefore = revisions[len(revisions)-1].ID
	}
	renderAdmin(w, "history", http.StatusOK, map[string]interface{}{
		"LoggedIn": true, "Revisions": revisions, "Message": message,
		"HasMore": hasMore, "NextBefore": nextBefore,
	})
}

func AdminHistoryRestoreHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid restore request.", http.StatusBadRequest)
		return
	}
	revisionID, err := strconv.ParseInt(r.FormValue("revision_id"), 10, 64)
	if err != nil || revisionID < 1 {
		http.Error(w, "Invalid revision.", http.StatusBadRequest)
		return
	}
	if err := restoreRevision(r.Context(), revisionID); err != nil {
		log.Printf("AdminHistoryRestoreHandler: %v", err)
		http.Error(w, "Could not restore that version: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/history?restored=1", http.StatusSeeOther)
}

func AdminHistoryDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid history request.", http.StatusBadRequest)
		return
	}
	revisionID, err := strconv.ParseInt(r.FormValue("revision_id"), 10, 64)
	if err != nil || revisionID < 1 {
		http.Error(w, "Invalid history entry.", http.StatusBadRequest)
		return
	}
	if err := deleteEditRevision(r.Context(), revisionID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "History entry was not found.", http.StatusNotFound)
			return
		}
		log.Printf("AdminHistoryDeleteHandler: %v", err)
		http.Error(w, "Could not remove history entry. Please try again.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/history?deleted=1", http.StatusSeeOther)
}
