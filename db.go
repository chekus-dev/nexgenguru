package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

type databasePoolConfig struct {
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifetime time.Duration
}

func databasePoolConfigFromEnv() (databasePoolConfig, error) {
	config := databasePoolConfig{
		maxOpenConns:    10,
		maxIdleConns:    5,
		connMaxLifetime: 30 * time.Minute,
	}

	if value := strings.TrimSpace(os.Getenv("DB_MAX_OPEN_CONNS")); value != "" {
		maxOpenConns, err := strconv.Atoi(value)
		if err != nil || maxOpenConns < 1 {
			return databasePoolConfig{}, errors.New("DB_MAX_OPEN_CONNS must be a positive integer")
		}
		config.maxOpenConns = maxOpenConns
	}
	if value := strings.TrimSpace(os.Getenv("DB_MAX_IDLE_CONNS")); value != "" {
		maxIdleConns, err := strconv.Atoi(value)
		if err != nil || maxIdleConns < 0 {
			return databasePoolConfig{}, errors.New("DB_MAX_IDLE_CONNS must be a non-negative integer")
		}
		config.maxIdleConns = maxIdleConns
	}
	if value := strings.TrimSpace(os.Getenv("DB_CONN_MAX_LIFETIME")); value != "" {
		connMaxLifetime, err := time.ParseDuration(value)
		if err != nil || connMaxLifetime <= 0 {
			return databasePoolConfig{}, errors.New("DB_CONN_MAX_LIFETIME must be a positive duration such as 30m")
		}
		config.connMaxLifetime = connMaxLifetime
	}
	if config.maxIdleConns > config.maxOpenConns {
		return databasePoolConfig{}, errors.New("DB_MAX_IDLE_CONNS cannot exceed DB_MAX_OPEN_CONNS")
	}

	return config, nil
}

func connectDB() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set in .env file")
	}

	poolConfig, err := databasePoolConfigFromEnv()
	if err != nil {
		return err
	}

	db, err = sql.Open("pgx", url)
	if err != nil {
		return err
	}

	db.SetMaxOpenConns(poolConfig.maxOpenConns)
	db.SetMaxIdleConns(poolConfig.maxIdleConns)
	db.SetConnMaxLifetime(poolConfig.connMaxLifetime)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	log.Println("Connecting to database...")
	if err := db.PingContext(ctx); err != nil {
		if closeErr := db.Close(); closeErr != nil {
			db = nil
			return errors.Join(err, fmt.Errorf("close database pool after failed connection: %w", closeErr))
		}
		db = nil
		return err
	}
	log.Println("✅ Successfully connected to the database!")
	return nil
}

// --- APPLICATIONS ---
func saveApplication(ctx context.Context, a Application) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	_, err := db.ExecContext(ctx,
		`INSERT INTO applications (name, email, phone, age, course, location, profile_image, profile_image_type)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		a.Name, a.Email, a.Phone, a.Age, a.Course, a.Location, a.ProfileImage, a.ProfileImageType)

	if err != nil {
		log.Printf("SQL Error (applications): %v\n", err)
	}
	return err
}

// --- CONTACT MESSAGES ---
type ContactMessage struct {
	Name, Email, Phone, Interest, Message string
	Image                                  []byte
	ImageType                              string
}

func saveMessage(ctx context.Context, m ContactMessage) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	_, err := db.ExecContext(ctx,
		`INSERT INTO messages (name, email, phone, interest, message, image, image_type)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		m.Name, m.Email, m.Phone, m.Interest, m.Message, m.Image, m.ImageType)

	if err != nil {
		log.Printf("SQL Error (messages): %v\n", err)
	}
	return err
}

// --- NEWSLETTER SUBSCRIBERS ---
func saveSubscriber(ctx context.Context, email string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// The "ON CONFLICT DO NOTHING" prevents errors if the email already exists.
	_, err := db.ExecContext(ctx,
		`INSERT INTO subscribers (email) VALUES ($1) ON CONFLICT (email) DO NOTHING`,
		email)

	if err != nil {
		log.Printf("SQL Error (subscribers): %v\n", err)
	}
	return err
}

func saveTestimonial(ctx context.Context, t Testimonial) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	_, err := db.ExecContext(ctx,
		`INSERT INTO testimonials (name, email, course, quote, rating, profile_image, profile_image_type)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		t.Name, t.Email, t.Course, t.Quote, t.Rating, t.ProfileImage, t.ProfileImageType)

	if err != nil {
		log.Printf("SQL Error (testimonials): %v\n", err)
	}
	return err
}

// --- FETCH TESTIMONIALS (NEW) ---
// getTestimonials retrieves all public testimonials from the database,
// ordered by the most recent first.
func getTestimonials(ctx context.Context) ([]Testimonial, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := db.QueryContext(ctx,
		`SELECT id, name, course, quote, rating, profile_image, profile_image_type
		 FROM testimonials 
		 WHERE is_public = true 
		 ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var testimonials []Testimonial
	for rows.Next() {
		var t Testimonial
		if err := rows.Scan(&t.ID, &t.Name, &t.Course, &t.Quote, &t.Rating, &t.ProfileImage, &t.ProfileImageType); err != nil {
			return nil, err
		}
		testimonials = append(testimonials, t)
	}

	// Check for errors from iterating over rows
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return testimonials, nil
}
