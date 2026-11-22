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
	rating, err := strconv.Atoi(r.FormValue("rating"))
	if err != nil {
		adminEditorError(w, r, http.StatusBadRequest, "Rating must be a number from 1 to 5.")
		return
	}
	updated := testimonialSnapshot{
		ID: id, Name: strings.TrimSpace(r.FormValue("name")),
		Email: strings.TrimSpace(r.FormValue("email")), Course: strings.TrimSpace(r.FormValue("course")),
		Quote: strings.TrimSpace(r.FormValue("quote")), Rating: rating,
		IsPublic: r.FormValue("is_public") == "true",
	}
	if updated.Name == "" || updated.Course == "" || updated.Quote == "" || updated.Rating < 1 || updated.Rating > 5 {
		adminEditorError(w, r, http.StatusBadRequest, "Name, course, review, and a rating from 1 to 5 are required.")
		return
	}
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
			adminEditorError(w, r, http.StatusNotFound, "Testimonial was not found.")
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
