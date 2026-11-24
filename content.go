package main

import (
	"net/url"
	"sync"
)

type Course struct {
	Num     int
	Title   string
	Desc    string
	Topics  []string
	Project string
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
		{
			Num: 1, Title: "AI-Integrated Content Creation",
			Desc: "Plan, create, and refine digital content with AI as a practical creative assistant.",
			Topics: []string{
				"Content planning and audience-focused ideas",
				"Writing useful prompts and reviewing AI output",
				"Creating and editing written and visual content",
				"Responsible use, fact-checking, and quality control",
			},
			Project: "Create a coordinated content pack for a brand, campaign, or personal portfolio.",
		},
		{
			Num: 2, Title: "Graphic Design & Digital Branding",
			Desc: "Learn to communicate ideas visually and build consistent identities for brands and projects.",
			Topics: []string{
				"Layout, colour, typography, and visual hierarchy",
				"Designing logos and reusable visual assets",
				"Creating social media and promotional graphics",
				"Applying a consistent look across brand materials",
			},
			Project: "Develop a mini brand identity with a logo concept and supporting digital graphics.",
		},
		{
			Num: 3, Title: "Audio Editing & Sound Engineering",
			Desc: "Work with recorded sound, from careful editing and cleanup through to a balanced final mix.",
			Topics: []string{
				"Audio recording and file organisation basics",
				"Editing, trimming, and cleaning up audio",
				"Using levels, equalisation, and effects",
				"Preparing and exporting a clear final mix",
			},
			Project: "Edit and mix a short podcast, voice recording, or other audio production.",
		},
		{
			Num: 4, Title: "Digital & AI-Supported Music Production",
			Desc: "Explore digital music production workflows and use creative tools to develop original ideas.",
			Topics: []string{
				"Getting familiar with a digital audio workstation",
				"Building rhythms, melodies, and song arrangements",
				"Working with samples, instruments, and sound layers",
				"Using AI-assisted tools thoughtfully in the creative process",
			},
			Project: "Produce and export an original short music piece or beat demo.",
		},
		{
			Num: 5, Title: "Video Editing & Motion Graphics",
			Desc: "Shape raw footage into clear, engaging videos with editing, titles, and motion graphics.",
			Topics: []string{
				"Organising footage and building a clean timeline",
				"Editing sequences, pacing, and transitions",
				"Adding titles, graphics, and simple motion",
				"Balancing sound and preparing a finished export",
			},
			Project: "Create a short promotional or social video from a brief.",
		},
		{
			Num: 6, Title: "Professional Subtitling & Captioning",
			Desc: "Make video content easier to follow with accurate, readable, well-timed captions and subtitles.",
			Topics: []string{
				"Transcribing speech accurately",
				"Timing captions to dialogue and scene changes",
				"Formatting for readability and accessibility",
				"Proofreading and preparing subtitle files for delivery",
			},
			Project: "Prepare a proofread, correctly timed subtitle or caption file for a video.",
		},
		{
			Num: 7, Title: "Digital Entrepreneurship & Freelancing",
			Desc: "Learn how to present digital skills as services and manage the practical side of freelance work.",
			Topics: []string{
				"Choosing a service and understanding potential clients",
				"Building a portfolio that demonstrates your work",
				"Writing proposals and communicating with clients",
				"Planning pricing, delivery, and professional follow-up",
			},
			Project: "Draft a simple freelance service profile and client proposal.",
		},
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
