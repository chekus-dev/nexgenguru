package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadTestimonialProfileImage(t *testing.T) {
	tests := []struct {
		name        string
		content     []byte
		maxSize     int64
		wantType    string
		wantErrText string
	}{
		{name: "omitted picture", maxSize: 1 << 20},
		{name: "valid png", content: tinyPNG(t), maxSize: 1 << 20, wantType: "image/png"},
		{name: "invalid image", content: []byte("not an image"), maxSize: 1 << 20, wantErrText: "valid JPG or PNG"},
		{name: "oversized image", content: tinyPNG(t), maxSize: 1, wantErrText: "2 MB or smaller"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := multipartTestimonialRequest(t, tt.content)
			data, contentType, err := readTestimonialProfileImage(request, tt.maxSize)
			if tt.wantErrText != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErrText) {
					t.Fatalf("readTestimonialProfileImage() error = %v, want text %q", err, tt.wantErrText)
				}
				return
			}
			if err != nil {
				t.Fatalf("readTestimonialProfileImage() error = %v", err)
			}
			if tt.content == nil {
				if data != nil || contentType != "" {
					t.Errorf("omitted picture returned data or type: %d bytes, %q", len(data), contentType)
				}
				return
			}
			if contentType != tt.wantType {
				t.Errorf("content type = %q, want %q", contentType, tt.wantType)
			}
			if !bytes.Equal(data, tt.content) {
				t.Error("profile image bytes were not preserved")
			}
		})
	}
}

func TestReadApplicationProfileImage(t *testing.T) {
	content := tinyPNG(t)
	request := multipartImageRequest(t, "applicant_photo", content)

	data, contentType, err := readProfileImage(request, "applicant_photo", 1<<20)
	if err != nil {
		t.Fatalf("readProfileImage() error = %v", err)
	}
	if contentType != "image/png" {
		t.Errorf("content type = %q, want %q", contentType, "image/png")
	}
	if !bytes.Equal(data, content) {
		t.Error("profile image bytes were not preserved")
	}
}

func TestReadContactImage(t *testing.T) {
	content := tinyPNG(t)
	request := multipartImageRequest(t, "image", content)

	data, contentType, err := readProfileImage(request, "image", 1<<20)
	if err != nil {
		t.Fatalf("readProfileImage() error = %v", err)
	}
	if contentType != "image/png" {
		t.Errorf("content type = %q, want %q", contentType, "image/png")
	}
	if !bytes.Equal(data, content) {
		t.Error("contact image bytes were not preserved")
	}
}

func TestReadProfileImageWithoutMultipartForm(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/contact", strings.NewReader("message=hello"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	data, contentType, err := readProfileImage(request, "image", 1<<20)
	if err != nil {
		t.Fatalf("readProfileImage() error = %v", err)
	}
	if data != nil || contentType != "" {
		t.Errorf("missing image returned data or type: %d bytes, %q", len(data), contentType)
	}
}

func TestAdminTestimonialFromForm(t *testing.T) {
	tests := []struct {
		name        string
		form        string
		wantErrText string
		wantPublic  bool
	}{
		{
			name:       "valid public testimonial",
			form:       "name=Sam&email=sam%40example.com&course=Design&quote=Great+course&rating=5&is_public=true",
			wantPublic: true,
		},
		{
			name:        "rating must be numeric",
			form:        "name=Sam&course=Design&quote=Great+course&rating=excellent",
			wantErrText: "Rating must be a number",
		},
		{
			name:        "required content",
			form:        "name=Sam&course=Design&quote=&rating=5",
			wantErrText: "Name, course, review",
		},
		{
			name:        "rating must be in range",
			form:        "name=Sam&course=Design&quote=Great+course&rating=6",
			wantErrText: "rating from 1 to 5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/admin/testimonials/create", strings.NewReader(tt.form))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if err := request.ParseForm(); err != nil {
				t.Fatal(err)
			}
			testimonial, err := adminTestimonialFromForm(request)
			if tt.wantErrText != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErrText) {
					t.Fatalf("adminTestimonialFromForm() error = %v, want text %q", err, tt.wantErrText)
				}
				return
			}
			if err != nil {
				t.Fatalf("adminTestimonialFromForm() error = %v", err)
			}
			if testimonial.Name != "Sam" || testimonial.Email != "sam@example.com" || testimonial.Rating != 5 || testimonial.IsPublic != tt.wantPublic {
				t.Errorf("adminTestimonialFromForm() = %+v, unexpected fields", testimonial)
			}
		})
	}
}

func TestAdminTestimonialCreateRequiresAuthentication(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/admin/testimonials/create", strings.NewReader(
		"name=Sam&course=Design&quote=Great+course&rating=5",
	))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()

	AdminTestimonialCreateHandler(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("AdminTestimonialCreateHandler() status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/admin/login" {
		t.Errorf("AdminTestimonialCreateHandler() redirect = %q, want %q", location, "/admin/login")
	}
}

func TestAdminTestimonialProfileImageRequiresAuthentication(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/admin/testimonials/1/image", nil)
	request.SetPathValue("id", "1")
	response := httptest.NewRecorder()

	AdminTestimonialProfileImageHandler(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("AdminTestimonialProfileImageHandler() status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/admin/login" {
		t.Errorf("AdminTestimonialProfileImageHandler() redirect = %q, want %q", location, "/admin/login")
	}
}

func TestAdminApplicationProfileImageRequiresAuthentication(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/admin/applications/1/image", nil)
	request.SetPathValue("id", "1")
	response := httptest.NewRecorder()

	AdminApplicationProfileImageHandler(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("AdminApplicationProfileImageHandler() status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/admin/login" {
		t.Errorf("AdminApplicationProfileImageHandler() redirect = %q, want %q", location, "/admin/login")
	}
}

func TestAdminMessageImageRequiresAuthentication(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/admin/messages/1/image", nil)
	request.SetPathValue("id", "1")
	response := httptest.NewRecorder()

	AdminMessageImageHandler(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("AdminMessageImageHandler() status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/admin/login" {
		t.Errorf("AdminMessageImageHandler() redirect = %q, want %q", location, "/admin/login")
	}
}

func TestBlogPostRendersBodyHTML(t *testing.T) {
	loadPages()

	request := httptest.NewRequest(http.MethodGet, "/blog/"+posts[0].Slug, nil)
	request.SetPathValue("slug", posts[0].Slug)
	response := httptest.NewRecorder()

	BlogPostHandler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("BlogPostHandler() status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	if !strings.Contains(body, "<h3") || strings.Contains(body, "&lt;h3") {
		t.Fatal("blog post body HTML was escaped instead of rendered")
	}
}

func TestContactPageDoesNotLoadMapBeforeConsent(t *testing.T) {
	loadPages()

	request := httptest.NewRequest(http.MethodGet, "/contact", nil)
	response := httptest.NewRecorder()
	ContactHandler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("ContactHandler() status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	if strings.Contains(body, `<iframe src="`+currentSite().MapEmbedURL) {
		t.Fatal("contact map was loaded before consent")
	}
	if !strings.Contains(body, `id="contact-map" data-map-src="`) {
		t.Fatal("contact map source was not deferred")
	}
	if !strings.Contains(body, `id="accept-optional-content"`) || !strings.Contains(body, `id="reject-optional-content"`) {
		t.Fatal("cookie consent accept/reject controls are missing")
	}
}

func multipartTestimonialRequest(t *testing.T, content []byte) *http.Request {
	return multipartImageRequest(t, "profile_image", content)
}

func multipartImageRequest(t *testing.T, field string, content []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if len(content) > 0 {
		part, err := writer.CreateFormFile(field, "profile.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/testimonials", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := req.ParseMultipartForm(1 << 20); err != nil {
		t.Fatal(err)
	}
	return req
}

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.White)
	var output bytes.Buffer
	if err := png.Encode(&output, img); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}
