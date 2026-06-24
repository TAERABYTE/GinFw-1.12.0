# internal/repository/

Layer ที่ติดต่อกับ **ฐานข้อมูลโดยตรง** ผ่าน GORM  
ทำหน้าที่รับคำสั่งจาก service แล้ว query / write DB

---

## user.go — UserRepository

**Interface:**
```
UserRepository
├── Create(user)         เพิ่ม user ใหม่
├── GetByID(id)          ดึง user ตาม ID
├── GetByUsername(name)  ดึง user ตาม username
└── GetAll()             ดึง user ทั้งหมด
```

**การทำงาน:**
- `Create` → `db.Create(user)`
- `GetByID` → `db.First(&user, id)` — คืน error ถ้าไม่เจอ
- `GetByUsername` → `db.Where("username = ?", username).First(&user)`
- `GetAll` → `db.Find(&users)` พร้อม preload (มี bug ที่ยังไม่แก้)

### ติดต่อกับ
- `internal/model/user.go` → ใช้ User struct
- `internal/service/auth_service.go` → ถูกเรียกใช้จาก service

---

## note.go — NoteRepository

**Interface:**
```
NoteRepository
├── Create(note)         เพิ่ม note ใหม่
├── GetByID(id)          ดึง note ตาม ID (พร้อม User)
├── GetAll()             ดึง note ทั้งหมด (พร้อม User)
├── GetByUserID(userID)  ดึง note ของ user คนนั้น
├── Update(note)         อัพเดต note
└── Delete(id)           ลบ note (soft delete)
```

**การทำงาน:**
- `GetByID` / `GetAll` / `GetByUserID` → Preload("User") ดึงข้อมูลเจ้าของมาด้วย
- `Delete` → `db.Delete(&Note{}, id)` — soft delete (ตั้ง DeletedAt)

### ติดต่อกับ
- `internal/model/note.go` → ใช้ Note struct
- `internal/service/note_service.go` → ถูกเรียกใช้จาก service
