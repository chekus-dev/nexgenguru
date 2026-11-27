package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type failingTestimonialsConnector struct{}

func (failingTestimonialsConnector) Connect(context.Context) (driver.Conn, error) {
	return failingTestimonialsConn{}, nil
}

func (failingTestimonialsConnector) Driver() driver.Driver {
	return failingTestimonialsDriver{}
}

type failingTestimonialsDriver struct{}

func (failingTestimonialsDriver) Open(string) (driver.Conn, error) {
	return failingTestimonialsConn{}, nil
}

type failingTestimonialsConn struct{}

func (failingTestimonialsConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unsupported")
}

func (failingTestimonialsConn) Close() error {
	return nil
}

func (failingTestimonialsConn) Begin() (driver.Tx, error) {
	return nil, errors.New("unsupported")
}

func (failingTestimonialsConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return nil, errors.New("test query failure")
}

func TestBuildPublicChatKnowledgeContinuesWhenTestimonialsUnavailable(t *testing.T) {
	originalDB := db
	testDB := sql.OpenDB(failingTestimonialsConnector{})
	db = testDB
	t.Cleanup(func() {
		_ = testDB.Close()
		db = originalDB
	})

	knowledge := buildPublicChatKnowledge(context.Background())
	if knowledge.Company != currentSite().Company {
		t.Errorf("company = %q, want site information to remain available", knowledge.Company)
	}
	if len(knowledge.Testimonials) != 0 {
		t.Errorf("testimonials = %#v, want unavailable testimonials omitted", knowledge.Testimonials)
	}
}

func TestHandleGeminiChatSendsHistoryAndReturnsReply(t *testing.T) {
	originalDB := db
	db = nil
	t.Cleanup(func() { db = originalDB })
	t.Setenv("GEMINI_API_KEY", "test-api-key")
	t.Setenv("GEMINI_MODEL", "paid-model-override")

	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("provider method = %q, want POST", r.Method)
		}
		if got := r.Header.Get("x-goog-api-key"); got != "test-api-key" {
			t.Errorf("provider API key = %q, want configured key", got)
		}

		var payload geminiRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode provider request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if payload.Model != defaultGeminiModel {
			t.Errorf("model = %q, want free-tier model %q", payload.Model, defaultGeminiModel)
		}
		if payload.Store {
			t.Error("Gemini request enabled interaction storage")
		}
		if payload.GenerationConfig.MaxOutputTokens != 512 {
			t.Errorf("max_output_tokens = %d, want 512", payload.GenerationConfig.MaxOutputTokens)
		}
		if len(payload.Input) != 3 {
			t.Errorf("input steps = %d, want 3", len(payload.Input))
		} else {
			wantTypes := []string{"user_input", "model_output", "user_input"}
			wantTexts := []string{"Hi", "Hello", "What courses do you offer?"}
			for i, step := range payload.Input {
				if step.Type != wantTypes[i] {
					t.Errorf("input step %d type = %q, want %q", i, step.Type, wantTypes[i])
				}
				if len(step.Content) != 1 || step.Content[0].Text != wantTexts[i] {
					t.Errorf("input step %d content = %#v, want %q", i, step.Content, wantTexts[i])
				}
			}
		}
		if !strings.Contains(payload.SystemInstruction, "Public website information (JSON):") {
			t.Error("system instruction omitted public website knowledge")
		}
		if !strings.Contains(payload.SystemInstruction, "NexGen Guru") {
			t.Error("system instruction omitted the site identity")
		}
		if !strings.Contains(payload.SystemInstruction, `"Course of interest"`) ||
			!strings.Contains(payload.SystemInstruction, `"optional_fields":["Email address","Profile picture"]`) {
			t.Error("system instruction omitted public form field guidance")
		}
		if !strings.Contains(payload.SystemInstruction, "do not claim no testimonials exist") {
			t.Error("system instruction should avoid claiming reviews are absent when none are available")
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"steps":[{"type":"model_output","content":[{"type":"text","text":"Here are our courses."}]}]}`))
	}))
	defer provider.Close()

	request := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(
		`{"messages":[{"sender":"user","text":"Hi"},{"sender":"assistant","text":"Hello"},{"sender":"user","text":"What courses do you offer?"}]}`,
	))
	response := httptest.NewRecorder()
	handleGeminiChat(response, request, provider.Client(), provider.URL)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if got := response.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	var result chatResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode chat response: %v", err)
	}
	if result.Reply != "Here are our courses." {
		t.Errorf("reply = %q, want a generated response", result.Reply)
	}
}

func TestHandleGeminiChatRejectsInvalidHistory(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "test-api-key")
	request := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(
		`{"messages":[{"sender":"assistant","text":"Not a user question"}]}`,
	))
	response := httptest.NewRecorder()
	handleGeminiChat(response, request, http.DefaultClient, "http://127.0.0.1:1")

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestHandleGeminiChatReportsMissingConfiguration(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	request := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(
		`{"messages":[{"sender":"user","text":"Hello"}]}`,
	))
	response := httptest.NewRecorder()
	handleGeminiChat(response, request, http.DefaultClient, "http://127.0.0.1:1")

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
	if !strings.Contains(response.Body.String(), "GEMINI_API_KEY") || !strings.Contains(response.Body.String(), "restart the app") {
		t.Errorf("error response = %q, want configuration guidance", response.Body.String())
	}
}

func TestHandleGeminiChatHandlesProviderFailure(t *testing.T) {
	originalDB := db
	db = nil
	t.Cleanup(func() { db = originalDB })
	t.Setenv("GEMINI_API_KEY", "test-api-key")

	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "model temporarily at capacity", http.StatusServiceUnavailable)
	}))
	defer provider.Close()

	request := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(
		`{"messages":[{"sender":"user","text":"Hello"}]}`,
	))
	response := httptest.NewRecorder()
	handleGeminiChat(response, request, provider.Client(), provider.URL)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
	if !strings.Contains(response.Body.String(), "temporarily busy") {
		t.Errorf("error response = %q, want a user-facing capacity error", response.Body.String())
	}
}

func TestHandleGeminiChatExplainsQuotaLimit(t *testing.T) {
	originalDB := db
	db = nil
	t.Cleanup(func() { db = originalDB })
	t.Setenv("GEMINI_API_KEY", "test-api-key")

	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"status":"RESOURCE_EXHAUSTED"}}`))
	}))
	defer provider.Close()

	request := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(
		`{"messages":[{"sender":"user","text":"Hello"}]}`,
	))
	response := httptest.NewRecorder()
	handleGeminiChat(response, request, provider.Client(), provider.URL)

	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusTooManyRequests)
	}
	if !strings.Contains(response.Body.String(), "free-tier quota or rate limit") {
		t.Errorf("error response = %q, want free-tier quota guidance", response.Body.String())
	}
}
