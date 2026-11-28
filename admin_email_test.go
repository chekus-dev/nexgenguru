package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRedactVisitorContactDetails(t *testing.T) {
	message := "Hi, I am Jane Doe. Contact me at jane@example.com or +1 (555) 234-5678; another address is other@example.org."
	redacted := redactVisitorContactDetails(message, "Jane Doe", "jane@example.com", "+1 (555) 234-5678")
	for _, privateValue := range []string{"Jane Doe", "jane@example.com", "other@example.org", "234-5678"} {
		if strings.Contains(redacted, privateValue) {
			t.Errorf("redacted message still contains %q: %s", privateValue, redacted)
		}
	}
}

func TestParseAdminEmailDraftAcceptsJSONCodeFence(t *testing.T) {
	draft, err := parseAdminEmailDraft("```json\n{\"subject\":\"Course update\",\"body\":\"New classes are available.\"}\n```", true)
	if err != nil {
		t.Fatalf("parseAdminEmailDraft() error = %v", err)
	}
	if draft.Subject != "Course update" || draft.Body != "New classes are available." {
		t.Errorf("draft = %+v, want the fenced JSON content", draft)
	}
}

func TestParseAdminEmailDraftAcceptsJSONWithSurroundingText(t *testing.T) {
	response := "Here is the draft:\n```json\n{\"subject\":\"Course update\",\"body\":\"New {AI} classes are available.\"}\n```\n"
	draft, err := parseAdminEmailDraft(response, true)
	if err != nil {
		t.Fatalf("parseAdminEmailDraft() error = %v", err)
	}
	if draft.Subject != "Course update" || draft.Body != "New {AI} classes are available." {
		t.Errorf("draft = %+v, want the JSON object from the response", draft)
	}
}

func TestParseAdminEmailDraftRejectsNonJSONOutput(t *testing.T) {
	for _, response := range []string{
		"```yaml\nsubject: Update\nbody: Details\n```",
		"Gemini could not create a draft.",
	} {
		if _, err := parseAdminEmailDraft(response, true); err == nil {
			t.Errorf("parseAdminEmailDraft(%q) error = nil, want invalid response", response)
		}
	}
}

func TestParseAdminNewsletterDraftAcceptsLabeledPlainText(t *testing.T) {
	response := "```text\nSUBJECT: Updates on new courses\nBODY:\nExplore our latest courses.\nApplications are now open.\n```"
	draft, err := parseAdminNewsletterDraft(response)
	if err != nil {
		t.Fatalf("parseAdminNewsletterDraft() error = %v", err)
	}
	if draft.Subject != "Updates on new courses" || draft.Body != "Explore our latest courses.\nApplications are now open." {
		t.Errorf("draft = %+v, want the labeled newsletter content", draft)
	}
}

func TestAdminEmailReplyResponseFormat(t *testing.T) {
	format := adminEmailReplyResponseFormat()
	if format.Type != "text" || format.MimeType != "application/json" || format.Schema.Type != "object" {
		t.Fatalf("format = %+v, want JSON object response", format)
	}
	if len(format.Schema.Required) != 1 || format.Schema.Required[0] != "body" {
		t.Errorf("required = %v, want [body]", format.Schema.Required)
	}
	if format.Schema.Properties["body"].Type != "string" {
		t.Errorf("body schema = %+v, want string", format.Schema.Properties["body"])
	}
}

func TestRequestGeminiTextSendsStatelessRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("x-goog-api-key"); got != "test-gemini-key" {
			t.Errorf("Gemini key header = %q, want configured key", got)
		}
		if got := r.Header.Get("Api-Revision"); got != "2026-05-20" {
			t.Errorf("Api-Revision = %q, want pinned API revision", got)
		}
		var payload geminiRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode Gemini request: %v", err)
			http.Error(w, "invalid", http.StatusBadRequest)
			return
		}
		if payload.Store {
			t.Error("Gemini draft request enabled storage")
		}
		if payload.Model != "test-model" || len(payload.Input) != 1 || payload.Input[0].Type != "user_input" || len(payload.Input[0].Content) != 1 || payload.Input[0].Content[0].Text != "Visitor inquiry." {
			t.Errorf("request model/input = %q/%d, want test-model/1", payload.Model, len(payload.Input))
		}
		if payload.SystemInstruction != "Draft only." || payload.GenerationConfig.MaxOutputTokens != 800 {
			t.Errorf("instructions/output limit = %q/%d, want Draft only./800", payload.SystemInstruction, payload.GenerationConfig.MaxOutputTokens)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"steps":[{"type":"model_output","content":[{"type":"text","text":"{\"body\":\"Thank you for contacting us.\"}"}]}]}`))
	}))
	defer server.Close()

	payload := geminiRequest{
		Model:             "test-model",
		SystemInstruction: "Draft only.",
		Store:             false,
		Input: []geminiInputStep{{
			Type:    "user_input",
			Content: []geminiInputContent{{Type: "text", Text: "Visitor inquiry."}},
		}},
	}
	payload.GenerationConfig.MaxOutputTokens = 800
	reply, err := requestGeminiText(context.Background(), server.Client(), server.URL, "test-gemini-key", payload)
	if err != nil {
		t.Fatalf("requestGeminiText() error = %v", err)
	}
	if reply != `{"body":"Thank you for contacting us."}` {
		t.Errorf("reply = %q, want generated draft JSON", reply)
	}
}

func TestGeminiAdminErrorMessageReportsMissingKey(t *testing.T) {
	if got := geminiAdminErrorMessage(errGeminiKeyMissing); got != "AI drafting is not configured. Set GEMINI_API_KEY on the server." {
		t.Errorf("geminiAdminErrorMessage() = %q, want missing-key guidance", got)
	}
}

func TestGeminiAdminErrorMessageExplainsQuotaAndOverload(t *testing.T) {
	quotaError := geminiHTTPStatusError{StatusCode: http.StatusTooManyRequests, Status: "RESOURCE_EXHAUSTED"}
	if got := geminiAdminErrorMessage(quotaError); !strings.Contains(got, "free-tier quota or rate limit") {
		t.Errorf("quota error message = %q, want free-tier quota guidance", got)
	}

	overloadError := geminiHTTPStatusError{StatusCode: http.StatusServiceUnavailable}
	if got := geminiAdminErrorMessage(overloadError); !strings.Contains(got, "temporarily busy") {
		t.Errorf("overload message = %q, want temporary busy guidance", got)
	}
}

func TestAdminEmailHandlersRequireAuthentication(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		handler http.HandlerFunc
	}{
		{"application welcome draft", "/admin/applications/1/welcome-draft", AdminApplicationWelcomeDraftHandler},
		{"reply draft", "/admin/messages/1/draft", AdminMessageReplyDraftHandler},
		{"newsletter draft", "/admin/newsletter/draft", AdminNewsletterDraftHandler},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(""))
			if strings.Contains(tt.path, "/messages/") {
				request.SetPathValue("id", "1")
			}
			response := httptest.NewRecorder()
			tt.handler(response, request)
			if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/admin/login" {
				t.Errorf("response = %d, location %q; want login redirect", response.Code, response.Header().Get("Location"))
			}
		})
	}
}

func TestAdminEmailPagesRenderAssistantForms(t *testing.T) {
	loadAdminPages()
	createdAt := time.Date(2026, time.January, 2, 15, 4, 0, 0, time.UTC)

	t.Run("visitor replies", func(t *testing.T) {
		messages := []struct {
			ID           int
			Name         string
			Email        string
			Phone        string
			Interest     string
			Message      string
			ReplySubject string
			HasImage     bool
			CreatedAt    time.Time
		}{{
			ID:           1,
			Name:         "Visitor",
			Email:        "visitor@example.com",
			Interest:     "Courses",
			Message:      "Please tell me about your courses.",
			ReplySubject: "Re: Courses",
			CreatedAt:    createdAt,
		}}
		response := httptest.NewRecorder()
		renderAdmin(response, "messages", http.StatusOK, map[string]interface{}{
			"LoggedIn":        true,
			"Messages":        messages,
			"EmailDraftReady": true,
		})
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Draft reply with AI") || !strings.Contains(response.Body.String(), "Copy reply draft") {
			t.Fatalf("messages page response = %d, body contains draft controls = %t", response.Code, strings.Contains(response.Body.String(), "Copy reply draft"))
		}
	})

	t.Run("newsletter drafting", func(t *testing.T) {
		subscribers := []struct {
			ID        int
			Email     string
			CreatedAt time.Time
		}{{ID: 1, Email: "subscriber@example.com", CreatedAt: createdAt}}
		response := httptest.NewRecorder()
		renderAdmin(response, "subscribers", http.StatusOK, map[string]interface{}{
			"LoggedIn":        true,
			"Subscribers":     subscribers,
			"SubscriberCount": 1,
			"EmailDraftReady": true,
		})
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Copy newsletter draft") || strings.Contains(response.Body.String(), "Send newsletter") {
			t.Fatalf("subscribers page response = %d, body contains draft-only controls = %t", response.Code, strings.Contains(response.Body.String(), "Copy newsletter draft"))
		}
	})

	t.Run("application welcome drafting", func(t *testing.T) {
		applications := []struct {
			ID              int
			Name            string
			Email           string
			Phone           string
			Age             int
			Course          string
			Location        string
			HasProfileImage bool
			CreatedAt       time.Time
		}{{
			ID:        1,
			Name:      "Applicant",
			Email:     "applicant@example.com",
			Course:    "Graphic Design & Digital Branding",
			CreatedAt: createdAt,
		}}
		response := httptest.NewRecorder()
		renderAdmin(response, "applications", http.StatusOK, map[string]interface{}{
			"LoggedIn":         true,
			"Applications":     applications,
			"EmailDraftReady": true,
		})
		body := response.Body.String()
		if response.Code != http.StatusOK ||
			!strings.Contains(body, "/admin/applications/1/welcome-draft") ||
			!strings.Contains(body, "Copy welcome message") ||
			!strings.Contains(body, "current course availability must be confirmed") {
			t.Fatalf("applications page response = %d, contains welcome drafting controls = %t", response.Code, strings.Contains(body, "Copy welcome message"))
		}
	})
}
