# config/

โฟลเดอร์นี้จัดการ **การตั้งค่าระบบ** และ **การเชื่อมต่อฐานข้อมูล**

---

## config.go — โหลด Environment Variables

อ่านค่าจาก `.env` แล้วแปลงเป็น struct `Config` ที่ส่งต่อไปใช้ทั่วโปรเจค

### ค่าที่โหลด
| Field | Env Var | ค่าเริ่มต้น |
|-------|---------|-----------|
| Port | `PORT` | `8080` |
| JWTSecret | `JWT_SECRET` | `default-secret-key-change-in-production` |
| DBHost | `DB_HOST` | `localhost` |
| DBPort | `DB_PORT` | `5432` |
| DBUser | `DB_USER` | `postgres` |
| DBPassword | `DB_PASSWORD` | _(ว่าง)_ |
| DBName | `DB_NAME` | `notes_db` |
| DBSSLMode | `DB_SSLMODE` | `disable` |

### ติดต่อกับ
- `cmd/server/main.go` → รับ Config ไปใช้ต่อ

---

## database.go — เชื่อมต่อ PostgreSQL

รับ `*Config` แล้วสร้าง DSN เชื่อมต่อ PostgreSQL ผ่าน GORM

### ลำดับการทำงาน

```
1. สร้าง DSN string จาก Config
2. gorm.Open(postgres.Open(dsn)) → เชื่อมต่อ DB
3. db.AutoMigrate(User, Note) → สร้าง/อัพเดตตารางอัตโนมัติ
4. createDefaultAdmin() → สร้าง admin เริ่มต้น (ถ้า DB ว่าง)
```

### Default Admin
สร้างอัตโนมัติครั้งแรกที่รัน:
- Username: `admin`
- Password: `admin123`

### ติดต่อกับ
- `internal/model/` → ใช้ User, Note สำหรับ AutoMigrate
- `cmd/server/main.go` → ส่ง `*gorm.DB` กลับไป
