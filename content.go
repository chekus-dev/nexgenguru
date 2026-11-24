package main

import (
	"net/url"
	"sync"
)

type Course struct {
	Num   int
	Title string
	Desc  string
}

// No price field on purpose: every course says "Contact for Price".
func (c Course) EnquireURL() string {
	return "/contact?interest=" + url.QueryEscape(c.Title)
}

type Social struct{ Name, URL string }

type Testimonial struct {
	ID               int
	Quote            string
	Name             string
	Email            string
	Course           string
	Rating           int
	ProfileImage     []byte
	ProfileImageType string
}

type Option struct{ Title, Blurb string }

type SiteInfo struct {
	Company, Tagline, Slogan string
	Who, Vision, Mission     string
	Address, Phone, Email    string
	WhatsApp                 string // digits only, international format
	MapEmbedURL              string // paste the src="" from Google Maps > Share > Embed a map
	PriceLabel               string
	Courses                  []Course
	Delivery                 []Option
	WhyUs                    []string
	Socials                  []Social
	Testimonials             []Testimonial
}

var site = SiteInfo{
	Company: "NexGen Guru Consulting",
	Tagline: "Empowering the Next Generation Through AI, Creativity & Technology",
	Slogan:  "Learn. Create. Innovate. Lead.",
	Who: "NexGen Guru Consulting is a Digital Education and Creative Technology company. " +
		"We prepare young people for opportunities created by AI, digital media and the creative economy " +
		"through practical, project-based training - not just theory.",
	Vision:      "To empower the next generation of African innovators, creators and tech professionals.",
	Mission:     "To equip students with practical AI, digital and creative skills through project-driven learning.",
	Address:     "No. 18 Atomkpera Road, Ankpa Quarters, Opp. Kismet Hotel, Makurdi",
	Phone:       "0806 596 7978",
	Email:       "jameskungwa@gmail.com",
	WhatsApp:    "2348065967978",
	MapEmbedURL: "https://www.google.com/maps?q=No.+18+Atomkpera+Road,+Ankpa+Quarters,+Opp.+Kismet+Hotel,+Makurdi&output=embed",
	PriceLabel:  "Contact for Price",

	Courses: []Course{
		{1, "AI-Integrated Content Creation", "Master AI tools to generate high-quality digital content, automate workflows, and build a standout portfolio."},
		{2, "Graphic Design & Digital Branding", "Create stunning visuals, design logos, and build strong brand identities for businesses and clients."},
		{3, "Audio Editing & Sound Engineering", "Learn to mix, master, and engineer professional-grade audio tracks using industry-standard software."},
		{4, "Digital & AI-Supported Music Production", "Produce chart-topping beats using DAWs and cutting-edge AI tools to elevate your sound."},
		{5, "Video Editing & Motion Graphics", "Edit professional videos, add stunning motion graphics, and tell compelling visual stories."},
		{6, "Professional Subtitling & Captioning", "Provide accurate, timed captions and subtitles for global video platforms and content creators."},
		{7, "Digital Entrepreneurship & Freelancing", "Learn how to monetize your skills, find high-paying clients, and build a profitable digital business."},
	},
	Delivery: []Option{
		{"School Clubs", "On-campus after-school programs."},
		{"Term Programme", "Integrated within the school term."},
		{"Holiday Boot Camp", "Intensive holiday training."},
		{"School Digital Academy", "Full digital curriculum setup."},
		{"Online", "Learn from anywhere in the world."},
	},
	WhyUs: []string{
		"100% Practical",
		"Portfolio-First",
		"Certificate on completion",
		"Project-based learning",
		"AI-integrated skills",
	},
	Socials: []Social{
		{"Instagram", "https://instagram.com/nexgenguru"},
		{"Facebook", "https://facebook.com/nexgenguru"},
		{"TikTok", "https://tiktok.com/@nexgenguru"},
		{"LinkedIn", "https://linkedin.com/company/nexgenguru"},
		{"YouTube", "https://youtube.com/@nexgenguru"},
	},
	Testimonials: []Testimonial{}, // Leave empty for now, the HTML will show a "No Testimonials Yet" state.
}

var siteMu sync.RWMutex

func currentSite() SiteInfo {
	siteMu.RLock()
	defer siteMu.RUnlock()
	return site
}

func replaceSite(updated SiteInfo) {
	siteMu.Lock()
	defer siteMu.Unlock()
	site = updated
}

func (s SiteInfo) WhatsAppLink() string { return "https://wa.me/" + s.WhatsApp }

// Only socials that have a URL, so the page never shows dead links.
func (s SiteInfo) ActiveSocials() []Social {
	var out []Social
	for _, x := range s.Socials {
		if x.URL != "" {
			out = append(out, x)
		}
	}
	return out
}

func courseTitles() []string {
	courses := currentSite().Courses
	t := make([]string, len(courses))
	for i, c := range courses {
		t[i] = c.Title
	}
	return t
}
