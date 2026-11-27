package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAdminAssistantRequiresAuthentication(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/admin/assistant/chat", strings.NewReader(
		`{"messages":[{"sender":"user","text":"Draft a testimonial"}]}`,
	))
	response := httptest.NewRecorder()

	AdminAssistantChatHandler(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if got := response.Header().Get("Location"); got != "/admin/login" {
		t.Errorf("redirect = %q, want /admin/login", got)
	}
}

func TestAdminAssistantPageRequiresAuthentication(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/admin/assistant", nil)
	response := httptest.NewRecorder()

	AdminAssistantHandler(response, request)

	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/admin/login" {
		t.Fatalf("page response = %d, redirect %q, want sign-in redirect", response.Code, response.Header().Get("Location"))
	}
}

func TestAdminAssistantPageRendersForAuthenticatedAdmin(t *testing.T) {
	token := "admin-assistant-page-test-session"
	adminSessions.Lock()
	adminSessions.expiries[token] = time.Now().Add(time.Hour)
	adminSessions.Unlock()
	t.Cleanup(func() {
		adminSessions.Lock()
		delete(adminSessions.expiries, token)
		adminSessions.Unlock()
	})
	loadAdminPages()

	request := httptest.NewRequest(http.MethodGet, "/admin/assistant", nil)
	request.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
	response := httptest.NewRecorder()

	AdminAssistantHandler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, want := range []string{
		"AI Assistant",
		"Drafting only",
		"genuine learner feedback",
		"Draft a review request",
	} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("admin assistant page does not include %q", want)
		}
	}
}

func TestAdminAssistantChatUsesPublicContextAndDraftOnlyPolicy(t *testing.T) {
	originalDB := db
	db = nil
	t.Cleanup(func() { db = originalDB })
	t.Setenv("GEMINI_API_KEY", "test-api-key")

	token := "admin-assistant-test-session"
	adminSessions.Lock()
	adminSessions.expiries[token] = time.Now().Add(time.Hour)
	adminSessions.Unlock()
	t.Cleanup(func() {
		adminSessions.Lock()
		delete(adminSessions.expiries, token)
		adminSessions.Unlock()
	})

	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload geminiRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode provider request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if payload.Store {
			t.Error("admin assistant enabled Gemini interaction storage")
		}
		if !strings.Contains(payload.SystemInstruction, "cannot access private admin records") ||
			!strings.Contains(payload.SystemInstruction, "Never create a fabricated testimonial") ||
			!strings.Contains(payload.SystemInstruction, "Structure replies for easy scanning") {
			t.Error("admin assistant prompt omitted its data-access or testimonial safeguards")
		}
		if !strings.Contains(payload.SystemInstruction, "Public website information (JSON):") {
			t.Error("admin assistant prompt omitted public site context")
		}
		if len(payload.Input) != 1 || len(payload.Input[0].Content) != 1 ||
			payload.Input[0].Content[0].Text != "Polish this genuine learner feedback." {
			t.Errorf("provider input = %#v, want the administrator's chat message", payload.Input)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"steps":[{"type":"model_output","content":[{"type":"text","text":"Please provide the genuine learner feedback, without identifying details."}]}]}`))
	}))
	defer provider.Close()

	request := httptest.NewRequest(http.MethodPost, "/admin/assistant/chat", strings.NewReader(
		`{"messages":[{"sender":"user","text":"Polish this genuine learner feedback."}]}`,
	))
	request.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
	response := httptest.NewRecorder()
	handleAdminAssistantChatHandler(response, request, provider.Client(), provider.URL)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if got := response.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	var result chatResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode admin assistant response: %v", err)
	}
	if result.Reply != "Please provide the genuine learner feedback, without identifying details." {
		t.Errorf("reply = %q, want provider reply", result.Reply)
	}
}
