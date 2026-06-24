# internal/handler/

รับ **HTTP request** จาก router แล้วส่ง **HTTP response** กลับ  
ทำหน้าที่ validate input, เรียก service, และแปลงผลลัพธ์เป็น JSON

---

## auth_handler.go — AuthHandler

จัดการ request ที่เกี่ยวกับ authentication

### Register — `POST /api/register`
```
1. Bind JSON body → { username, password, email, role }
2. ถ้า role ว่าง → ตั้งเป็น "user"
3. เรียก authService.Register()
4. คืน 201 + ข้อมูล user (ไม่มี password)
```

### Login — `POST /api/login`
```
1. Bind JSON body → { username, password }
2. เรียก authService.Login()
3. คืน 200 + { token, user }
```

---

## note_handler.go — NoteHandler

จัดการ request ที่เกี่ยวกับ note (ทุก endpoint ต้องผ่าน Authenticate ก่อน)

### GetAllNotes — `GET /api/notes`
```
เรียก noteService.GetAllNotes() → คืน []Note ทั้งหมดในระบบ
```

### GetMyNotes — `GET /api/notes/my`
```
1. อ่าน userID จาก Context (ใส่โดย middleware)
2. เรียก noteService.GetNotesByUserID(userID)
3. คืน []Note เฉพาะของ user นั้น
```

### GetNote — `GET /api/notes/:id`
```
1. อ่าน id จาก URL param
2. เรียก noteService.GetNoteByID(id)
3. คืน Note หรือ 404
```

### CreateNote — `POST /api/notes`
```
1. อ่าน userID จาก Context
2. Bind JSON body → { title, content }
3. เรียก noteService.CreateNote(title, content, userID)
4. คืน 201 + Note ที่สร้าง
```

### UpdateNote — `PUT /api/notes/:id`
```
1. อ่าน id จาก URL, userID และ role จาก Context
2. Bind JSON body → { title, content }
3. เรียก noteService.UpdateNote()
4. คืน 200 + Note ที่อัพเดต
```

### DeleteNote — `DELETE /api/notes/:id`
```
1. อ่าน id จาก URL, userID และ role จาก Context
2. เรียก noteService.DeleteNote()
3. คืน 200 + message
```

---

## ติดต่อกับ
- `internal/router/router.go` → ลงทะเบียน handler บน routes
- `internal/service/` → เรียก service เพื่อทำงานจริง
- `internal/middleware/jwt.go` → อ่านค่า userID, role จาก Context ที่ middleware ใส่ไว้
