package main

import "testing"

func TestValidateSiteInfoAcceptsConfiguredContent(t *testing.T) {
	if err := validateSiteInfo(currentSite()); err != nil {
		t.Fatalf("configured site content should be valid: %v", err)
	}
}

func TestValidateSiteInfoRejectsInvalidMapURL(t *testing.T) {
	content := currentSite()
	content.MapEmbedURL = "javascript:alert(1)"

	if err := validateSiteInfo(content); err == nil {
		t.Fatal("expected invalid map URL to be rejected")
	}
}

func TestValidateSiteInfoRejectsDuplicateCourseNumbers(t *testing.T) {
	content := currentSite()
	content.Courses = append(content.Courses, content.Courses[0])

	if err := validateSiteInfo(content); err == nil {
		t.Fatal("expected duplicate course numbers to be rejected")
	}
}
