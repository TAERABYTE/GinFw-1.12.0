# Go Gin Notes API

REST API สำหรับจัดการโน้ต พร้อมระบบ Authentication และ Role-based Access  
สร้างด้วย Go + Gin + GORM + PostgreSQL ตามแนวทาง Clean Architecture

---

## โครงสร้างโปรเจค

```
.
├── cmd/
│   └── server/
│       └── main.go          ← จุดเริ่มต้นของระบบ
├── config/
│   ├── config.go            ← โหลด environment variables
│   └── database.go          ← เชื่อมต่อ PostgreSQL
├── internal/
│   ├── handler/             ← รับ HTTP request / ส่ง response
│   ├── middleware/          ← ตรวจสอบ JWT และ role
│   ├── model/               ← โครงสร้างข้อมูล (User, Note)
│   ├── repository/          ← query ฐานข้อมูล
│   ├── router/              ← กำหนด routes
│   └── service/             ← business logic
├── .env                     ← ค่า config (port, DB, JWT secret)
├── go.mod
└── go.sum
```

---

## จุดเริ่มต้นของระบบ

```
main.go
  │
  ├── config.Load()           โหลด .env
  ├── config.NewDatabase()    เชื่อมต่อ PostgreSQL + auto-migrate
  ├── repository.New*()       สร้าง layer เชื่อมต่อ DB
  ├── service.New*()          สร้าง business logic layer
  ├── router.Setup()          ลงทะเบียน routes ทั้งหมด
  └── r.Run()                 เริ่ม HTTP server
```

---

## การติดตั้งและรัน

1. ตั้งค่า PostgreSQL แล้วกรอกข้อมูลใน `.env`
2. รันคำสั่ง:

```bash
go run cmd/server/main.go
```

Server จะเริ่มที่ `http://localhost:8080` (หรือตาม PORT ใน .env)

---

## API Endpoints

### Public (ไม่ต้องใช้ token)
| Method | Path | หน้าที่ |
|--------|------|--------|
| POST | `/api/register` | สมัครสมาชิก |
| POST | `/api/login` | เข้าสู่ระบบ รับ JWT token |

### Authenticated (ต้องใส่ `Authorization: Bearer <token>`)
| Method | Path | หน้าที่ |
|--------|------|--------|
| GET | `/api/notes` | ดู note ทั้งหมด |
| GET | `/api/notes/my` | ดู note ของตัวเอง |
| GET | `/api/notes/:id` | ดู note ตาม ID |
| POST | `/api/notes` | สร้าง note |
| PUT | `/api/notes/:id` | แก้ไข note |
| DELETE | `/api/notes/:id` | ลบ note |

### Admin only
| Method | Path | หน้าที่ |
|--------|------|--------|
| GET | `/api/users` | ดูรายชื่อ user ทั้งหมด |

---

## Tech Stack

| ส่วน | เทคโนโลยี |
|------|----------|
| Language | Go 1.25 |
| Web Framework | Gin v1.12 |
| ORM | GORM v1.25 |
| Database | PostgreSQL |
| Auth | JWT (golang-jwt/jwt v5) |
| Password | bcrypt |
| Config | godotenv |
