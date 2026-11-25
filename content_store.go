package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
)

var adminContentMu sync.Mutex

type testimonialSnapshot struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	Email            string `json:"email"`
	Course           string `json:"course"`
	Quote            string `json:"quote"`
	Rating           int    `json:"rating"`
	ProfileImage     []byte `json:"profile_image,omitempty"`
	ProfileImageType string `json:"profile_image_type,omitempty"`
	IsPublic         bool   `json:"is_public"`
}

type applicationSnapshot struct {
	ID               int       `json:"id"`
	Name             string    `json:"name"`
	Email            string    `json:"email"`
	Phone            string    `json:"phone"`
	Age              int       `json:"age"`
	Course           string    `json:"course"`
	Location         string    `json:"location"`
	ProfileImage     []byte    `json:"profile_image,omitempty"`
	ProfileImageType string    `json:"profile_image_type,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type subscriberSnapshot struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type messageSnapshot struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Interest  string    `json:"interest"`
	Message   string    `json:"message"`
	Image     []byte    `json:"image,omitempty"`
	ImageType string    `json:"image_type,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func initializeAdminContentStore() error {
	ctx := context.Background()
	statements := []string{
		`ALTER TABLE applications ADD COLUMN IF NOT EXISTS email TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE applications ADD COLUMN IF NOT EXISTS profile_image BYTEA`,
		`ALTER TABLE applications ADD COLUMN IF NOT EXISTS profile_image_type TEXT NOT NULL DEFAULT ''`,
		`CREATE TABLE IF NOT EXISTS site_content (
			id SMALLINT PRIMARY KEY CHECK (id = 1),
			snapshot JSONB NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`ALTER TABLE testimonials ADD COLUMN IF NOT EXISTS email TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE testimonials ADD COLUMN IF NOT EXISTS profile_image BYTEA`,
		`ALTER TABLE testimonials ADD COLUMN IF NOT EXISTS profile_image_type TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE messages ADD COLUMN IF NOT EXISTS image BYTEA`,
		`ALTER TABLE messages ADD COLUMN IF NOT EXISTS image_type TEXT NOT NULL DEFAULT ''`,
		`CREATE TABLE IF NOT EXISTS admin_edit_revisions (
			id BIGSERIAL PRIMARY KEY,
			entity_type TEXT NOT NULL CHECK (entity_type IN ('site', 'testimonial', 'application', 'subscriber', 'message')),
			entity_id TEXT NOT NULL,
			label TEXT NOT NULL,
			snapshot JSONB NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`ALTER TABLE admin_edit_revisions
			DROP CONSTRAINT IF EXISTS admin_edit_revisions_entity_type_check`,
		`ALTER TABLE admin_edit_revisions
			ADD CONSTRAINT admin_edit_revisions_entity_type_check
			CHECK (entity_type IN ('site', 'testimonial', 'application', 'subscriber', 'message'))`,
		`CREATE INDEX IF NOT EXISTS admin_edit_revisions_created_idx
			ON admin_edit_revisions (created_at DESC)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("initialize admin edit schema: %w", err)
		}
	}

	defaults, err := json.Marshal(currentSite())
	if err != nil {
		return fmt.Errorf("encode default site content: %w", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO site_content (id, snapshot)
		VALUES (1, $1::jsonb)
		ON CONFLICT (id) DO NOTHING`, defaults); err != nil {
		return fmt.Errorf("initialize site content: %w", err)
	}

	var stored []byte
	if err := db.QueryRowContext(ctx, `SELECT snapshot FROM site_content WHERE id = 1`).Scan(&stored); err != nil {
		return fmt.Errorf("load site content: %w", err)
	}
	var persisted SiteInfo
	if err := json.Unmarshal(stored, &persisted); err != nil {
		return fmt.Errorf("decode site content: %w", err)
	}
	persisted.Courses = fillMissingCourseDetails(persisted.Courses)
	if err := validateSiteInfo(persisted); err != nil {
		return fmt.Errorf("validate stored site content: %w", err)
	}
	replaceSite(persisted)
	return nil
}

func fillMissingCourseDetails(courses []Course) []Course {
	detailsByNumber := make(map[int]Course, len(site.Courses))
	for _, course := range site.Courses {
		detailsByNumber[course.Num] = course
	}
	for i := range courses {
		defaults, ok := detailsByNumber[courses[i].Num]
		if !ok {
			continue
		}
		if len(courses[i].Topics) == 0 {
			courses[i].Topics = defaults.Topics
		}
		if courses[i].Project == "" {
			courses[i].Project = defaults.Project
		}
	}
	return courses
}

func validateSiteInfo(content SiteInfo) error {
	if strings.TrimSpace(content.Company) == "" {
		return errors.New("company name is required")
	}
	if len(content.Courses) == 0 {
		return errors.New("at least one course is required")
	}
	seenCourses := make(map[int]struct{}, len(content.Courses))
	for _, course := range content.Courses {
		if course.Num < 1 || strings.TrimSpace(course.Title) == "" || strings.TrimSpace(course.Desc) == "" {
			return errors.New("each course needs a positive number, title, and description")
		}
		if _, exists := seenCourses[course.Num]; exists {
			return fmt.Errorf("course number %d is duplicated", course.Num)
		}
		seenCourses[course.Num] = struct{}{}
	}

	for _, social := range content.Socials {
		if social.URL == "" {
			continue
		}
		parsed, err := url.ParseRequestURI(social.URL)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			return fmt.Errorf("social link %q must be an http or https URL", social.Name)
		}
	}

	if content.MapEmbedURL != "" {
		parsed, err := url.ParseRequestURI(content.MapEmbedURL)
		if err != nil || parsed.Scheme != "https" || (parsed.Host != "google.com" && parsed.Host != "www.google.com") || !strings.HasPrefix(parsed.Path, "/maps") {
			return errors.New("map URL must be an HTTPS Google Maps URL")
		}
	}
	return nil
}

func saveAdminTestimonial(ctx context.Context, updated testimonialSnapshot) error {
	if updated.ID < 1 || strings.TrimSpace(updated.Name) == "" || strings.TrimSpace(updated.Course) == "" || strings.TrimSpace(updated.Quote) == "" || updated.Rating < 1 || updated.Rating > 5 {
		return errors.New("name, course, quote, and a rating from 1 to 5 are required")
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin testimonial save: %w", err)
	}
	defer tx.Rollback()

	var current testimonialSnapshot
	err = tx.QueryRowContext(ctx, `
		SELECT id, name, COALESCE(email, ''), course, quote, rating, profile_image, profile_image_type, is_public
		FROM testimonials WHERE id = $1 FOR UPDATE`, updated.ID,
	).Scan(&current.ID, &current.Name, &current.Email, &current.Course, &current.Quote, &current.Rating, &current.ProfileImage, &current.ProfileImageType, &current.IsPublic)
	if err != nil {
		return fmt.Errorf("load testimonial: %w", err)
	}
	if current.ID == updated.ID &&
		current.Name == updated.Name &&
		current.Email == updated.Email &&
		current.Course == updated.Course &&
		current.Quote == updated.Quote &&
		current.Rating == updated.Rating &&
		current.IsPublic == updated.IsPublic {
		return nil
	}

	snapshot, err := json.Marshal(current)
	if err != nil {
		return fmt.Errorf("encode testimonial revision: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO admin_edit_revisions (entity_type, entity_id, label, snapshot)
		VALUES ('testimonial', $1, $2, $3::jsonb)`, fmt.Sprint(updated.ID), "Testimonial: "+current.Name, snapshot); err != nil {
		return fmt.Errorf("record previous testimonial: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE testimonials
		SET name = $1, email = $2, course = $3, quote = $4, rating = $5, is_public = $6
		WHERE id = $7`,
		updated.Name, updated.Email, updated.Course, updated.Quote, updated.Rating, updated.IsPublic, updated.ID); err != nil {
		return fmt.Errorf("save testimonial: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit testimonial: %w", err)
	}
	return nil
}

func createAdminTestimonial(ctx context.Context, testimonial testimonialSnapshot) (int, error) {
	if strings.TrimSpace(testimonial.Name) == "" || strings.TrimSpace(testimonial.Course) == "" ||
		strings.TrimSpace(testimonial.Quote) == "" || testimonial.Rating < 1 || testimonial.Rating > 5 {
		return 0, errors.New("name, course, quote, and a rating from 1 to 5 are required")
	}

	var id int
	err := db.QueryRowContext(ctx, `
		INSERT INTO testimonials (name, email, course, quote, rating, profile_image, profile_image_type, is_public)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		strings.TrimSpace(testimonial.Name), strings.TrimSpace(testimonial.Email),
		strings.TrimSpace(testimonial.Course), strings.TrimSpace(testimonial.Quote),
		testimonial.Rating, testimonial.ProfileImage, testimonial.ProfileImageType, testimonial.IsPublic,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert testimonial: %w", err)
	}
	return id, nil
}

func deleteAdminTestimonial(ctx context.Context, id int) error {
	if id < 1 {
		return errors.New("invalid testimonial ID")
	}

	adminContentMu.Lock()
	defer adminContentMu.Unlock()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin testimonial delete: %w", err)
	}
	defer tx.Rollback()

	var current testimonialSnapshot
	err = tx.QueryRowContext(ctx, `
		SELECT id, name, COALESCE(email, ''), course, quote, rating, profile_image, profile_image_type, is_public
		FROM testimonials WHERE id = $1 FOR UPDATE`, id,
	).Scan(&current.ID, &current.Name, &current.Email, &current.Course, &current.Quote, &current.Rating, &current.ProfileImage, &current.ProfileImageType, &current.IsPublic)
	if err != nil {
		return fmt.Errorf("load testimonial for delete: %w", err)
	}
	snapshot, err := json.Marshal(current)
	if err != nil {
		return fmt.Errorf("encode testimonial before delete: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO admin_edit_revisions (entity_type, entity_id, label, snapshot)
		VALUES ('testimonial', $1, $2, $3::jsonb)`,
		fmt.Sprint(id), "Deleted testimonial: "+current.Name, snapshot); err != nil {
		return fmt.Errorf("record deleted testimonial: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM testimonials WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete testimonial: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit testimonial delete: %w", err)
	}
	return nil
}

func deleteAdminApplication(ctx context.Context, id int) error {
	if id < 1 {
		return errors.New("invalid application ID")
	}

	adminContentMu.Lock()
	defer adminContentMu.Unlock()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin application delete: %w", err)
	}
	defer tx.Rollback()

	var current applicationSnapshot
	err = tx.QueryRowContext(ctx, `
		SELECT id, name, COALESCE(email, ''), phone, age, course, location, profile_image, profile_image_type, created_at
		FROM applications WHERE id = $1 FOR UPDATE`, id,
	).Scan(&current.ID, &current.Name, &current.Email, &current.Phone, &current.Age,
		&current.Course, &current.Location, &current.ProfileImage, &current.ProfileImageType, &current.CreatedAt)
	if err != nil {
		return fmt.Errorf("load application for delete: %w", err)
	}
	snapshot, err := json.Marshal(current)
	if err != nil {
		return fmt.Errorf("encode application before delete: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO admin_edit_revisions (entity_type, entity_id, label, snapshot)
		VALUES ('application', $1, $2, $3::jsonb)`,
		fmt.Sprint(id), "Deleted application: "+current.Name, snapshot); err != nil {
		return fmt.Errorf("record deleted application: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM applications WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete application: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit application delete: %w", err)
	}
	return nil
}

func deleteAdminSubscriber(ctx context.Context, id int) error {
	if id < 1 {
		return errors.New("invalid subscriber ID")
	}

	adminContentMu.Lock()
	defer adminContentMu.Unlock()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin subscriber delete: %w", err)
	}
	defer tx.Rollback()

	var current subscriberSnapshot
	err = tx.QueryRowContext(ctx, `
		SELECT id, COALESCE(email, ''), created_at
		FROM subscribers WHERE id = $1 FOR UPDATE`, id,
	).Scan(&current.ID, &current.Email, &current.CreatedAt)
	if err != nil {
		return fmt.Errorf("load subscriber for delete: %w", err)
	}
	snapshot, err := json.Marshal(current)
	if err != nil {
		return fmt.Errorf("encode subscriber before delete: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO admin_edit_revisions (entity_type, entity_id, label, snapshot)
		VALUES ('subscriber', $1, $2, $3::jsonb)`,
		fmt.Sprint(id), "Deleted newsletter subscriber: "+current.Email, snapshot); err != nil {
		return fmt.Errorf("record deleted subscriber: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM subscribers WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete subscriber: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit subscriber delete: %w", err)
	}
	return nil
}

func deleteAdminMessage(ctx context.Context, id int) error {
	if id < 1 {
		return errors.New("invalid message ID")
	}

	adminContentMu.Lock()
	defer adminContentMu.Unlock()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin message delete: %w", err)
	}
	defer tx.Rollback()

	var current messageSnapshot
	err = tx.QueryRowContext(ctx, `
		SELECT id, COALESCE(name, ''), COALESCE(email, ''), COALESCE(phone, ''),
		       COALESCE(interest, ''), COALESCE(message, ''), image, image_type, created_at
		FROM messages WHERE id = $1 FOR UPDATE`, id,
	).Scan(&current.ID, &current.Name, &current.Email, &current.Phone,
		&current.Interest, &current.Message, &current.Image, &current.ImageType, &current.CreatedAt)
	if err != nil {
		return fmt.Errorf("load message for delete: %w", err)
	}
	snapshot, err := json.Marshal(current)
	if err != nil {
		return fmt.Errorf("encode message before delete: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO admin_edit_revisions (entity_type, entity_id, label, snapshot)
		VALUES ('message', $1, $2, $3::jsonb)`,
		fmt.Sprint(id), "Deleted message from "+current.Name, snapshot); err != nil {
		return fmt.Errorf("record deleted message: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete message: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit message delete: %w", err)
	}
	return nil
}

func restoreRevision(ctx context.Context, revisionID int64) error {
	adminContentMu.Lock()
	defer adminContentMu.Unlock()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin revision restore: %w", err)
	}
	defer tx.Rollback()

	var entityType, entityID string
	var snapshot []byte
	err = tx.QueryRowContext(ctx, `
		SELECT entity_type, entity_id, snapshot
		FROM admin_edit_revisions WHERE id = $1 FOR UPDATE`, revisionID,
	).Scan(&entityType, &entityID, &snapshot)
	if err != nil {
		return fmt.Errorf("load revision: %w", err)
	}

	switch entityType {
	case "site":
		if entityID != "1" {
			return fmt.Errorf("invalid site revision entity ID %q", entityID)
		}
		var updated SiteInfo
		if err := json.Unmarshal(snapshot, &updated); err != nil {
			return fmt.Errorf("decode site revision: %w", err)
		}
		updated.Courses = fillMissingCourseDetails(updated.Courses)
		if err := validateSiteInfo(updated); err != nil {
			return fmt.Errorf("validate site revision: %w", err)
		}

		var current []byte
		if err := tx.QueryRowContext(ctx, `SELECT snapshot FROM site_content WHERE id = 1 FOR UPDATE`).Scan(&current); err != nil {
			return fmt.Errorf("read current site content: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO admin_edit_revisions (entity_type, entity_id, label, snapshot)
			VALUES ('site', '1', 'Website content (before restore)', $1::jsonb)`, current); err != nil {
			return fmt.Errorf("record current site content: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE site_content SET snapshot = $1::jsonb, updated_at = now() WHERE id = 1`, snapshot); err != nil {
			return fmt.Errorf("restore site content: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit site content restore: %w", err)
		}
		replaceSite(updated)
	case "testimonial":
		var updated testimonialSnapshot
		if err := json.Unmarshal(snapshot, &updated); err != nil {
			return fmt.Errorf("decode testimonial revision: %w", err)
		}
		if fmt.Sprint(updated.ID) != entityID {
			return fmt.Errorf("testimonial revision ID mismatch")
		}
		var current testimonialSnapshot
		err := tx.QueryRowContext(ctx, `
			SELECT id, name, COALESCE(email, ''), course, quote, rating, profile_image, profile_image_type, is_public
			FROM testimonials WHERE id = $1 FOR UPDATE`, updated.ID,
		).Scan(&current.ID, &current.Name, &current.Email, &current.Course, &current.Quote, &current.Rating, &current.ProfileImage, &current.ProfileImageType, &current.IsPublic)
		if errors.Is(err, sql.ErrNoRows) {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO testimonials (id, name, email, course, quote, rating, profile_image, profile_image_type, is_public)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
				updated.ID, updated.Name, updated.Email, updated.Course, updated.Quote, updated.Rating, updated.ProfileImage, updated.ProfileImageType, updated.IsPublic); err != nil {
				return fmt.Errorf("restore deleted testimonial: %w", err)
			}
			if err := tx.Commit(); err != nil {
				return fmt.Errorf("commit deleted testimonial restore: %w", err)
			}
			return nil
		}
		if err != nil {
			return fmt.Errorf("load current testimonial: %w", err)
		}
		currentSnapshot, err := json.Marshal(current)
		if err != nil {
			return fmt.Errorf("encode current testimonial: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO admin_edit_revisions (entity_type, entity_id, label, snapshot)
			VALUES ('testimonial', $1, $2, $3::jsonb)`, entityID, "Testimonial (before restore): "+current.Name, currentSnapshot); err != nil {
			return fmt.Errorf("record current testimonial: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE testimonials
			SET name = $1, email = $2, course = $3, quote = $4, rating = $5, profile_image = $6, profile_image_type = $7, is_public = $8
			WHERE id = $9`,
			updated.Name, updated.Email, updated.Course, updated.Quote, updated.Rating, updated.ProfileImage, updated.ProfileImageType, updated.IsPublic, updated.ID); err != nil {
			return fmt.Errorf("restore testimonial: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit testimonial restore: %w", err)
		}
	case "application":
		var updated applicationSnapshot
		if err := json.Unmarshal(snapshot, &updated); err != nil {
			return fmt.Errorf("decode application revision: %w", err)
		}
		if fmt.Sprint(updated.ID) != entityID {
			return fmt.Errorf("application revision ID mismatch")
		}
		var current applicationSnapshot
		err := tx.QueryRowContext(ctx, `
			SELECT id, name, COALESCE(email, ''), phone, age, course, location, profile_image, profile_image_type, created_at
			FROM applications WHERE id = $1 FOR UPDATE`, updated.ID,
		).Scan(&current.ID, &current.Name, &current.Email, &current.Phone, &current.Age,
			&current.Course, &current.Location, &current.ProfileImage, &current.ProfileImageType, &current.CreatedAt)
		if errors.Is(err, sql.ErrNoRows) {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO applications (id, name, email, phone, age, course, location, profile_image, profile_image_type, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
				updated.ID, updated.Name, updated.Email, updated.Phone, updated.Age,
				updated.Course, updated.Location, updated.ProfileImage, updated.ProfileImageType, updated.CreatedAt); err != nil {
				return fmt.Errorf("restore deleted application: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("load current application: %w", err)
		} else {
			currentSnapshot, err := json.Marshal(current)
			if err != nil {
				return fmt.Errorf("encode current application: %w", err)
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO admin_edit_revisions (entity_type, entity_id, label, snapshot)
				VALUES ('application', $1, $2, $3::jsonb)`,
				entityID, "Application (before restore): "+current.Name, currentSnapshot); err != nil {
				return fmt.Errorf("record current application: %w", err)
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE applications
				SET name = $1, email = $2, phone = $3, age = $4, course = $5, location = $6,
				    profile_image = $7, profile_image_type = $8, created_at = $9
				WHERE id = $10`,
				updated.Name, updated.Email, updated.Phone, updated.Age, updated.Course,
				updated.Location, updated.ProfileImage, updated.ProfileImageType, updated.CreatedAt, updated.ID); err != nil {
				return fmt.Errorf("restore application: %w", err)
			}
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit application restore: %w", err)
		}
	case "subscriber":
		var updated subscriberSnapshot
		if err := json.Unmarshal(snapshot, &updated); err != nil {
			return fmt.Errorf("decode subscriber revision: %w", err)
		}
		if fmt.Sprint(updated.ID) != entityID {
			return fmt.Errorf("subscriber revision ID mismatch")
		}
		var current subscriberSnapshot
		err := tx.QueryRowContext(ctx, `
			SELECT id, COALESCE(email, ''), created_at
			FROM subscribers WHERE id = $1 FOR UPDATE`, updated.ID,
		).Scan(&current.ID, &current.Email, &current.CreatedAt)
		if errors.Is(err, sql.ErrNoRows) {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO subscribers (id, email, created_at)
				VALUES ($1, $2, $3)`, updated.ID, updated.Email, updated.CreatedAt); err != nil {
				return fmt.Errorf("restore deleted subscriber: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("load current subscriber: %w", err)
		} else {
			currentSnapshot, err := json.Marshal(current)
			if err != nil {
				return fmt.Errorf("encode current subscriber: %w", err)
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO admin_edit_revisions (entity_type, entity_id, label, snapshot)
				VALUES ('subscriber', $1, $2, $3::jsonb)`,
				entityID, "Newsletter subscriber (before restore): "+current.Email, currentSnapshot); err != nil {
				return fmt.Errorf("record current subscriber: %w", err)
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE subscribers SET email = $1, created_at = $2 WHERE id = $3`,
				updated.Email, updated.CreatedAt, updated.ID); err != nil {
				return fmt.Errorf("restore subscriber: %w", err)
			}
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit subscriber restore: %w", err)
		}
	case "message":
		var updated messageSnapshot
		if err := json.Unmarshal(snapshot, &updated); err != nil {
			return fmt.Errorf("decode message revision: %w", err)
		}
		if fmt.Sprint(updated.ID) != entityID {
			return fmt.Errorf("message revision ID mismatch")
		}
		var current messageSnapshot
		err := tx.QueryRowContext(ctx, `
			SELECT id, COALESCE(name, ''), COALESCE(email, ''), COALESCE(phone, ''),
			       COALESCE(interest, ''), COALESCE(message, ''), image, image_type, created_at
			FROM messages WHERE id = $1 FOR UPDATE`, updated.ID,
		).Scan(&current.ID, &current.Name, &current.Email, &current.Phone,
			&current.Interest, &current.Message, &current.Image, &current.ImageType, &current.CreatedAt)
		if errors.Is(err, sql.ErrNoRows) {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO messages (id, name, email, phone, interest, message, image, image_type, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
				updated.ID, updated.Name, updated.Email, updated.Phone, updated.Interest,
				updated.Message, updated.Image, updated.ImageType, updated.CreatedAt); err != nil {
				return fmt.Errorf("restore deleted message: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("load current message: %w", err)
		} else {
			currentSnapshot, err := json.Marshal(current)
			if err != nil {
				return fmt.Errorf("encode current message: %w", err)
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO admin_edit_revisions (entity_type, entity_id, label, snapshot)
				VALUES ('message', $1, $2, $3::jsonb)`,
				entityID, "Message (before restore) from "+current.Name, currentSnapshot); err != nil {
				return fmt.Errorf("record current message: %w", err)
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE messages
				SET name = $1, email = $2, phone = $3, interest = $4, message = $5,
				    image = $6, image_type = $7, created_at = $8
				WHERE id = $9`,
				updated.Name, updated.Email, updated.Phone, updated.Interest,
				updated.Message, updated.Image, updated.ImageType, updated.CreatedAt, updated.ID); err != nil {
				return fmt.Errorf("restore message: %w", err)
			}
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit message restore: %w", err)
		}
	default:
		return fmt.Errorf("unsupported revision type %q", entityType)
	}
	return nil
}

type editRevision struct {
	ID        int64
	EntityID  string
	Label     string
	CreatedAt string
}

func loadEditRevisions(ctx context.Context, before int64) ([]editRevision, bool, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, entity_id, label, created_at
		FROM admin_edit_revisions
		WHERE $1 = 0 OR id < $1
		ORDER BY id DESC
		LIMIT 101`, before)
	if err != nil {
		return nil, false, fmt.Errorf("load edit history: %w", err)
	}
	defer rows.Close()

	var revisions []editRevision
	for rows.Next() {
		var revision editRevision
		var createdAt sql.NullTime
		if err := rows.Scan(&revision.ID, &revision.EntityID, &revision.Label, &createdAt); err != nil {
			return nil, false, fmt.Errorf("scan edit history: %w", err)
		}
		if createdAt.Valid {
			revision.CreatedAt = createdAt.Time.Format("Jan 02, 2006 3:04 PM")
		}
		revisions = append(revisions, revision)
	}
	if err := rows.Err(); err != nil {
		return nil, false, fmt.Errorf("iterate edit history: %w", err)
	}
	hasMore := len(revisions) > 100
	if hasMore {
		revisions = revisions[:100]
	}
	return revisions, hasMore, nil
}

func deleteEditRevision(ctx context.Context, revisionID int64) error {
	if revisionID < 1 {
		return errors.New("invalid revision ID")
	}

	result, err := db.ExecContext(ctx, `DELETE FROM admin_edit_revisions WHERE id = $1`, revisionID)
	if err != nil {
		return fmt.Errorf("delete edit history revision: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted edit history revision: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
