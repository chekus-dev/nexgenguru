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

### Admin access

Set a strong `ADMIN_PASSWORD` of at least 16 characters in the deployment environment or secret manager. Admin login is disabled when it is unset or shorter than 16 characters; there is no built-in default password. Rotate any password that may have been used with an earlier deployment.

### AI chat

For local development, set `GEMINI_API_KEY` in the ignored `.env` file; the app loads it on startup. Replace the blank value with your key, then restart the app:

```env
GEMINI_API_KEY=your_gemini_api_key
```

In deployment, configure the same variable through the server environment or secret manager. Keep the key server-side; never add it to frontend code or commit it. `GEMINI_MODEL` optionally selects a Gemini model; the default is `gemini-flash-latest`. Chat messages are sent to Google Gemini to generate replies, so visitors should avoid sharing sensitive personal information.
