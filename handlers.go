package main

import (
	"bytes"
	"database/sql"
	"errors"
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
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Phone    string    `json:"phone"`
	Age      int       `json:"age"`
	Course   string    `json:"course"`
	Location string    `json:"location"`
	Received time.Time `json:"received"`
}

// ✅ UPDATED: Post struct with blog fields
type Post struct {
	Title    string
	Slug     string
	Body     string
	Excerpt  string
	ImageURL string
	Category string
	ReadTime int
	Date     time.Time
}

// ✅ UPDATED: Sample blog post
var posts = []Post{
	{
		Title:    "How AI is Changing the Creative Industry in Nigeria",
		Slug:     "ai-changing-creative-industry-nigeria",
		Excerpt:  "Discover how young Nigerians are using AI tools to build successful freelance careers and automate their creative workflows.",
		ImageURL: "https://images.unsplash.com/photo-1677442136019-21780ecad995?q=80&w=1000&auto=format&fit=crop",
		Category: "AI & Tech",
		ReadTime: 5,
		Date:     time.Now(),
		Body: `<p class="mb-6">Artificial Intelligence is not just a buzzword anymore. In Nigeria, a new wave of young creatives is leveraging AI to supercharge their output, from generating stunning visuals to writing compelling copy in seconds.</p>
		<h3 class="text-2xl font-bold text-gray-900 mt-8 mb-4">Why AI Matters for Creatives</h3>
		<p class="mb-6">Instead of replacing human creativity, AI acts as a powerful assistant. It handles the repetitive tasks, allowing creators to focus on high-level strategy and unique storytelling.</p>
		<p class="mb-6">At NexGen Guru, our <strong>AI-Integrated Content Creation</strong> course teaches students how to use tools like Midjourney, ChatGPT, and RunwayML to build portfolios that stand out.</p>
		<blockquote class="border-l-4 border-indigo-600 pl-4 italic text-gray-600 my-8">"The students who embrace AI early will be the ones leading the creative economy in the next 5 years."</blockquote>
		<p class="mb-6">Ready to master these tools? Check out our courses and start building your future today.</p>`,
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
		pages[n] = template.Must(tmpl.ParseFiles("templates/layout.html", "templates/"+n+".html"))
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
	testimonials, err := getTestimonials(r.Context())
	if err != nil {
		log.Println("fetch testimonials:", err)
		testimonials = []Testimonial{}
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
	render(w, "blog", http.StatusOK, pageData{Title: "Blog", Posts: posts})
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
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	form := map[string]string{}
	for _, k := range []string{"name", "email", "phone", "age", "course", "location"} {
		form[k] = strings.TrimSpace(r.PostFormValue(k))
	}

	errs := map[string]string{}
	if form["name"] == "" || len(form["name"]) > 100 {
		errs["name"] = "Enter your full name."
	}
	if form["email"] != "" && (!strings.Contains(form["email"], "@") || len(form["email"]) > 150) {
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
	if form["location"] == "" || len(form["location"]) > 100 {
		errs["location"] = "Enter your location."
	}

	if len(errs) > 0 {
		render(w, "apply", http.StatusBadRequest, pageData{Title: "Apply", Form: form, Errors: errs})
		return
	}

	app := Application{
		Name:     form["name"],
		Email:    form["email"],
		Phone:    phone,
		Age:      age,
		Course:   form["course"],
		Location: form["location"],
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
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	form := map[string]string{}
	for _, k := range []string{"name", "email", "phone", "interest", "message"} {
		form[k] = strings.TrimSpace(r.PostFormValue(k))
	}

	errs := map[string]string{}
	if form["name"] == "" || len(form["name"]) > 100 {
		errs["name"] = "Enter your full name."
	}
	if form["message"] == "" {
		errs["message"] = "Please enter a message."
	}
	if form["phone"] != "" {
		phone, ok := normalizePhone(form["phone"])
		if !ok {
			errs["phone"] = "Enter a valid Nigerian phone number or leave blank."
		} else {
			form["phone"] = phone
		}
	}
	if form["email"] != "" && len(form["email"]) > 150 {
		errs["email"] = "Email address is too long."
	}

	if len(errs) > 0 {
		render(w, "contact", http.StatusBadRequest, pageData{Title: "Contact", Form: form, Errors: errs})
		return
	}

	msg := ContactMessage{
		Name:     form["name"],
		Email:    form["email"],
		Phone:    form["phone"],
		Interest: form["interest"],
		Message:  form["message"],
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
	file, _, err := r.FormFile("profile_image")
	if err != nil {
		if err == http.ErrMissingFile {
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
