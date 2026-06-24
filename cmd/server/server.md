# cmd/server/

## main.go — จุดเริ่มต้นของระบบ

ไฟล์นี้ทำหน้าที่ **ประกอบทุกส่วนเข้าด้วยกัน** แล้วเริ่ม server

### ลำดับการทำงาน

```
1. config.Load()
   โหลดค่าจาก .env → ได้ struct Config (Port, DB, JWT secret)

2. config.NewDatabase(cfg)
   เชื่อมต่อ PostgreSQL → auto-migrate ตาราง → ได้ *gorm.DB

3. repository.NewUserRepository(db)
   repository.NewNoteRepository(db)
   สร้าง layer สำหรับ query ฐานข้อมูล

4. service.NewAuthService(userRepo)
   service.NewNoteService(noteRepo)
   สร้าง business logic layer โดยรับ repository เข้าไป

5. router.Setup(authService, noteService)
   ลงทะเบียน routes ทั้งหมด → ได้ *gin.Engine

6. r.Run(":<port>")
   เริ่มฟัง HTTP request
```

### ติดต่อกับ
- `config/` → โหลด config และเชื่อมต่อ DB
- `internal/repository/` → สร้าง repository instances
- `internal/service/` → สร้าง service instances
- `internal/router/` → ลงทะเบียน routes
