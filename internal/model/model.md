# internal/model/

นิยาม **โครงสร้างข้อมูล** ที่ใช้ร่วมกันทุก layer ในโปรแกรม  
ทุก layer (repository, service, handler) อ้างถึง struct จากที่นี่

---

## user.go — โครงสร้างข้อมูล User

```
User
├── ID          uint      (primary key)
├── Username    string    (unique, required)
├── Password    string    (bcrypt hash, ซ่อนจาก JSON)
├── Role        string    ("admin" หรือ "user")
├── Email       string
├── CreatedAt   time.Time
├── UpdatedAt   time.Time
└── DeletedAt   gorm.DeletedAt  (soft delete, ซ่อนจาก JSON)
```

- ชื่อตาราง: `users`
- `Password` มี tag `json:"-"` → ไม่ถูกส่งออกใน response เด็ดขาด
- ใช้ soft delete (ลบแล้วยังอยู่ใน DB แต่มี timestamp)

---

## note.go — โครงสร้างข้อมูล Note

```
Note
├── ID          uint      (primary key)
├── Title       string    (required, max 255)
├── Content     string    (text)
├── UserID      uint      (foreign key → users.id)
├── User        User      (preload ข้อมูลเจ้าของ)
├── CreatedAt   time.Time
├── UpdatedAt   time.Time
└── DeletedAt   gorm.DeletedAt  (soft delete)
```

- ชื่อตาราง: `notes`
- `UserID` ผูกกับ `users.id` — note ทุกอันต้องมีเจ้าของ
- `User` ใช้ `omitempty` → แสดงใน JSON เฉพาะตอน preload

---

## ติดต่อกับ
- `config/database.go` → AutoMigrate ใช้ struct เหล่านี้สร้างตาราง
- `repository/` → รับ-ส่ง struct เหล่านี้กับ DB
- `service/` → ใช้ struct เหล่านี้เป็น return type
- `handler/` → bind JSON request เข้า struct และ return เป็น JSON
