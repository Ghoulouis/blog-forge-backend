# AI Blog System

AI-powered blog generation blog-forge built with Go, Gin, PostgreSQL, Redis, and Asynq.

This project demonstrates a production-like blog-forge architecture with:

- JWT authentication
- Clean architecture
- Background workers
- Redis queue system
- Async AI content generation
- Swagger API documentation

---

# 🚀 Features

## Authentication

- User registration
- User login
- JWT authentication
- Protected routes

## Article System

- Create articles
- Get articles
- Delete articles
- Ownership validation
- Slug generation

## Async AI Generation

- Redis queue with Asynq
- Background worker processing
- Mock AI service
- Async article generation flow
- Status tracking

## Developer Experience

- Swagger documentation
- Dockerized services
- Makefile commands
- Clean project structure

---

# 🏗️ Architecture

```text
Client
   ↓
Gin API Server
   ↓
PostgreSQL

AI Generation Flow:

API
   ↓
Redis Queue (Asynq)
   ↓
Worker Process
   ↓
AI Service
   ↓
Update Database
```

---

# 📦 Tech Stack

- Go
- Gin
- PostgreSQL
- Redis
- GORM
- Asynq
- Swagger
- Docker

---

# 📁 Project Structure

```text
blog-forge/
├── cmd/
│   ├── api/
│   └── worker/
│
├── internal/
│   ├── config/
│   ├── database/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── queue/
│   ├── repository/
│   ├── service/
│   ├── task/
│   └── worker/
│
├── pkg/
│   ├── jwt/
│   └── utils/
│
├── docs/
├── docker-compose.yml
├── Makefile
└── go.mod
```

---

# ⚙️ Setup

## 1. Clone project

```bash
git clone <repo-url>
cd blog-forge
```

---

## 2. Install dependencies

```bash
go mod tidy
```

---

## 3. Start infrastructure

```bash
docker compose up -d
```

This will start:

- PostgreSQL
- Redis

---

## 4. Generate Swagger docs

```bash
make swagger
```

---

## 5. Run API server

```bash
make run
```

---

## 6. Run worker server

Open another terminal:

```bash
make worker
```

---

# 📚 Swagger Documentation

Swagger UI:

```text
http://localhost:8080/swagger/index.html
```

---

# 🔐 Authentication

## Register

```http
POST /auth/register
```

Example body:

```json
{
  "email": "test@test.com",
  "password": "123456"
}
```

---

## Login

```http
POST /auth/login
```

Example body:

```json
{
  "email": "test@test.com",
  "password": "123456"
}
```

Response:

```json
{
  "token": "jwt-token"
}
```

---

# 📝 Generate AI Article

```http
POST /articles/generate
```

Headers:

```text
Authorization: Bearer YOUR_TOKEN
```

Body:

```json
{
  "title": "Learn Golang blog-forge"
}
```

Flow:

1. API creates article with `processing` status
2. Job pushed into Redis queue
3. Worker consumes job
4. AI service generates content
5. Article updated to `published`

---

# 📌 Article Status

| Status     | Description               |
| ---------- | ------------------------- |
| draft      | Article created manually  |
| processing | AI generation in progress |
| published  | Generation completed      |
| failed     | Generation failed         |

---

# 🧠 Background Worker System

This project uses Asynq for asynchronous job processing.

Benefits:

- Non-blocking API
- Horizontal worker scaling
- Retry support
- Distributed processing
- Better user experience

---

# 🛠️ Make Commands

```bash
make swagger
make run
make worker
make dev
```

---

# 🔮 Future Improvements

- OpenAI integration
- AI image generation
- Pagination
- Search
- Rate limiting
- Queue dashboard
- Cron jobs
- Email notifications
- CI/CD pipeline
- Kubernetes deployment

---

# 📄 License

MIT
