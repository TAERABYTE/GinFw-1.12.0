# internal/service/

Layer ที่เก็บ **business logic** ทั้งหมด  
รับคำสั่งจาก handler แล้วตัดสินใจว่าจะทำอะไร จากนั้นเรียก repository

---

## auth_service.go — AuthService

**Interface:**
```
AuthService
├── Register(username, password, email, role) → User
├── Login(username, password) → token, User
└── GetUserByID(id) → User
```

**ลำดับการทำงานของแต่ละ method:**

`Register`
```
1. เช็คว่า username ซ้ำไหม → คืน error ถ้าซ้ำ
2. Hash password ด้วย bcrypt
3. สร้าง User struct แล้วส่ง repo.Create()
```

`Login`
```
1. ดึง user จาก DB ด้วย username
2. bcrypt.CompareHashAndPassword() ตรวจสอบ password
3. generateToken() สร้าง JWT (อายุ 24 ชั่วโมง)
4. คืน token + user
```

`generateToken` (internal function)
- อ่าน JWT_SECRET จาก env
- สร้าง JWTClaims (UserID, Role, Username, ExpiresAt)
- sign ด้วย HS256

**ติดต่อกับ:**
- `internal/repository/user.go` → query/write user
- `internal/middleware/jwt.go` → ใช้ JWTClaims struct เดียวกัน _(ปัจจุบัน define ซ้ำ 2 ที่)_

---

## note_service.go — NoteService

**Interface:**
```
NoteService
├── CreateNote(title, content, userID) → Note
├── GetNoteByID(id) → Note
├── GetAllNotes() → []Note
├── GetNotesByUserID(userID) → []Note
├── UpdateNote(id, title, content, userID) → Note
└── DeleteNote(id, userID) → error
```

**ลำดับการทำงานของแต่ละ method:**

`CreateNote`
```
1. สร้าง Note struct พร้อม UserID
2. repo.Create(note)
```

`UpdateNote`
```
1. repo.GetByID(id) → คืน error ถ้าไม่เจอ
2. อัพเดต Title, Content
3. repo.Update(note)
```

`DeleteNote`
```
1. repo.GetByID(id) → ตรวจว่ามีอยู่จริง
2. repo.Delete(id) → soft delete
```

**ติดต่อกับ:**
- `internal/repository/note.go` → query/write note
- `internal/handler/note_handler.go` → ถูกเรียกใช้จาก handler
