# internal/router/

กำหนด **routes ทั้งหมด** ของแอปและผูก middleware เข้ากับ route groups

---

## router.go

### Setup(authService, noteService) → *gin.Engine

รับ service สองตัว แล้วประกอบ router ทั้งหมดใน 3 กลุ่ม:

---

### 1. Public Routes (ไม่มี middleware)
```
POST  /api/register   → authHandler.Register
POST  /api/login      → authHandler.Login
```

---

### 2. Authenticated Routes (ผ่าน Authenticate)
```
middleware.Authenticate()
    │
    ├── GET    /api/notes        → noteHandler.GetAllNotes
    ├── GET    /api/notes/my     → noteHandler.GetMyNotes
    ├── GET    /api/notes/:id    → noteHandler.GetNote
    ├── POST   /api/notes        → noteHandler.CreateNote
    ├── PUT    /api/notes/:id    → noteHandler.UpdateNote
    └── DELETE /api/notes/:id   → noteHandler.DeleteNote
```

---

### 3. Admin Routes (ผ่าน Authenticate + RequireRole("admin"))
```
middleware.Authenticate()
middleware.RequireRole("admin")
    │
    └── GET /api/users   → inline handler (placeholder)
```

---

## ติดต่อกับ
- `internal/handler/` → สร้าง handler instance แล้วผูกกับ route
- `internal/middleware/jwt.go` → ใช้ Authenticate() และ RequireRole()
- `internal/service/` → รับ service เข้ามาผ่าน parameter แล้วส่งต่อให้ handler
