<div align="center">

<!-- Fancy ASCII Art Logo -->


### *Empowering the Next Generation Through AI, Creativity & Technology*

> **Learn. Create. Innovate. Lead.**

<br>

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Supabase](https://img.shields.io/badge/Supabase-3ECF8E?style=for-the-badge&logo=supabase&logoColor=white)](https://supabase.com/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)](https://tailwindcss.com/)
[![Render](https://img.shields.io/badge/Render-46E3B7?style=for-the-badge&logo=render&logoColor=white)](https://render.com/)

[![Website](https://img.shields.io/badge/🌐_Live_Site-Visit_Now-4F46E5?style=for-the-badge)](https://nexgen-guru.onrender.com)
[![Status](https://img.shields.io/badge/Status-Production_Ready-22C55E?style=for-the-badge)]()

<br>

</div>

---

## 🌟 Overview

**NexGen Guru Consulting** is a **Digital Education and Creative Technology** company based in Makurdi, Nigeria. We prepare young people for opportunities created by AI, digital media, and the creative economy through **practical, project-based training** — not just theory.

This repository contains the **complete source code** for our website: a modern, fully responsive platform built with **Go**, **PostgreSQL (Supabase)**, and **Tailwind CSS**.

<br>

---

## ✨ Features

<table>
<tr>
<td width="50%">

### 🎨 Frontend
- ✅ Fully responsive (desktop, tablet, mobile)
- ✅ Custom animated hexagon logo with AI spark
- ✅ Hamburger menu for mobile/tablet
- ✅ Tailwind CSS with brand colors
- ✅ Newsletter subscription in footer
- ✅ Floating WhatsApp button
- ✅ Google Maps integration
- ✅ Cookie consent with optional Google Maps loading
- ✅ Dynamic 5-star rating system

</td>
<td width="50%">

### 🛠 Backend (Go)
- ✅ Custom HTTP router (Go 1.22+)
- ✅ PostgreSQL integration via `pgx`
- ✅ Nigerian phone validation (`+234...`)
- ✅ SQL injection protection
- ✅ Graceful error handling
- ✅ Database migrations included
- ✅ Template caching for speed
- ✅ Production-ready server timeouts
- ✅ Admin message, application, and subscriber deletion with saved-version restore; clickable subscriber emails

</td>
</tr>
</table>

<br>

---

## 📊 Database Schema

<table>
<thead>
<tr>
<th>Table</th>
<th>Purpose</th>
<th>Columns</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>📝 applications</code></td>
<td>Student course applications</td>
<td>name, email, phone, age, course, location</td>
</tr>
<tr>
<td><code>💬 messages</code></td>
<td>Contact form submissions</td>
<td>name, email, phone, interest, message</td>
</tr>
<tr>
<td><code>📧 subscribers</code></td>
<td>Newsletter email list</td>
<td>email (unique)</td>
</tr>
<tr>
<td><code>⭐ testimonials</code></td>
<td>Student reviews & ratings</td>
<td>name, email, course, quote, rating, is_public</td>
</tr>
</tbody>
</table>

<br>

---

## 🚀 Quick Start

### 📋 Prerequisites
![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat-square&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat-square&logo=postgresql&logoColor=white)
![Git](https://img.shields.io/badge/Git-F05032?style=flat-square&logo=git&logoColor=white)

### Frontend assets

Install Node.js and build the local, minified CSS and JavaScript bundles:

```sh
npm ci
npm run build
```

The generated assets are written to `static/`. Source maps are not generated. Rebuild them after changing files under `frontend/src/` or the HTML templates.

### High traffic

Each server instance processes up to 256 requests at once by default. Excess requests receive HTTP 503 with `Retry-After: 1` rather than accumulating without limit; tune this with `MAX_CONCURRENT_REQUESTS` only after load-testing the instance and database. `/healthz` remains available during overload.

This is overload protection, not a way for one instance or database to serve a million simultaneous visitors. That scale requires a CDN for static assets, a load balancer/autoscaling across multiple app instances, and a database plan/pooler sized for the expected write rate. The actual capacity must be measured in the target hosting environment.

The database pool defaults to 10 open connections and 5 idle connections per app instance. Set `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, and `DB_CONN_MAX_LIFETIME` to tune it; for example, `DB_MAX_OPEN_CONNS=20`, `DB_MAX_IDLE_CONNS=10`, and `DB_CONN_MAX_LIFETIME=30m`. Keep the total across all app instances within your PostgreSQL provider's limit, and use its connection pooler when recommended. Raising the app pool beyond the database's capacity can make outages more likely, not less.

### Admin access

Set a strong `ADMIN_PASSWORD` of at least 16 characters in the deployment environment or secret manager. Admin login is disabled when it is unset or shorter than 16 characters; there is no built-in default password. Rotate any password that may have been used with an earlier deployment.

The backend limits request bodies to 4 MiB, sets browser security headers, and marks admin responses as non-cacheable. Admin POST requests must have a same-origin `Origin` or `Referer`. Logout uses POST; same-origin checks also preserve logout links in already-open admin pages while rejecting cross-site links.

### Render deployment

Render is the primary deployment target. The repository includes a `render.yaml` Blueprint for the Go web service. If a Render service already exists, update that service to match these settings instead of creating a duplicate:

- Build command: `go build -o app .`
- Start command: `./app`
- Health check path: `/healthz`
- Environment variables: `DATABASE_URL` and `ADMIN_PASSWORD`

Set `DATABASE_URL` to the PostgreSQL connection string and `ADMIN_PASSWORD` to a secret of at least 16 characters in Render's environment settings. Add `GEMINI_API_KEY` there if you want to enable chat and AI drafting; it is optional. Render supplies `PORT`, so do not set it manually. Templates and static assets are embedded in the Go binary, and admin sessions are stored in PostgreSQL so they work across service instances. Make sure the database is reachable from Render and its schema migrations are applied.

The Blueprint uses Render's free web-service plan, which can sleep when idle and cause a cold start on the next request. Upgrade the service in Render if you need it to remain continuously available. The existing `vercel.json` is retained; no Vercel project settings are changed by this repository update.

### AI chat

For local development, set `GEMINI_API_KEY` in the ignored `.env` file; the app loads it on startup. Add your Google AI Studio API key, then restart the app:

```env
GEMINI_API_KEY=your_gemini_api_key
```

The chatbot is not fine-tuned and does not update model weights. For each request, the server supplies public site information as context, including current course details, public forms, learning and application guidance, school programme information, the active NexGen Innovation Hub location, published articles, and published testimonials. Private testimonials and admin records such as applications, contact messages, and subscriber lists are not included. Visitor chat messages are sent to Gemini to generate replies; they are not saved as training data by this app.

In deployment, configure the same variable through the server environment or secret manager. Keep the key server-side; never add it to frontend code or commit it. The app uses `gemini-3.5-flash-lite`. Free-tier requests have rate limits, and Google may use free-tier content to improve its products. Avoid sending sensitive personal information.

### Admin email assistant

The Applications page can generate a welcome-message draft for an applicant, the Messages page can generate editable reply drafts, and the Subscribers page can generate editable newsletter drafts. Application welcome drafts send only the course interest to Gemini; the applicant's name is inserted locally. Drafts are not sent by this application. Review and copy them into your email or messaging service, and confirm course availability with the team before promising a place.

The admin panel also includes an AI Assistant at `/admin/assistant`. It can answer questions using public website information and prepare drafts, but it cannot read private admin records, save or publish content, or send messages. Do not paste private records or identifying learner details into the chat. Testimonial drafts must be based on genuine learner feedback supplied by the administrator; the assistant will not invent reviews.

Use a mailing-list service that handles subscriber opt-outs.

When drafting a reply, the visitor's message text is sent to Google Gemini. The visitor's separate name, email, and phone fields are omitted, and recognizable email addresses and phone numbers in the message are redacted; attachments are not sent. Other sensitive details in the message may remain, and free-tier content may be used to improve Google's products, so review the inquiry before requesting an AI draft. The generated reply can be edited before copying it into your email service.
