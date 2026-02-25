# Payment Dashboard

Internal payment monitoring dashboard built with Go (backend) and Vue 3 (frontend).

## Prerequisites

| Tool | Version |
|------|---------|
| Go | 1.24+ |
| Node.js | 20+ |
| Make | any |
| GCC / CGO | required for SQLite |
| Docker & Docker Compose | optional, for containerized setup |

## Project Structure

```
.
├── backend/        # Go REST API
├── frontend/       # Vue 3 + Vite SPA
├── openapi.yaml    # API specification
├── docker-compose.yml
└── Makefile
```

---

## Quick Start (Docker)

The easiest way to run the full stack:

```bash
docker-compose up --build
```

- Frontend: http://localhost:3000
- Backend:  http://localhost:8080

Or using the root Makefile:

```bash
make docker-up
```

---

## Local Setup (Without Docker)

### Backend

```bash
cd backend

# 1. Copy environment file
cp env.sample .env

# 2. Install oapi-codegen tool
make tool-openapi

# 3. Generate OpenAPI code
make openapi-gen

# 4. Install Go dependencies
make dep

# 5. Generate JWT secret (writes to .env)
make gen-secret

# 6. Run the server (default: :8080)
make run
```

The database (`dashboard.db`) and seed data are created automatically on first run.

### Frontend

```bash
cd frontend

# 1. Copy environment file
cp .env.example .env

# 2. Install dependencies
npm install

# 3. Run dev server (default: http://localhost:5173)
npm run dev
```

### Frontend Environment Variables

`frontend/.env`:

```env
VITE_API_URL=http://localhost:8080
```

---

## Seed Accounts

| Email | Password | Role |
|-------|----------|------|
| cs@test.com | password | cs |
| operation@test.com | password | operation |

---

## Running Tests

```bash
# Backend unit tests
make test

# Frontend unit tests
cd frontend && npm run test:unit
```

---

## Production Build

```bash
# Backend binary
cd backend && make build && ./bin/mygolangapp

# Frontend static build
cd frontend && npm run build && npm run preview
```

---

## API Documentation

The full API spec is at [`openapi.yaml`](./openapi.yaml).

### Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/dashboard/v1/auth/login` | No | Login, returns JWT + role |
| GET | `/dashboard/v1/payments` | Bearer JWT | List all payments |
| GET | `/dashboard/v1/payments?status=completed` | Bearer JWT | Filter by status |
| GET | `/dashboard/v1/payments?sort=-created_at` | Bearer JWT | Sort payments |

### Filter Query Parameters

| Parameter | Values | Example |
|-----------|--------|---------|
| `status` | `completed`, `processing`, `failed` | `?status=completed` |
| `sort` | field name, prefix `-` for desc | `?sort=-created_at` |
| `id` | payment ID | `?id=1` |

### Login Request

```bash
curl -X POST http://localhost:8080/dashboard/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cs@test.com","password":"password"}'
```

### Payments Request

```bash
# All payments
curl http://localhost:8080/dashboard/v1/payments \
  -H "Authorization: Bearer <token>"

# Filter by status
curl "http://localhost:8080/dashboard/v1/payments?status=completed" \
  -H "Authorization: Bearer <token>"
```

---

## Features

- JWT authentication with role-based access (`cs`, `operation`)
- Payment list with filtering by status (`completed`, `processing`, `failed`)
- Sorting support (`-created_at`, `amount`, etc.)
- SQLite persistence with automatic migration and seeding
- Protected frontend routes with auth guard
- Dashboard summary widget always shows global counts regardless of active filter
- Filter tabs (All / Completed / Processing / Failed) hit the backend API directly
- Skeleton loading states for smooth UX
