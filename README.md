# School Management System — Go Skill Test

This repository contains:
- **Node.js backend** (Express + PostgreSQL) — pre-existing
- **Go microservice** — generates student PDF reports by consuming the Node.js API
- **Docker Compose** — one-command setup for everything

---

## Quick Start (Docker — recommended)

### Prerequisites
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)

### Run everything

```bash
docker-compose up --build
```

This automatically:
1. Starts PostgreSQL and seeds the database
2. Starts the Node.js backend on port `5007`
3. Starts the Go service on port `8080`

---

## Testing the Go PDF Report Service

### Generate a student report

```bash
curl -o report.pdf http://localhost:8080/api/v1/students/1/report
open report.pdf        # macOS
xdg-open report.pdf   # Linux
```

Try different student IDs:

```bash
curl -o report.pdf http://localhost:8080/api/v1/students/2/report
```

### Expected responses

| Scenario | HTTP Status | Response |
|---|---|---|
| Valid student ID | `200` | PDF file download |
| Student not found | `404` | Plain text error |
| Backend unreachable | `502` | Plain text error |

---

## Testing the Node.js Backend API

The Go service uses the backend internally, but you can also hit it directly.

### 1. Login and capture cookies

```bash
curl -c cookies.txt -s \
  -X POST http://localhost:5007/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin@school-admin.com","password":"3OU4zn3q6Zh9"}'
```

### 2. Get the CSRF token

```bash
CSRF=$(grep csrfToken cookies.txt | awk '{print $NF}')
```

### 3. List all students

```bash
curl -b cookies.txt \
  -H "X-CSRF-Token: $CSRF" \
  http://localhost:5007/api/v1/students
```

### 4. Get a single student

```bash
curl -b cookies.txt \
  -H "X-CSRF-Token: $CSRF" \
  http://localhost:5007/api/v1/students/1
```

### 5. Create a student

```bash
curl -b cookies.txt \
  -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" \
  -X POST http://localhost:5007/api/v1/students \
  -d '{
    "name": "Jane Doe",
    "email": "jane.doe@school.com",
    "class_name": "Grade 10",
    "section_name": "A",
    "roll": 42,
    "gender": "Female",
    "dob": "2005-03-15",
    "phone": "+1234567890",
    "fatherName": "John Doe",
    "fatherPhone": "+1234567891"
  }'
```

### 6. Update a student

```bash
curl -b cookies.txt \
  -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" \
  -X PUT http://localhost:5007/api/v1/students/1 \
  -d '{
    "basicDetails": {
      "name": "Updated Name",
      "email": "updated@school.com"
    }
  }'
```

### 7. Enable / disable a student

```bash
curl -b cookies.txt \
  -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" \
  -X POST http://localhost:5007/api/v1/students/1/status \
  -d '{"status": false}'
```

---

## Architecture

```
┌─────────────────┐      GET /api/v1/students/:id       ┌──────────────────┐
│   Go Service    │  ──────────────────────────────────► │  Node.js Backend │
│   :8080         │  ◄──────────────────────────────────  │  :5007           │
│                 │         JSON student data             │                  │
│  GET /:id/report│                                       │  PostgreSQL      │
│  → fetches data │                                       │  :5432           │
│  → renders PDF  │                                       └──────────────────┘
│  → streams file │
└─────────────────┘
```

The Go service **never connects to the database directly**. It:
1. Logs in to the Node.js API on first request
2. Stores the session cookies manually (bypassing the `Secure` cookie flag over HTTP)
3. Calls `GET /api/v1/students/:id` with the session
4. Generates and streams the PDF back to the caller

---

## Manual Setup (without Docker)

### Prerequisites
- Node.js v20+
- PostgreSQL v12+
- Go 1.21+

### Database

```bash
createdb school_mgmt
psql -d school_mgmt -f seed_db/tables.sql
psql -d school_mgmt -f seed_db/seed-db.sql
```

### Node.js backend

```bash
cd backend
cp .env.example .env   # edit DATABASE_URL if needed
npm install
npm start              # runs on :5007
```

### Go service

```bash
cd Go-service
cp .env.example .env   # set NODE_API_URL=http://localhost:5007
go run .               # runs on :8080
```

---

## Project Structure

```
assessment/
├── .gitignore
├── docker-compose.yml        # One-command local setup
├── README.md                 # This file
├── backend/                  # Node.js + Express API
│   ├── Dockerfile
│   └── src/modules/students/ # CRUD handlers (implemented)
├── Go-service/               # Go PDF microservice
│   ├── Dockerfile
│   ├── main.go               # Router + server entry point
│   └── internal/
│       ├── handler/
│       │   ├── client.go     # Node.js API auth + fetch
│       │   └── report.go     # HTTP handler → PDF response
│       └── pdf/
│           └── generate.go   # PDF layout and rendering
├── frontend/                 # React + TypeScript UI
└── seed_db/                  # PostgreSQL schema + seed data
```

---

## Demo Credentials

| Field | Value |
|---|---|
| Email | `admin@school-admin.com` |
| Password | `3OU4zn3q6Zh9` |
