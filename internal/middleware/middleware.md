# internal/middleware/

กรอง HTTP request **ก่อน** ที่จะถึง handler  
ทุก route ที่ต้องการ auth จะผ่าน middleware ที่นี่ก่อนเสมอ

---

## jwt.go

มี 2 middleware function:

---

### Authenticate()

ตรวจสอบว่า request มี JWT token ที่ถูกต้อง

```
1. อ่าน header: Authorization: Bearer <token>
2. ตัดคำว่า "Bearer " ออก เหลือแค่ token string
3. jwt.ParseWithClaims() → ถอดรหัสและตรวจสอบ signature
4. ถ้า valid → เก็บ userID, username, role ลงใน gin.Context
5. ถ้าไม่ valid → คืน 401 และหยุด request ทันที (c.Abort)
```

ค่าที่เก็บใน Context (ใช้ต่อใน handler):
- `"userID"` → uint
- `"username"` → string
- `"role"` → string

---

### RequireRole(role string)

ตรวจสอบว่า user มี role ที่กำหนด  
ต้องใช้ **หลังจาก** `Authenticate()` เสมอ

```
1. อ่าน "role" จาก gin.Context (ที่ Authenticate() ใส่ไว้)
2. เปรียบเทียบกับ role ที่กำหนด
3. ถ้าไม่ตรง → คืน 403 และหยุด request
```

---

## ติดต่อกับ
- `internal/router/router.go` → ถูก register เป็น middleware บน route groups
- `internal/handler/` → ถ้าผ่าน middleware แล้วจึงถึง handler
- `internal/service/auth_service.go` → ใช้ JWTClaims struct เดียวกัน _(ปัจจุบัน define ซ้ำ 2 ที่)_
