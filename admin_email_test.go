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

func TestSendGridSendUsesSeparatePersonalizationsAndUnsubscribeTracking(t *testing.T) {
	var received sendGridPayload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v3/mail/send" {
			t.Errorf("request = %s %s, want POST /v3/mail/send", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-sendgrid-key" {
			t.Errorf("Authorization = %q, want configured API key", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode SendGrid request: %v", err)
			http.Error(w, "invalid", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	config := sendGridConfig{
		APIKey:             "test-sendgrid-key",
		FromEmail:          "team@example.com",
		FromName:           "NexGen Guru",
		UnsubscribeGroupID: 73,
	}
	accepted, err := sendGridSend(context.Background(), server.Client(), server.URL+"/v3/mail/send", config, []string{
		"one@example.com",
		"two@example.com",
	}, "Course update", "New course information.", true)
	if err != nil {
		t.Fatalf("sendGridSend() error = %v", err)
	}
	if accepted != 2 {
		t.Fatalf("accepted = %d, want 2", accepted)
	}
	if len(received.Personalizations) != 2 {
		t.Fatalf("personalizations = %d, want one per recipient", len(received.Personalizations))
	}
	for i, want := range []string{"one@example.com", "two@example.com"} {
		if len(received.Personalizations[i].To) != 1 || received.Personalizations[i].To[0].Email != want {
			t.Errorf("personalization %d recipients = %#v, want only %q", i, received.Personalizations[i].To, want)
		}
	}
	if received.ASM == nil || received.ASM.GroupID != 73 {
		t.Errorf("ASM = %#v, want unsubscribe group 73", received.ASM)
	}
	if received.TrackingSettings == nil || !received.TrackingSettings.SubscriptionTracking.Enable {
		t.Fatalf("subscription tracking = %#v, want enabled", received.TrackingSettings)
	}
	if received.TrackingSettings.SubscriptionTracking.SubstitutionTag != unsubscribeURLTag {
		t.Errorf("unsubscribe substitution tag = %q, want %q", received.TrackingSettings.SubscriptionTracking.SubstitutionTag, unsubscribeURLTag)
	}
	if len(received.Content) != 1 || !strings.Contains(received.Content[0].Value, unsubscribeURLTag) {
		t.Errorf("newsletter content = %#v, want an unsubscribe link placeholder", received.Content)
	}
}

func TestSendGridSendDoesNotExposeProviderErrorBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "private provider detail", http.StatusUnauthorized)
	}))
	defer server.Close()

	config := sendGridConfig{APIKey: "test-key", FromEmail: "team@example.com"}
	accepted, err := sendGridSend(context.Background(), server.Client(), server.URL, config, []string{"visitor@example.com"}, "Re: question", "Thanks for writing.", false)
	if err == nil {
		t.Fatal("sendGridSend() error = nil, want provider failure")
	}
	if accepted != 0 {
		t.Errorf("accepted = %d, want 0", accepted)
	}
	if strings.Contains(err.Error(), "private provider detail") {
		t.Errorf("error exposed provider response body: %v", err)
	}
}

func TestRedactVisitorContactDetails(t *testing.T) {
	message := "Hi, I am Jane Doe. Contact me at jane@example.com or +1 (555) 234-5678; another address is other@example.org."
	redacted := redactVisitorContactDetails(message, "Jane Doe", "jane@example.com", "+1 (555) 234-5678")
	for _, privateValue := range []string{"Jane Doe", "jane@example.com", "other@example.org", "234-5678"} {
		if strings.Contains(redacted, privateValue) {
			t.Errorf("redacted message still contains %q: %s", privateValue, redacted)
		}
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

func TestAdminNewsletterSendRequiresExplicitConfirmation(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/admin/newsletter/send", strings.NewReader("subject=Update&body=Hello"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	addAdminTestSession(t, request)
	response := httptest.NewRecorder()

	AdminNewsletterSendHandler(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "confirm") {
		t.Errorf("response = %q, want explicit confirmation message", response.Body.String())
	}
}

func TestAdminEmailHandlersRequireAuthentication(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		handler http.HandlerFunc
	}{
		{"reply draft", "/admin/messages/1/draft", AdminMessageReplyDraftHandler},
		{"reply send", "/admin/messages/1/reply", AdminMessageReplySendHandler},
		{"newsletter draft", "/admin/newsletter/draft", AdminNewsletterDraftHandler},
		{"newsletter send", "/admin/newsletter/send", AdminNewsletterSendHandler},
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
			"LoggedIn":   true,
			"Messages":   messages,
			"EmailReady": true,
		})
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Draft reply with AI") {
			t.Fatalf("messages page response = %d, body contains assistant = %t", response.Code, strings.Contains(response.Body.String(), "Draft reply with AI"))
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
			"NewsletterReady": true,
			"EmailDraftReady": true,
		})
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Send newsletter") {
			t.Fatalf("subscribers page response = %d, body contains assistant = %t", response.Code, strings.Contains(response.Body.String(), "Send newsletter"))
		}
	})
}

func addAdminTestSession(t *testing.T, request *http.Request) {
	t.Helper()
	token, err := generateToken()
	if err != nil {
		t.Fatalf("generate admin session: %v", err)
	}
	adminSessions.Lock()
	adminSessions.expiries[token] = time.Now().Add(time.Hour)
	adminSessions.Unlock()
	t.Cleanup(func() {
		adminSessions.Lock()
		delete(adminSessions.expiries, token)
		adminSessions.Unlock()
	})
	request.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
}
