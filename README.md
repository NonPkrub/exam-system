# IT 08 — Exam Manager

ระบบจัดการข้อสอบ สร้างด้วย Angular 21 + Go (Fiber v3) + PostgreSQL 18

---

## 📋 Requirements

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) 
- [Docker Compose](https://docs.docker.com/compose/)

สำหรับรันแบบ local (ไม่ใช้ Docker):
- Go 1.26+
- Node.js 24+
- PostgreSQL 18

---

## 🚀 การติดตั้งและรัน

### วิธีที่ 1 — Docker (แนะนำ)

```bash
# 1. Clone repository
git clone <repo-url>
cd <repo-name>

# 2. สร้างไฟล์ .env
cp backend/.env.example backend/.env

# 3. รัน full stack
docker-compose up --build
```

เข้าใช้งาน:
- **Frontend** → http://localhost:4200
- **Backend API** → http://localhost:8080
- **Swagger UI** → http://localhost:8080/swagger/
- **Health Check** → http://localhost:8080/health

หยุดและลบ containers:
```bash
docker-compose down -v
```

---

### วิธีที่ 2 — Local Development

**Backend:**
```bash
cd backend
cp .env.example .env      # แก้ค่าตามต้องการ
go mod tidy
go run ./cmd/api/main.go
```

**Frontend:**
```bash
cd frontend
npm install
npm start                 # รันที่ http://localhost:4200
```

---

## 🧪 การรัน Tests

**Backend:**
```bash
cd backend
go test ./domain/... ./usecase/... ./adapter/... -v -cover
```

ดู coverage report:
```bash
go test ./domain/... ./usecase/... ./adapter/... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

**Frontend:**
```bash
cd frontend
npm test
```

---

## 📁 โครงสร้างโปรเจกต์

```
.
├── backend/                        # Go + Fiber v3
│   ├── adapter/
│   │   ├── http/
│   │   │   ├── handler/
│   │   │   │   ├── question_handler.go
│   │   │   │   └── question_handler_test.go
│   │   │   └── router.go
│   │   └── postgres/
│   │       └── question_repo.go
│   ├── cmd/api/
│   │   └── main.go
│   ├── domain/
│   │   ├── dto/
│   │   ├── entity/
│   │   │   ├── question.go
│   │   │   └── question_test.go
│   │   └── port/
│   ├── infrastructure/
│   │   ├── db.go
│   │   └── seeder.go
│   ├── usecase/
│   │   ├── question_usecase.go
│   │   └── question_usecase_test.go
│   ├── .env.example
│   ├── Dockerfile
│   └── go.mod
│
├── frontend/                       # Angular 21
│   ├── src/app/
│   │   ├── core/
│   │   │   ├── models/
│   │   │   └── services/
│   │   └── modules/
│   │       ├── exam-form/          # IT 08-2 หน้าเพิ่มข้อสอบ
│   │       └── exam-list/          # IT 08-1 หน้ารายการข้อสอบ
│   ├── Dockerfile
│   └── package.json
│
├── docker-compose.yml
└── README.md
```

---

## 🏗️ Architecture

**Backend** ใช้ **Hexagonal Architecture**:
- `domain/entity` — Business entities & validation
- `domain/port` — Interfaces (ports)
- `usecase` — Application/business logic
- `adapter/http` — HTTP driving adapter (Fiber)
- `adapter/postgres` — DB driven adapter (GORM)
- `infrastructure` — DB connection

**Frontend** ใช้ **Angular Feature Modules**:
- `core/services` — HTTP services
- `modules/exam-list` — IT 08-1
- `modules/exam-form` — IT 08-2

---

## 🛠️ Tech Stack

| Layer | Technology |
|---|---|
| Frontend | Angular 21, PrimeNG |
| Backend | Go 1.26, Fiber v3 |
| ORM | GORM |
| Database | PostgreSQL 18 |
| API Docs | Swagger (swaggo) |
| Container | Docker, Docker Compose |