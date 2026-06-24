# internal/

โฟลเดอร์หลักที่เก็บ **โค้ดทั้งหมดของแอป** แยกตาม layer ตามแนวทาง Clean Architecture

---

## ลำดับการไหลของข้อมูล (Request Flow)

```
HTTP Request
    │
    ▼
router/        กำหนดว่า path ไหนไปหา handler ไหน
    │
    ▼
middleware/    ตรวจสอบ JWT token และ role
    │
    ▼
handler/       รับ request, validate input, เรียก service
    │
    ▼
service/       business logic (คิด, ตรวจสอบ, ตัดสินใจ)
    │
    ▼
repository/    query / write ฐานข้อมูล
    │
    ▼
model/         โครงสร้างข้อมูลที่ใช้ร่วมกันทุก layer
```

---

## สรุปหน้าที่แต่ละโฟลเดอร์

| โฟลเดอร์ | หน้าที่ |
|----------|--------|
| `model/` | นิยาม struct ของ User และ Note |
| `repository/` | ติดต่อ DB — query, insert, update, delete |
| `service/` | business logic ทั้งหมด |
| `handler/` | รับ HTTP, ส่ง HTTP |
| `middleware/` | กรอง request ก่อนถึง handler |
| `router/` | ลงทะเบียน routes และผูก middleware |
