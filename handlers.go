package main

import (
	"bytes"
	"database/sql"
	"errors"
	"html"
	"html/template"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ---------- data ----------

type Application struct {
	Name             string    `json:"name"`
	Email            string    `json:"email"`
	Phone            string    `json:"phone"`
	Age              int       `json:"age"`
	Course           string    `json:"course"`
	Location         string    `json:"location"`
	ProfileImage     []byte    `json:"profile_image,omitempty"`
	ProfileImageType string    `json:"profile_image_type,omitempty"`
	Received         time.Time `json:"received"`
}

// ✅ UPDATED: Post struct with blog fields
type Post struct {
	Title      string
	Slug       string
	Body       string
	Excerpt    string
	ImageURL   string
	ImageAlt   string
	Category   string
	YouTubeURL string
	Date       time.Time
}

var htmlTagPattern = regexp.MustCompile(`<[^>]+>`)

func (p Post) EstimatedReadTime() int {
	text := html.UnescapeString(htmlTagPattern.ReplaceAllString(p.Body, " "))
	const wordsPerMinute = 200
	wordCount := len(strings.Fields(text))
	if wordCount == 0 {
		return 1
	}
	return (wordCount + wordsPerMinute - 1) / wordsPerMinute
}

// ✅ UPDATED: Sample blog post
var posts = []Post{
	{
		Title:    "A Student's Guide to Using AI Responsibly in Creative Projects",
		Slug:     "using-ai-responsibly-in-creative-projects",
		Excerpt:  "Use AI to explore ideas and support your process while keeping your work thoughtful, accurate, and your own.",
		ImageURL: "/static/nigerian-students.png?v=2",
		ImageAlt: "Learners collaborating on a digital project at the NexGen Innovation Hub.",
		Category: "AI & Digital Skills",
		Date:     time.Date(2026, time.November, 29, 0, 0, 0, 0, time.UTC),
		Body: `<p>AI tools can help you explore ideas, organise a draft, or try different creative directions. They do not replace the decisions that make a project useful: understanding its audience, checking the details, and choosing what belongs in the final work.</p>
		<h2>Start with your own brief</h2>
		<p>Before opening an AI tool, write down what you are trying to make, who it is for, and what it should help them understand or do. A clear brief gives you a way to judge whether a suggestion is relevant instead of accepting the first output.</p>
		<h2>Use AI to explore, then make choices</h2>
		<p>Ask for several ideas, outlines, or approaches rather than treating one answer as the finished project. Compare the options, keep the parts that fit your goal, and rewrite or redesign them in your own voice. Your judgement and creative decisions should shape the result.</p>
		<h2>Check claims and details</h2>
		<p>AI-generated text and images can contain mistakes or misleading details. Verify names, dates, instructions, and other factual claims before sharing your work. If you cannot confirm a detail, leave it out or explain that it still needs checking.</p>
		<h2>Protect people and respect the work</h2>
		<p>Do not paste private information, passwords, or confidential project material into a tool unless you have permission and understand how the service handles it. Follow your school, client, or platform rules, and be clear about which parts of a project were AI-assisted when that context matters.</p>
		<h2>A small project to try</h2>
		<p>Choose a school club or community event and create a short promotional post. Write the brief yourself, ask an AI tool for a few headline ideas, and select or rewrite one that fits the audience. Design the post, check every event detail with a reliable source, and ask someone to review it for clarity.</p>
		<p>Using AI responsibly is a practical skill: start with a purpose, question the output, and take responsibility for what you publish.</p>`,
	},
	{
		Title:      "How AI, Creativity and Technology Can Help Shape Nigeria's Future",
		Slug:       "ai-changing-creative-industry-nigeria",
		Excerpt:    "Creative technologist Muhammad Nurudeen Al-Mustafa discusses practical applications of AI, digital innovation, and the importance of human creativity.",
		ImageURL:   "https://i.ytimg.com/vi/Xz51nzko0Zk/hqdefault.jpg",
		Category:   "AI & Tech",
		YouTubeURL: "https://youtu.be/Xz51nzko0Zk?si=F5amNB6jUjcrBHvY",
		Date:       time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC),
		Body: `<p class="mb-6 text-lg leading-8 text-gray-700">Artificial intelligence is creating new possibilities across creative work and essential services. In an episode of <em>Creative Pulse</em>, host Kadija Muhammad speaks with Muhammad Nurudeen Al-Mustafa, a creative technologist, AI enthusiast, and founder of Box Creative and Digital Solutions, about applying technology to practical challenges in Nigeria.</p>
		<h2 class="mt-10 mb-4 text-2xl font-extrabold tracking-tight text-gray-900">A career built across disciplines</h2>
		<p class="mb-6">Al-Mustafa’s professional journey began in Geoinformatics and expanded into geographic information systems (GIS), graphic design, branding, artificial intelligence, and digital strategy. His experience illustrates how combining technical and creative disciplines can help organisations communicate clearly and approach complex problems from new perspectives.</p>
		<h2 class="mt-10 mb-4 text-2xl font-extrabold tracking-tight text-gray-900">Putting technology to practical use</h2>
		<p class="mb-4">The conversation explores potential applications of AI and digital tools in areas including:</p>
		<ul class="mb-6 list-disc space-y-2 pl-6">
			<li>Education, healthcare, and agricultural services</li>
			<li>Security, flood prediction, and identifying misinformation</li>
			<li>Business productivity and digital communication</li>
		</ul>
		<p class="mb-6">These examples point to opportunities, not guaranteed outcomes. Effective solutions require reliable information, thoughtful implementation, and a clear understanding of the people and problems they are intended to serve.</p>
		<h2 class="mt-10 mb-4 text-2xl font-extrabold tracking-tight text-gray-900">Human creativity remains essential</h2>
		<p class="mb-6">A key theme in the interview is that AI works best as part of a human-led process. Critical thinking, sound judgement, and an understanding of context remain vital—especially when deciding how a tool should be used and whether its results are appropriate.</p>
		<p class="mb-6">The episode also considers youth empowerment, digital inclusion, entrepreneurship, and the role of design and branding in helping businesses express their ideas. For learners and professionals, the message is practical: develop relevant skills, understand real needs, and use technology with purpose.</p>
		<p class="mb-6">Watch the full <em>Creative Pulse</em> interview for Al-Mustafa’s perspective and the programme’s Creative Pulse Challenge.</p>`,
	},
	{
		Title:    "A Practical Guide to Building Your First Graphic Design Portfolio",
		Slug:     "building-your-first-graphic-design-portfolio",
		Excerpt:  "Learn how to turn focused design exercises into portfolio pieces that show your process, explain your choices, and represent your work honestly.",
		ImageURL: "/static/graphic-design-portfolio.jpg",
		ImageAlt: "A graphic design portfolio presentation featuring branding, packaging, campaign layouts, and mockups.",
		Category: "Graphic Design",
		Date:     time.Date(2026, time.November, 27, 0, 0, 0, 0, time.UTC),
		Body: `<p>Starting a graphic design portfolio can feel difficult when you have not yet worked with many clients. You do not need a long list of commissions to begin. A few carefully developed projects can show how you think, solve a communication problem, and refine a visual idea.</p>
		<h2>Start with a clear brief</h2>
		<p>Choose a small, specific design challenge, such as creating a poster for a community event or a set of social media graphics for a fictional small business. Write down who the design is for, what it needs to communicate, and where it will be used. A clear brief gives you a reason for each design decision.</p>
		<h2>Show the thinking behind the result</h2>
		<p>A portfolio piece is stronger when it explains more than the final image. Include a short summary of the brief, the intended audience, and the direction you explored. You can show a few early sketches or layout options, then explain why you chose the final approach. Keep the explanation concise and focused on the problem the design was meant to solve.</p>
		<h2>Make each project easy to review</h2>
		<p>Present the finished work clearly and at a useful size. If it is a campaign, show how the design adapts across a few formats, such as a poster and a square social graphic. Check that the text is readable, the main message stands out, and the colours and typography feel consistent. Remove decorative details that compete with the message.</p>
		<h2>Be accurate about the work</h2>
		<p>Label self-initiated exercises as concept projects rather than commissioned work. For client projects, get permission before sharing confidential material and describe your own contribution accurately. If you worked with others, credit their roles. Clear context helps people understand both the design and the experience behind it.</p>
		<h2>A simple project to try</h2>
		<p>Design a one-page event poster for an imagined workshop. Decide on the audience and the single most important message, then create two layout options. Choose one, refine its spacing and type hierarchy, and make a matching social media version. Ask someone to look at it briefly and tell you what they noticed first. Use their response to decide what to improve.</p>
		<p>Repeat this process with a different kind of brief. A small collection of distinct, well-explained projects can communicate your range more effectively than many unfinished designs.</p>
		<h2>Use the Figma-ready starter template</h2>
		<p>Download the <a href="/static/graphic-design-portfolio-template.png" download>PNG for mobile</a> or the <a href="/static/graphic-design-portfolio-template.svg" download>SVG for Figma</a> as a visual guide for your own case study. Import the SVG into Figma by dragging it onto your canvas. It contains the supplied portfolio image as one embedded picture, so create your own editable layers over or alongside it; it is not a native Figma file.</p>`,
	},
}

type pageData struct {
	Title   string
	Site    SiteInfo
	Courses []Course
	Posts   []Post
	Post    *Post
	Form    map[string]string
	Errors  map[string]string
	Sent    bool
}

// ---------- templates ----------

var pages = map[string]*template.Template{}

// ✅ UPDATED: Register safeHTML for rendering blog content
func loadPages() {
	funcMap := template.FuncMap{
		"add":      func(a, b int) int { return a + b },
		"sub":      func(a, b int) int { return a - b },
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
	}

	for _, n := range []string{"home", "about", "courses", "schools", "apply", "testimonials", "blog", "post", "contact"} {
		tmpl := template.New("root").Funcs(funcMap)
		pages[n] = template.Must(tmpl.ParseFS(appAssets, "templates/layout.html", "templates/"+n+".html"))
	}
}

// render preserves custom Site data if it was set before calling render
func render(w http.ResponseWriter, name string, status int, d pageData) {
	t, ok := pages[name]
	if !ok {
		http.Error(w, "page not found", http.StatusInternalServerError)
		return
	}

	// Only override Site if it's empty (preserves custom overrides like testimonials)
	current := currentSite()
	if d.Site.Company == "" {
		d.Site = current
	}

	// Always set Courses
	d.Courses = current.Courses

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", d); err != nil {
		log.Println("render error:", err)
		http.Error(w, "Internal Server Error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

// ---------- simple pages ----------

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "home", http.StatusOK, pageData{Title: "Home"})
}
func AboutHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "about", http.StatusOK, pageData{Title: "About"})
}
func CoursesHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "courses", http.StatusOK, pageData{Title: "Courses"})
}
func SchoolHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "schools", http.StatusOK, pageData{Title: "For Schools"})
}

// TestimonialHandler fetches testimonials from the database
func TestimonialHandler(w http.ResponseWriter, r *http.Request) {
	var testimonials []Testimonial
	if db != nil {
		var err error
		testimonials, err = getTestimonials(r.Context())
		if err != nil {
			log.Println("fetch testimonials:", err)
			testimonials = []Testimonial{}
		}
	}

	siteCopy := currentSite()
	siteCopy.Testimonials = testimonials

	render(w, "testimonials", http.StatusOK, pageData{
		Title: "Testimonials",
		Site:  siteCopy,
		Sent:  r.URL.Query().Get("submitted") == "1",
	})
}

func ContactHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "contact", http.StatusOK, pageData{
		Title: "Contact",
		Sent:  r.URL.Query().Get("sent") == "1",
		Form:  map[string]string{"interest": r.URL.Query().Get("interest")},
	})
}

// ---------- blog ----------

func BlogHandler(w http.ResponseWriter, r *http.Request) {
	blogPosts := slices.Clone(posts)
	slices.SortFunc(blogPosts, func(a, b Post) int {
		return b.Date.Compare(a.Date)
	})
	render(w, "blog", http.StatusOK, pageData{Title: "Blog", Posts: blogPosts})
}

func BlogPostHandler(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	for i := range posts {
		if posts[i].Slug == slug {
			render(w, "post", http.StatusOK, pageData{Title: posts[i].Title, Post: &posts[i]})
			return
		}
	}
	http.NotFound(w, r)
}

// ---------- apply / register ----------

func ApplyHandler(w http.ResponseWriter, r *http.Request) {
	course := r.URL.Query().Get("interest")
	if !slices.Contains(courseTitles(), course) {
		course = ""
	}
	render(w, "apply", http.StatusOK, pageData{
		Title: "Apply",
		Sent:  r.URL.Query().Get("sent") == "1",
		Form:  map[string]string{"course": course},
	})
}

var phoneRe = regexp.MustCompile(`^(0|\+234)[789][01]\d{8}$`)

func normalizePhone(s string) (string, bool) {
	s = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(s)
	if !phoneRe.MatchString(s) {
		return "", false
	}
	if strings.HasPrefix(s, "0") {
		s = "+234" + s[1:]
	}
	return s, true
}

func ApplySubmitHandler(w http.ResponseWriter, r *http.Request) {
	const maxProfileImageSize = 2 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxProfileImageSize+(64<<10))
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, "Invalid application form.", http.StatusBadRequest)
			return
		}
	} else if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid application form.", http.StatusBadRequest)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	form := map[string]string{}
	for _, k := range []string{"name", "email", "phone", "age", "course", "location"} {
		form[k] = strings.TrimSpace(r.PostFormValue(k))
	}

	errs := map[string]string{}
	if form["name"] == "" || len(form["name"]) > 100 {
		errs["name"] = "Enter your full name."
	}
	if form["email"] == "" || !strings.Contains(form["email"], "@") || len(form["email"]) > 150 {
		errs["email"] = "Enter a valid email address."
	}
	phone, ok := normalizePhone(form["phone"])
	if !ok {
		errs["phone"] = "Enter a valid Nigerian phone number."
	}
	age, err := strconv.Atoi(form["age"])
	if err != nil || age < 5 || age > 100 {
		errs["age"] = "Enter a valid age."
	}
	if !slices.Contains(courseTitles(), form["course"]) {
		errs["course"] = "Choose a course from the list."
	}
	profileImage, profileImageType, imageErr := readProfileImage(r, "profile_image", maxProfileImageSize)
	if imageErr != nil {
		errs["picture"] = imageErr.Error()
	} else if len(profileImage) == 0 {
		errs["picture"] = "Choose a profile picture."
	}
	if form["location"] == "" || len(form["location"]) > 100 {
		errs["location"] = "Enter your location."
	}

	if len(errs) > 0 {
		render(w, "apply", http.StatusBadRequest, pageData{Title: "Apply", Site: currentSite(), Form: form, Errors: errs})
		return
	}

	app := Application{
		Name:     form["name"],
		Email:    form["email"],
		Phone:    phone,
		Age:      age,
		Course:   form["course"],
		Location: form["location"],
		ProfileImage: profileImage,
		ProfileImageType: profileImageType,
		Received: time.Now(),
	}

	if err := saveApplication(r.Context(), app); err != nil {
		log.Println("save application:", err)
		http.Error(w, "could not save, please try again or use WhatsApp", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/apply?sent=1", http.StatusSeeOther)
}

// ---------- contact ----------

func ContactSubmitHandler(w http.ResponseWriter, r *http.Request) {
	const maxImageSize = 2 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxImageSize+(64<<10))
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, "Invalid contact form.", http.StatusBadRequest)
			return
		}
	} else if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid contact form.", http.StatusBadRequest)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	form := map[string]string{}
	for _, k := range []string{"name", "email", "phone", "interest", "message"} {
		form[k] = strings.TrimSpace(r.PostFormValue(k))
	}

	errs := map[string]string{}
	if form["name"] == "" || len(form["name"]) > 100 {
		errs["name"] = "Enter your full name."
	}
	if form["email"] == "" || !strings.Contains(form["email"], "@") || len(form["email"]) > 150 {
		errs["email"] = "Enter a valid email address."
	}
	if form["message"] == "" {
		errs["message"] = "Please enter a message."
	}
	phone, ok := normalizePhone(form["phone"])
	if !ok {
		errs["phone"] = "Enter a valid Nigerian phone number."
	} else {
		form["phone"] = phone
	}
	if form["interest"] == "" {
		errs["interest"] = "Tell us what your message is about."
	}
	imageData, imageType, imageErr := readProfileImage(r, "image", maxImageSize)
	if imageErr != nil {
		errs["image"] = imageErr.Error()
	} else if len(imageData) == 0 {
		errs["image"] = "Choose an image attachment."
	}

	if len(errs) > 0 {
		render(w, "contact", http.StatusBadRequest, pageData{Title: "Contact", Site: currentSite(), Form: form, Errors: errs})
		return
	}

	msg := ContactMessage{
		Name:      form["name"],
		Email:     form["email"],
		Phone:     form["phone"],
		Interest:  form["interest"],
		Message:   form["message"],
		Image:     imageData,
		ImageType: imageType,
	}

	if err := saveMessage(r.Context(), msg); err != nil {
		log.Println("save message:", err)
		http.Error(w, "could not save your message, please try again or use WhatsApp", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/contact?sent=1", http.StatusSeeOther)
}

// ---------- SUBSCRIBERS ----------

func SubscribeHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	email := strings.TrimSpace(r.PostFormValue("email"))

	if email == "" || !strings.Contains(email, "@") || len(email) > 150 {
		http.Error(w, "Please provide a valid email address.", http.StatusBadRequest)
		return
	}

	if err := saveSubscriber(r.Context(), email); err != nil {
		log.Println("save subscriber:", err)
		http.Error(w, "Could not subscribe right now. Please try again later.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/?subscribed=1", http.StatusSeeOther)
}

// ---------- TESTIMONIALS ----------

func SubmitTestimonialHandler(w http.ResponseWriter, r *http.Request) {
	const maxProfileImageSize = 2 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxProfileImageSize+(64<<10))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	name := strings.TrimSpace(r.PostFormValue("name"))
	email := strings.TrimSpace(r.PostFormValue("email"))
	course := strings.TrimSpace(r.PostFormValue("course"))
	quote := strings.TrimSpace(r.PostFormValue("quote"))
	rating, _ := strconv.Atoi(r.PostFormValue("rating"))
	profileImage, profileImageType, err := readTestimonialProfileImage(r, maxProfileImageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if name == "" || quote == "" || rating < 1 || rating > 5 {
		http.Error(w, "Please fill all required fields correctly.", http.StatusBadRequest)
		return
	}

	if email != "" && (!strings.Contains(email, "@") || len(email) > 150) {
		http.Error(w, "Please provide a valid email address.", http.StatusBadRequest)
		return
	}

	t := Testimonial{
		Name:             name,
		Email:            email,
		Course:           course,
		Quote:            quote,
		Rating:           rating,
		ProfileImage:     profileImage,
		ProfileImageType: profileImageType,
	}

	if err := saveTestimonial(r.Context(), t); err != nil {
		log.Println("save testimonial:", err)
		http.Error(w, "Could not save testimonial. Please try again.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/testimonials?submitted=1", http.StatusSeeOther)
}

func readTestimonialProfileImage(r *http.Request, maxSize int64) ([]byte, string, error) {
	return readProfileImage(r, "profile_image", maxSize)
}

func readProfileImage(r *http.Request, field string, maxSize int64) ([]byte, string, error) {
	file, _, err := r.FormFile(field)
	if err != nil {
		if err == http.ErrMissingFile || errors.Is(err, http.ErrNotMultipart) {
			return nil, "", nil
		}
		return nil, "", err
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > int(maxSize) {
		return nil, "", errors.New("profile picture must be 2 MB or smaller")
	}
	if len(data) == 0 {
		return nil, "", nil
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") {
		return nil, "", errors.New("profile picture must be a valid JPG or PNG image")
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 2048 || cfg.Height > 2048 {
		return nil, "", errors.New("profile picture dimensions must be 2048 by 2048 pixels or smaller")
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return nil, "", errors.New("profile picture is not a valid image")
	}
	contentType := "image/jpeg"
	if format == "png" {
		contentType = "image/png"
	}
	return data, contentType, nil
}

func TestimonialProfileImageHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	var data []byte
	var contentType string
	err = db.QueryRowContext(r.Context(), `
		SELECT profile_image, profile_image_type
		FROM testimonials
		WHERE id = $1 AND is_public = true AND profile_image IS NOT NULL`, id,
	).Scan(&data, &contentType)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Println("fetch testimonial profile image:", err)
		http.Error(w, "Could not load profile picture.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write(data)
}
