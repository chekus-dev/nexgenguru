package main

import "testing"

func TestValidateSiteInfoAcceptsConfiguredContent(t *testing.T) {
	if err := validateSiteInfo(currentSite()); err != nil {
		t.Fatalf("configured site content should be valid: %v", err)
	}
}

func TestFillMissingCourseDetailsPreservesConfiguredValues(t *testing.T) {
	courses := []Course{
		{Num: 1, Title: "Custom title", Desc: "Custom description"},
		{Num: 2, Title: "Custom title", Desc: "Custom description", Topics: []string{"Configured topic"}, Project: "Configured project"},
	}

	got := fillMissingCourseDetails(courses)
	if len(got[0].Topics) == 0 || got[0].Project == "" {
		t.Fatal("expected missing course details to be filled from defaults")
	}
	if len(got[1].Topics) != 1 || got[1].Topics[0] != "Configured topic" || got[1].Project != "Configured project" {
		t.Fatalf("configured course details were overwritten: %#v", got[1])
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
