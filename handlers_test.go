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

func multipartTestimonialRequest(t *testing.T, content []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if len(content) > 0 {
		part, err := writer.CreateFormFile("profile_image", "profile.png")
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
