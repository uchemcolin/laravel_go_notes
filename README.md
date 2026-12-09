# Laravel Notes — Go Backend

A Laravel Go application that serves both an Inertia/Vue web interface and a JSON API v1.
It includes authentication, notes CRUD, optional image uploads, password reset, and queued welcome emails.

---

## Table of Contents

1. Overview
2. Requirements
3. Quick Start
4. Environment Variables
5. Database
6. Image Uploads
7. Web Routes (Inertia)
8. API v1 Reference
9. Authentication
10. Emails and Queues
11. Project Structure
12. Docker
13. Testing
14. Troubleshooting
15. Screenshots
16. License

---

## 1. Overview

The backend is built with Laravel Go (go.laravel.com).
It provides:

- Session-based authentication for the Inertia/Vue frontend.
- Bearer-token authentication for the JSON API.
- Notes CRUD with per-user ownership policies.
- Optional image uploads (max 2MB, images only), with replace and remove support.
- Password reset via email (queued).
- Welcome email on registration (queued).
- Token abilities (notes:read, notes:write) and 24-hour token expiry.

---

## 2. Requirements

- Go 1.27 or newer
- Node.js 20 or newer
- npm
- SQLite (default) or PostgreSQL
- A Resend API key (only if you want real email delivery)

---

## 3. Quick Start

    cd notes_go
    cp .env.example .env
    # Edit .env (see section 4)
    go run . migrate
    laravel dev

`laravel dev` starts:

- the Go HTTP server
- the queue worker
- the Vite dev server

Open http://localhost:8000

---

## 4. Environment Variables

Minimal local setup:

    APP_URL=http://localhost:8000
    DATABASE_URL=sqlite:database/database.sqlite

    MAIL_MAILER=log
    MAIL_FROM_ADDRESS=hello@example.com
    MAIL_FROM_NAME="Laravel Notes"
    MAIL_QUEUE_CONNECTION=database
    MAIL_QUEUE=default

Notes:

- MAIL_MAILER=log writes emails to the application log. Use this for local testing.
- For real email, set MAIL_MAILER=resend and RESEND_API_KEY=re_xxx.
- DATABASE_URL controls the database driver. SQLite uses `sqlite:path`. PostgreSQL uses `postgres://...`.

---

## 5. Database

Run migrations:

    go run . migrate

Tables created include:

- users (with api_token column required by the auth guard)
- notes (with file_path column for uploads)
- personal_access_tokens (API tokens)
- sessions, cache, jobs (framework tables)

To inspect SQLite:

    sqlite3 database/database.sqlite
    .tables
    SELECT id, title, file_path FROM notes;

---

## 6. Image Uploads

Uploads are stored under storage/app/public/notes.
To make them accessible from the browser, create a symlink:

    ln -s ../storage/app/public public/storage

Images are then served at:

    /storage/<file_path>

Example: if file_path is `notes/abc123.jpg`, the URL is `/storage/notes/abc123.jpg`.

Upload rules:

- Images only (content-detected, not just extension)
- Maximum 2MB
- Optional per note
- Replacing a file deletes the old one
- Sending `remove_file=true` on update deletes the existing file

---

## 7. Web Routes (Inertia/Vue)

Public:

- GET  /register
- POST /register
- GET  /login
- POST /login
- POST /logout

Guest-only:

- GET  /forgot-password
- POST /forgot-password
- GET  /reset-password/{token}
- POST /reset-password

Authenticated:

- GET    /notes
- POST   /notes
- GET    /notes/{id}
- GET    /notes/{id}/edit
- PUT    /notes/{id}
- DELETE /notes/{id}

---

## 8. API v1 Reference

Base URL: http://localhost:8000/api/v1

Public endpoints:

- POST /register
  Body: { "name": "...", "email": "...", "password": "..." }
  Returns: 201 with { id, name, email }

- POST /tokens
  Body: { "email": "...", "password": "...", "device_name": "..." }
  Returns: { token: "<id>|<secret>", expires_at: "..." }

- POST /forgot-password
  Body: { "email": "..." }
  Returns: { message: "..." }

Protected endpoints (Authorization: Bearer <id>|<secret>):

- GET /notes
  Query: ?q=search&page=1
  Returns: { data: { data: [...], links: [...], total: n }, total: n }

- POST /notes
  Body: multipart/form-data with title, body, optional file
  Returns: the created note JSON

- GET /notes/{id}
  Returns: the note JSON

- PUT /notes/{id}
  Body: multipart/form-data with title, body, optional file, optional remove_file
  Returns: the updated note JSON

- DELETE /notes/{id}
  Returns: 204 No Content

Abilities:

- notes:read required for GET
- notes:write required for POST, PUT, DELETE

Tokens expire after 24 hours.

---

## 9. Authentication

Web: session-based. The auth.Session middleware loads the user before each handler.

API: bearer tokens in the format `{id}|{secret}`.
The guard parses the id, looks up the personal_access_tokens row, compares the SHA-256 hash of the secret, checks expiry, updates last_used_at, and returns the user.

---

## 10. Emails and Queues

Emails are queued and sent by the worker started by `laravel dev`.

- Welcome email: queued on registration.
- Password reset: queued by auth.SendResetLink.

Templates:

- resources/views/mails/welcome.html (inline CSS for email client compatibility)

If MAIL_MAILER=log, emails appear in the application log instead of being sent.

---

## 11. Project Structure

    app/
      handlers/
        auth/        register, login, logout
        notes/       web notes CRUD
        passwords/   forgot/reset password
        api/         API handlers (tokens, register)
        api/v1/      API notes CRUD
        api/apitokens/ guard and ability check
      models/        User, Note, PersonalAccessToken
      policies/      NotePolicy
      mails/         Welcome mailable
    database/
      migrations/    schema
    resources/
      js/
        app.ts       Inertia entry
        pages/       Vue pages (Auth, Notes)
      views/
        mails/       email templates
    routes/
      web.go         Inertia routes
      api.go         API routes
    storage/
      app/public/    uploaded files

---

## 12. Docker

Build:

    docker build -t notes-go .

Run with persistent database and uploads:

    docker run --rm -p 8000:8000 \
      -v $(pwd)/database:/app/database \
      -v $(pwd)/storage/app/public:/app/storage/app/public \
      --env-file .env \
      notes-go

Inside the container, SERVER_HOST=0.0.0.0 is set so the app is reachable.

---

## 13. Testing

Run Go tests:

    go test ./...

Run the PHPUnit-equivalent feature tests (if present):

    go test ./tests/feature/...

---

## 14. Troubleshooting

- 404 on /storage: create the symlink (section 6).
- 500 on /notes: ensure the notes table has a file_path column and users has api_token. Run migrations.
- 401 on API calls: the token is missing or expired. Request a new token via POST /tokens.
- Emails not sending: use MAIL_MAILER=log and check the queue worker is running.
- Port 8000 already in use: lsof -ti:8000 | xargs kill -9, then restart.

---

## 15. Connect

- LinkedIn: https://www.linkedin.com/in/tochukwu-uchem-802888144/
- Website: https://uchemtochukwu.netlify.app/
- GitHub: https://github.com/uchemcolin
- GitLab: https://gitlab.com/uchemcolin